# csi-driver-rclone

Kubernetes CSI driver mounting rclone remotes as volumes, for cluster operators. Pre-alpha. Baseline: Linux, Kubernetes ≥1.34 (external-provisioner v6 needs `storage/v1` VolumeAttributesClass; chart `kubeVersion`).

## Verify

`mise run check` green before every commit. Workflow changes: `mise exec -- zizmor .github/workflows` and `mise exec -- actionlint` clean.

## Stack

Follows https://github.com/BlackDark/agent-presets/blob/main/stack/core.md.
Deviations:
- Go, not TypeScript: CSI drivers, client-go, mount-utils and rclone are Go.
- Helm is the only install method (OCI chart on GHCR); no kustomize or raw manifests.
- Images: distroless, non-root, multi-stage; amd64 + arm64 from one job, Go cross-compiled on the build platform (no QEMU).
- golangci-lint in `mise run check` beside gofmt and go vet.
- CI: `check` gates `mise run check` (includes csi-sanity, `test/sanity`), zizmor + actionlint, `test:fuse:host`, and e2e when it runs. e2e runs on release-please PRs, the weekly schedule on main, manual `workflow_dispatch` (input `e2e`, any branch) and every release; `mise run check` only compiles it. Go caches restore everywhere except release runs and save only on main. Docs-only PRs (`docs/**`, `*.md`, `LICENSE`) skip the code and lint jobs. Release = merge the release-please PR (`release-please.yml`, Conventional Commits → version, `CHANGELOG.md`, Chart.yaml); it tags, creates the GitHub release and calls `release.yml` with the tag, which calls `ci.yml` with `e2e: true`; `hack/release/check-main-ci.sh` requires the tag commit on main with a passing CI `check` there, and `hack/release/check-version.sh` ties the tag to Chart.yaml. No manual tags.

## Map

- `cmd/csi-driver-rclone`: the one binary; modes `node`, `controller`, `mount`.
- `charts/csi-driver-rclone`: the Helm chart. `hack/e2e` + `test/e2e`: kind + MinIO e2e (`mise run e2e`); the driver binary builds on the host (`Dockerfile` `BIN=local`). e2e tests that restart the node plugin, kill rclone or roll the chart stay serial; the rest `t.Parallel()`, scoped to their own volume.
- Domain terms: `GLOSSARY.md`. Volume keys: `docs/reference/volume-parameters.md`. Decisions: `docs/adr/`. Scope: `docs/scope.md`.
- `refs/`: gitignored reference checkouts; read only, never edit or import.

## Every change

Same PR, only what the change touches:
- tests for the changed behaviour (unit, csi-sanity, e2e)
- docs in `docs/` that describe it; new terms into `GLOSSARY.md`
- README when a user-visible feature changes

## Code style

- Data in, data out: pure functions, side effects (I/O, time, randomness) at the edges and passed in.
- Expected failures are Go `error` values; panic for bugs only.
- Composition over inheritance.
- Small units: split a file past ~400 lines, a function past ~60.
- Names explain what, comments explain why.
- Refactors keep behaviour and land in their own commit.

## Stewardship

Leave every touched area cleaner than you found it.
- Small fixes beside the change (dead code, stale comment or doc, missing test, unclear name): own commit, same PR.
- Whatever your change makes obsolete (code, flags, config, docs, deps) goes in the same PR.
- Larger problems: report to the user with `file:line` and a proposal; the PR stays on topic.

## Git

- Conventional Commits. One topic per PR.
- Merge: rebase when the commits are logically separate, squash otherwise.
- PR already merged → branch anew from `origin/main`, open a new PR.
- Force-push: `--force-with-lease` on own branches only.

## Boundaries

- `sudo`, system packages, global installs: the user runs them; ask with what and why.
- Running user processes stay up; test on other ports.
- Language: code, comments, docs, commits in English.

## Gotchas

- mise task scripts are Tera templates: wrap `{{ }}` (e.g. `go list -f`) in `{% raw %}`.
- `gofmt -l .` would walk `refs/`; the check formats only `go list ./...` package dirs.
- Release PRs get no CI by themselves: no `RELEASE_PLEASE_TOKEN` secret is set (by choice, for now), and PRs opened with `GITHUB_TOKEN` trigger no workflows. Before merging one, run CI by hand: `gh workflow run ci.yml --ref <release-please branch> -f e2e=true`, or close and reopen the PR. Adding the secret (fine-grained PAT, Contents + Pull requests read/write, or a GitHub App token) removes this step.
