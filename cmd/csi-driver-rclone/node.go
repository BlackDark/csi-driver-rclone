package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"

	"github.com/BlackDark/csi-driver-rclone/internal/csiserver"
	"github.com/BlackDark/csi-driver-rclone/internal/identity"
	"github.com/BlackDark/csi-driver-rclone/internal/metrics"
	"github.com/BlackDark/csi-driver-rclone/internal/node"
)

// version is set with -ldflags "-X main.version=...".
var version = "dev"

type nodeFlags struct {
	endpoint      string
	detectOrphans bool
	cfg           node.Config
	uid, gid      int64
	tolerations   string
	resources     string
	metricsAddr   string
	logLevel      slog.Level
}

func parseNodeFlags(args []string, stderr io.Writer) (nodeFlags, error) {
	var f nodeFlags
	p := &f.cfg.Pod
	fs := flag.NewFlagSet("node", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&f.endpoint, "endpoint", "unix:///csi/csi.sock", "CSI endpoint")
	fs.StringVar(&f.cfg.NodeID, "node-id", os.Getenv("NODE_ID"), "node name (env NODE_ID)")
	fs.StringVar(&p.Namespace, "namespace", os.Getenv("POD_NAMESPACE"), "driver namespace for Mount Pods (env POD_NAMESPACE)")
	fs.StringVar(&p.KubeletDir, "kubelet-dir", "/var/lib/kubelet", "kubelet root dir")
	fs.StringVar(&p.CacheRoot, "cache-root", "/var/lib/rclone-csi/cache", "host dir holding the hostPath Caches")
	fs.StringVar(&p.Image, "mount-image", "", "Mount Pod image")
	fs.Int64Var(&f.uid, "mount-uid", 65532, "Mount Pod uid")
	fs.Int64Var(&f.gid, "mount-gid", 65532, "Mount Pod gid")
	fs.StringVar(&p.PriorityClassName, "mount-priority-class", "system-node-critical", "Mount Pod priorityClassName")
	fs.StringVar(&f.tolerations, "mount-tolerations", "", "Mount Pod tolerations as a JSON list")
	fs.StringVar(&f.resources, "mount-resources", `{"requests":{"memory":"64Mi"}}`, "default Mount Pod resources as JSON ResourceRequirements")
	fs.DurationVar(&f.cfg.PublishTimeout, "publish-timeout", 2*time.Minute, "bound on waiting for a Mount Pod to be ready")
	fs.DurationVar(&f.cfg.Linger, "linger", 2*time.Minute, "how long an unused Mount Pod stays up; 0 stops it at once")
	fs.DurationVar(&p.DrainTimeout, "drain-timeout", 5*time.Minute, "Mount Pod upload drain bound on stop")
	fs.DurationVar(&p.UnmountWait, "unmount-wait", 30*time.Second, "Mount Pod wait for the external unmount after draining")
	fs.BoolVar(&f.cfg.HealWorkloads, "heal-workloads", false, "evict controller-owned workload pods whose Mount Pod was lost, so they remount")
	fs.DurationVar(&f.cfg.CacheScan.Interval, "cache-scan-interval", time.Hour, "how often to measure the hostPath Caches; 0 turns the scan off")
	fs.BoolVar(&f.detectOrphans, "cache-orphan-detection", false, "watch PVs to tell Orphaned Caches from idle ones (cluster-wide PV read)")
	fs.DurationVar(&f.cfg.CacheScan.RemoveOrphansAfter, "cache-orphan-remove-after", 0, "remove Orphaned Caches with no write for this long; 0 keeps them")
	fs.StringVar(&f.metricsAddr, "metrics-addr", ":9809", "address for /metrics; empty disables")
	fs.TextVar(&f.logLevel, "log-level", slog.LevelInfo, "log level")
	if err := fs.Parse(args); err != nil {
		return f, err
	}
	return f, f.finish(fs)
}

func (f *nodeFlags) finish(fs *flag.FlagSet) error {
	p := &f.cfg.Pod
	switch {
	case fs.NArg() > 0:
		return fmt.Errorf("node: unexpected arguments %v", fs.Args())
	case f.cfg.NodeID == "" || p.Namespace == "" || p.Image == "":
		return fmt.Errorf("node: --node-id, --namespace and --mount-image are required")
	case f.uid <= 0 || f.gid <= 0:
		return fmt.Errorf("node: --mount-uid and --mount-gid must be non-root")
	case f.detectOrphans && f.cfg.CacheScan.Interval <= 0:
		return fmt.Errorf("node: --cache-orphan-detection needs --cache-scan-interval")
	case f.cfg.CacheScan.RemoveOrphansAfter > 0 && !f.detectOrphans:
		return fmt.Errorf("node: --cache-orphan-remove-after needs --cache-orphan-detection")
	}
	p.UID, p.GID = f.uid, f.gid
	if f.tolerations != "" {
		var t []corev1.Toleration
		if err := json.Unmarshal([]byte(f.tolerations), &t); err != nil {
			return fmt.Errorf("node: --mount-tolerations: %w", err)
		}
		p.Tolerations = t
	}
	if err := json.Unmarshal([]byte(f.resources), &p.Resources); err != nil {
		return fmt.Errorf("node: --mount-resources: %w", err)
	}
	return nil
}

func runNode(args []string, stderr io.Writer) error {
	f, err := parseNodeFlags(args, stderr)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: f.logLevel}))
	rc, err := rest.InClusterConfig()
	if err != nil {
		return fmt.Errorf("node: in-cluster config: %w", err)
	}
	cs, err := kubernetes.NewForConfig(rc)
	if err != nil {
		return fmt.Errorf("node: kube client: %w", err)
	}
	reg := metrics.NewRegistry()
	nm := node.NewMetrics(reg)
	tokens := tokenManager(cs, f.cfg, nm, log)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	var pvKeys func() (map[string]bool, bool)
	pvSynced := func() bool { return true }
	if f.detectOrphans {
		pvKeys, pvSynced = watchPVCacheKeys(ctx, cs)
	}
	srv := node.New(f.cfg, node.Deps{
		Kube:        node.NewKube(cs, f.cfg.Pod.Namespace),
		Mounter:     node.NewBindMounter(),
		Fuse:        node.RealFuse{},
		Handoff:     node.RealHandoff{},
		Log:         log,
		Metrics:     nm,
		Tokens:      tokens,
		PVCacheKeys: pvKeys,
	})
	reg.MustRegister(srv.Collector())
	rpc := metrics.NewGRPC(reg)
	metrics.ServeBackground(ctx, f.metricsAddr, metrics.Handler(reg, nil), log)
	if err := srv.Adopt(ctx); err != nil {
		return fmt.Errorf("node: %w", err)
	}
	watchMountPods(ctx, cs, f.cfg, srv)
	watchTokenSecrets(ctx, cs, f.cfg, tokens)
	go func() {
		if cache.WaitForCacheSync(ctx.Done(), pvSynced) {
			srv.RunCacheScans(ctx)
		}
	}()
	return csiserver.Serve(ctx, f.endpoint, log, func(g *grpc.Server) {
		csi.RegisterIdentityServer(g, &identity.Server{Version: version})
		csi.RegisterNodeServer(g, srv)
	}, rpc.Interceptor(time.Now))
}

// watchMountPods feeds this node's Mount Pod changes to srv until ctx is done.
func watchMountPods(ctx context.Context, cs kubernetes.Interface, cfg node.Config, srv *node.Server) {
	factory := informers.NewSharedInformerFactoryWithOptions(cs, 0,
		informers.WithNamespace(cfg.Pod.Namespace),
		informers.WithTweakListOptions(func(o *metav1.ListOptions) { o.LabelSelector = node.MountPodSelector(cfg.NodeID) }))
	inf := factory.Core().V1().Pods().Informer()
	_, _ = inf.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    func(o any) { podChanged(srv, o, false) },
		UpdateFunc: func(_, o any) { podChanged(srv, o, false) },
		DeleteFunc: func(o any) { podChanged(srv, o, true) },
	})
	factory.Start(ctx.Done())
}

// watchPVCacheKeys reads the Cache keys of this driver's PVs from a cluster-wide PV
// informer; keys reports ok false until it has synced.
func watchPVCacheKeys(ctx context.Context, cs kubernetes.Interface) (keys func() (map[string]bool, bool), synced func() bool) {
	factory := informers.NewSharedInformerFactory(cs, 0)
	inf := factory.Core().V1().PersistentVolumes()
	lister := inf.Lister()
	synced = inf.Informer().HasSynced
	factory.Start(ctx.Done())
	keys = func() (map[string]bool, bool) {
		if !synced() {
			return nil, false
		}
		pvs, err := lister.List(labels.Everything())
		if err != nil {
			return nil, false
		}
		return node.PVCacheKeys(pvs), true
	}
	return keys, synced
}

func podChanged(srv *node.Server, o any, deleted bool) {
	if t, ok := o.(cache.DeletedFinalStateUnknown); ok {
		o = t.Obj
	}
	if p, ok := o.(*corev1.Pod); ok {
		srv.MountPodChanged(p, deleted)
	}
}
