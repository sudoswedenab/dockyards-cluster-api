# Changelog

## [0.3.0](https://github.com/sudoswedenab/dockyards-cluster-api/compare/v0.2.0...v0.3.0) (2026-12-01)


### ⚠ BREAKING CHANGES

* remove infrastructureRef reconciliation

### Features

* resolve talos controlplane via labels ([6a96dcb](https://github.com/sudoswedenab/dockyards-cluster-api/commit/6a96dcbba2dc96d0d71f16d6c34ffb8006f0ea18))
* update machine controller to support addresses ([99ce8c0](https://github.com/sudoswedenab/dockyards-cluster-api/commit/99ce8c0480624371931dc70d3fdbaa3b86f99dcf))


### Code Refactoring

* remove infrastructureRef reconciliation ([e61b878](https://github.com/sudoswedenab/dockyards-cluster-api/commit/e61b878e2fff0d7ebd35790abcba639d0ab95f8a))

## [0.2.0](https://github.com/sudoswedenab/dockyards-cluster-api/compare/v0.1.0...v0.2.0) (2026-09-15)


### ⚠ BREAKING CHANGES

* ensure compatibility with the upgraded ClusterAPI libraries

### Features

* update CAPI Cluster creation logic to wait for prerequisites to be created ([34893c1](https://github.com/sudoswedenab/dockyards-cluster-api/commit/34893c11e35e9701294407214c71250afcbe1371))


### Bug Fixes

* ensure TalosControlPlane naming is consistent with legacy format ([d9412f5](https://github.com/sudoswedenab/dockyards-cluster-api/commit/d9412f54eddefabbfcaab017fabd897f66ba5b50))
* update CAPI Cluster creation logic to supply spec ([e518bfa](https://github.com/sudoswedenab/dockyards-cluster-api/commit/e518bfa7e072316d08ade6c3b1d2560c76d69d74))


### Code Refactoring

* ensure compatibility with the upgraded ClusterAPI libraries ([14afc41](https://github.com/sudoswedenab/dockyards-cluster-api/commit/14afc410e7810e9e2bd04588ae23ec915db85a58))

## 0.1.0

- Historical release baseline before adopting release-please.
