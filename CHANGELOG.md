# Changelog

## [0.4.4](https://github.com/BlackDark/csi-driver-rclone/compare/v0.4.3...v0.4.4) (2027-01-02)


### Bug Fixes

* **deps:** update all digest updates ([#121](https://github.com/BlackDark/csi-driver-rclone/issues/121)) ([aaf37b3](https://github.com/BlackDark/csi-driver-rclone/commit/aaf37b364cc95a0e296f3ae89c821417d42ab15c))
* **deps:** update go modules (non-major) ([#120](https://github.com/BlackDark/csi-driver-rclone/issues/120)) ([db78f08](https://github.com/BlackDark/csi-driver-rclone/commit/db78f08a5a89d201a9e3043c5e71a385692b5c8c))
* **deps:** update go modules (non-major) ([#124](https://github.com/BlackDark/csi-driver-rclone/issues/124)) ([84188f0](https://github.com/BlackDark/csi-driver-rclone/commit/84188f0a9e6d986749a4d5731ea90b8c9af5a29c))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.40.4 ([#116](https://github.com/BlackDark/csi-driver-rclone/issues/116)) ([96c6e58](https://github.com/BlackDark/csi-driver-rclone/commit/96c6e583d307543a90a02335d33eff49ce7edbba))

## [0.4.3](https://github.com/BlackDark/csi-driver-rclone/compare/v0.4.2...v0.4.3) (2026-12-26)


### Bug Fixes

* **deps:** update go modules (non-major) ([#114](https://github.com/BlackDark/csi-driver-rclone/issues/114)) ([d1d5ea0](https://github.com/BlackDark/csi-driver-rclone/commit/d1d5ea053285f66f692d83dbcb9838be0ad09f88))
* **node:** report a lost mount when a publish replaces it first ([#110](https://github.com/BlackDark/csi-driver-rclone/issues/110)) ([f84adff](https://github.com/BlackDark/csi-driver-rclone/commit/f84adff1ffeee0bacc4cb04c4938482ce11a19ff))


### Refactoring

* merge duplicated helpers and drop redundant tests ([#109](https://github.com/BlackDark/csi-driver-rclone/issues/109)) ([f627a4c](https://github.com/BlackDark/csi-driver-rclone/commit/f627a4cea42956308568836203206ca481e68b6a))


### Documentation

* correct CI scope, token write-back and csi-driver-mergerfs notes ([#104](https://github.com/BlackDark/csi-driver-rclone/issues/104)) ([b1dea31](https://github.com/BlackDark/csi-driver-rclone/commit/b1dea3147ca1d62b4ff2669a77efa889c40336b4))

## [0.4.2](https://github.com/BlackDark/csi-driver-rclone/compare/v0.4.1...v0.4.2) (2026-12-22)


### Bug Fixes

* **e2e:** read volume health from either pod status field ([#105](https://github.com/BlackDark/csi-driver-rclone/issues/105)) ([1b71aa7](https://github.com/BlackDark/csi-driver-rclone/commit/1b71aa74db79f6bcad7e5e2613e36808a7a28bdc))

## [0.4.1](https://github.com/BlackDark/csi-driver-rclone/compare/v0.4.0...v0.4.1) (2026-12-22)


### Bug Fixes

* **deps:** update all digest updates ([#47](https://github.com/BlackDark/csi-driver-rclone/issues/47)) ([01d4880](https://github.com/BlackDark/csi-driver-rclone/commit/01d488070b9a240a42376f6cfd3055e3c276f179))
* **deps:** update all digest updates ([#58](https://github.com/BlackDark/csi-driver-rclone/issues/58)) ([18439ce](https://github.com/BlackDark/csi-driver-rclone/commit/18439ce554f7a66b5de374290f06d835b94ab510))
* **deps:** update go modules (non-major) ([#101](https://github.com/BlackDark/csi-driver-rclone/issues/101)) ([ed9bfdb](https://github.com/BlackDark/csi-driver-rclone/commit/ed9bfdbeae99d9fbc42afdda0934201fd7dbd582))
* **deps:** update go modules (non-major) ([#66](https://github.com/BlackDark/csi-driver-rclone/issues/66)) ([97d1b40](https://github.com/BlackDark/csi-driver-rclone/commit/97d1b40a7325194563274720f4b572d6d91e057d))
* **deps:** update go modules (non-major) ([#90](https://github.com/BlackDark/csi-driver-rclone/issues/90)) ([4d7de62](https://github.com/BlackDark/csi-driver-rclone/commit/4d7de6257681a439264435be37b0f0ef572608ff))
* **deps:** update go modules (non-major) ([#96](https://github.com/BlackDark/csi-driver-rclone/issues/96)) ([b97338e](https://github.com/BlackDark/csi-driver-rclone/commit/b97338ebea668732036dab328d27aad3aea05663))
* **deps:** update kubernetes monorepo to v0.37.4 ([#62](https://github.com/BlackDark/csi-driver-rclone/issues/62)) ([012aae5](https://github.com/BlackDark/csi-driver-rclone/commit/012aae5367caa741e5b4755e6ec319901b1dfd0a))
* **deps:** update module github.com/onsi/ginkgo/v2 to v2.35.0 ([#53](https://github.com/BlackDark/csi-driver-rclone/issues/53)) ([74fc431](https://github.com/BlackDark/csi-driver-rclone/commit/74fc431e074e2662faab46420ed49a53d8a47967))
* **deps:** update module golang.org/x/crypto to v0.60.0 ([#54](https://github.com/BlackDark/csi-driver-rclone/issues/54)) ([586e19d](https://github.com/BlackDark/csi-driver-rclone/commit/586e19d10e2e83c60d17340193edc6791ff7b862))
* **deps:** update module golang.org/x/crypto to v0.61.0 ([#67](https://github.com/BlackDark/csi-driver-rclone/issues/67)) ([9ed6e43](https://github.com/BlackDark/csi-driver-rclone/commit/9ed6e4366305652bd8b9d3d8f969c5324db121d6))
* **deps:** update module golang.org/x/crypto to v0.62.0 ([#91](https://github.com/BlackDark/csi-driver-rclone/issues/91)) ([ab3ab57](https://github.com/BlackDark/csi-driver-rclone/commit/ab3ab57cb71e76509bc5d537bd4f08d015aa7835))
* **deps:** update module k8s.io/client-go to v0.38.0 ([#94](https://github.com/BlackDark/csi-driver-rclone/issues/94)) ([f55ce80](https://github.com/BlackDark/csi-driver-rclone/commit/f55ce80f1298ff6ee8ac67c0c8335095c20809c3))
* **deps:** update module k8s.io/mount-utils to v0.38.0 ([#95](https://github.com/BlackDark/csi-driver-rclone/issues/95)) ([7074dad](https://github.com/BlackDark/csi-driver-rclone/commit/7074dad5ab0966aaa7ba672c2d189f51de68dbab))

## [0.4.0](https://github.com/BlackDark/csi-driver-rclone/compare/v0.3.1...v0.4.0) (2026-12-04)


### Features

* report hostPath Cache usage and remove Orphaned Caches opt-in ([69d7f15](https://github.com/BlackDark/csi-driver-rclone/commit/69d7f1572aa1b113a429b5b1ca9d2612c52ca91c)), closes [#44](https://github.com/BlackDark/csi-driver-rclone/issues/44)


### Refactoring

* **node:** key the volume lock by Cache key ([ff5af2f](https://github.com/BlackDark/csi-driver-rclone/commit/ff5af2f6d43b5ff2f145e13121b2e560cd1340dc))

## [0.3.1](https://github.com/BlackDark/csi-driver-rclone/compare/v0.3.0...v0.3.1) (2026-11-30)


### Bug Fixes

* **deps:** update go modules (non-major) ([#32](https://github.com/BlackDark/csi-driver-rclone/issues/32)) ([92d07c2](https://github.com/BlackDark/csi-driver-rclone/commit/92d07c27a52c38a9754e09d26af7c3b05591c995))
* **deps:** update kubernetes monorepo to v0.37.2 ([#28](https://github.com/BlackDark/csi-driver-rclone/issues/28)) ([bbc4e30](https://github.com/BlackDark/csi-driver-rclone/commit/bbc4e3033f55e9dae382aada99cac34913973cd0))
* **deps:** update kubernetes monorepo to v0.37.3 ([#37](https://github.com/BlackDark/csi-driver-rclone/issues/37)) ([fcbe50e](https://github.com/BlackDark/csi-driver-rclone/commit/fcbe50e8c3cad26b9378eba5a9cc09286d89fca5))
* **deps:** update module golang.org/x/crypto to v0.59.0 [security] ([#22](https://github.com/BlackDark/csi-driver-rclone/issues/22)) ([38983f0](https://github.com/BlackDark/csi-driver-rclone/commit/38983f0a80326bf1dafe4ae25b2f1ea052bb4612))
* render ServiceMonitor and PodMonitor without a CRD capability check ([#42](https://github.com/BlackDark/csi-driver-rclone/issues/42)) ([10da10e](https://github.com/BlackDark/csi-driver-rclone/commit/10da10ed39dc54109c65741946780aeeb04c2c1e))


### Documentation

* note that release PRs need a manual CI run ([#15](https://github.com/BlackDark/csi-driver-rclone/issues/15)) ([466a2c8](https://github.com/BlackDark/csi-driver-rclone/commit/466a2c8b92aac4b4e2c37b52bfb8f5289c35846e))

## [0.3.0](https://github.com/BlackDark/csi-driver-rclone/compare/v0.2.0...v0.3.0) (2026-10-28)


### Features

* write back refreshed OAuth tokens behind a refresh Lease ([#14](https://github.com/BlackDark/csi-driver-rclone/issues/14)) ([e82e198](https://github.com/BlackDark/csi-driver-rclone/commit/e82e1985ff7c6ad31e1875919e98696c38ce1eef))


### Bug Fixes

* **mountpod:** give rclone a writable HOME and cache home ([f5f9138](https://github.com/BlackDark/csi-driver-rclone/commit/f5f9138ff1cc15f068b99ac19e778ed801afa129))


### Documentation

* fix links to removed planning docs; move the allowlist into volume parameters ([593b15a](https://github.com/BlackDark/csi-driver-rclone/commit/593b15acbc562b00defef2bc7b7bbb93fad5d975))
* remove planning docs now that the driver is published ([7218d7d](https://github.com/BlackDark/csi-driver-rclone/commit/7218d7d975fe02c6280769707111138289c76b74))

## [0.2.0](https://github.com/BlackDark/csi-driver-rclone/compare/v0.1.0...v0.2.0) (2026-10-28)


### Documentation

* **agents:** images build in one cross-compiling job ([40d4d99](https://github.com/BlackDark/csi-driver-rclone/commit/40d4d99ff84655fd3cb953bb5bacea440f6724c7))
