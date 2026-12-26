# Changelog

## [0.6.0](https://github.com/kanywst/chonk/compare/v0.5.1...v0.6.0) (2026-12-26)


### Features

* chonk, a disk view grouped by owner that reclaims with each owner's own command ([fd01fdb](https://github.com/kanywst/chonk/commit/fd01fdb87baa0e7b8b9a7c2e92e1542129b05014))
* **demo:** canned machine and a recorded demo.gif ([9162372](https://github.com/kanywst/chonk/commit/9162372d01a34ade5bb620cce39a886f4e53aec0))
* **owner:** claim the NuGet package cache and .NET single-file extractions ([#11](https://github.com/kanywst/chonk/issues/11)) ([07bbeea](https://github.com/kanywst/chonk/commit/07bbeea15b79a24f1be189d6bb554af2e7c8ebfa))
* **owner:** identify Playwright browser cache ([#26](https://github.com/kanywst/chonk/issues/26)) ([e449413](https://github.com/kanywst/chonk/commit/e4494132406cbbd4cdc06d4dd811e23ad8fffc4e))
* record a snapshot every day via a launchd agent (schedule on) ([#3](https://github.com/kanywst/chonk/issues/3)) ([711923f](https://github.com/kanywst/chonk/commit/711923ffe590e266287116cb2d9c05fd96561018))
* say what nothing needs any more ([#5](https://github.com/kanywst/chonk/issues/5)) ([5be18a1](https://github.com/kanywst/chonk/commit/5be18a17f47a2e2fefb2f23d209031b396754961))
* tie processes to owners, and show snapshots and space outside the scan ([4752869](https://github.com/kanywst/chonk/commit/47528699e36bc326433c80b59d0fe407aa376db5))


### Bug fixes

* close the gaps a review found ([05d00a3](https://github.com/kanywst/chonk/commit/05d00a3389edf8607bde7e0e36ee4e2c6c230425))
* measure outside-the-scan against each scanned volume's own usage ([#17](https://github.com/kanywst/chonk/issues/17)) ([67dea6f](https://github.com/kanywst/chonk/commit/67dea6ff2315044f346d158ff14fd49550ecad98))
* **tui:** no running-process warning for a trim, which removes nothing ([23faf92](https://github.com/kanywst/chonk/commit/23faf92ec6a1666549e47523cd33549a43329f77))


### Performance

* **walk:** read directories with getattrlistbulk on macOS ([7a3e9c8](https://github.com/kanywst/chonk/commit/7a3e9c814906aab6c3852bfde4d973b937edcf85))

## [0.5.1](https://github.com/kanywst/chonk/compare/v0.5.0...v0.5.1) (2026-12-27)

Last release. The repository is archived and the Go module is marked deprecated.

## [0.5.0](https://github.com/kanywst/chonk/compare/v0.4.1...v0.5.0) (2026-12-22)


### Features

* **owner:** identify Playwright browser cache ([#26](https://github.com/kanywst/chonk/issues/26)) ([e449413](https://github.com/kanywst/chonk/commit/e4494132406cbbd4cdc06d4dd811e23ad8fffc4e))

## [0.4.1](https://github.com/kanywst/chonk/compare/v0.4.0...v0.4.1) (2026-12-05)


### Bug fixes

* measure outside-the-scan against each scanned volume's own usage ([#17](https://github.com/kanywst/chonk/issues/17)) ([67dea6f](https://github.com/kanywst/chonk/commit/67dea6ff2315044f346d158ff14fd49550ecad98))

## [0.4.0](https://github.com/kanywst/chonk/compare/v0.3.0...v0.4.0) (2026-11-20)


### Features

* **owner:** claim the NuGet package cache and .NET single-file extractions ([#11](https://github.com/kanywst/chonk/issues/11)) ([07bbeea](https://github.com/kanywst/chonk/commit/07bbeea15b79a24f1be189d6bb554af2e7c8ebfa))

## [0.3.0](https://github.com/kanywst/chonk/compare/v0.2.0...v0.3.0) (2026-11-08)


### Features

* say what nothing needs any more ([#5](https://github.com/kanywst/chonk/issues/5)) ([5be18a1](https://github.com/kanywst/chonk/commit/5be18a17f47a2e2fefb2f23d209031b396754961))

## [0.2.0](https://github.com/kanywst/chonk/compare/v0.1.0...v0.2.0) (2026-11-05)


### Features

* record a snapshot every day via a launchd agent (schedule on) ([#3](https://github.com/kanywst/chonk/issues/3)) ([711923f](https://github.com/kanywst/chonk/commit/711923ffe590e266287116cb2d9c05fd96561018))

## 0.1.0 (2026-11-04)


### Features

* chonk, a disk view grouped by owner that reclaims with each owner's own command ([fd01fdb](https://github.com/kanywst/chonk/commit/fd01fdb87baa0e7b8b9a7c2e92e1542129b05014))
* **demo:** canned machine and a recorded demo.gif ([9162372](https://github.com/kanywst/chonk/commit/9162372d01a34ade5bb620cce39a886f4e53aec0))
* tie processes to owners, and show snapshots and space outside the scan ([4752869](https://github.com/kanywst/chonk/commit/47528699e36bc326433c80b59d0fe407aa376db5))


### Bug fixes

* close the gaps a review found ([05d00a3](https://github.com/kanywst/chonk/commit/05d00a3389edf8607bde7e0e36ee4e2c6c230425))
* **tui:** no running-process warning for a trim, which removes nothing ([23faf92](https://github.com/kanywst/chonk/commit/23faf92ec6a1666549e47523cd33549a43329f77))


### Performance

* **walk:** read directories with getattrlistbulk on macOS ([7a3e9c8](https://github.com/kanywst/chonk/commit/7a3e9c814906aab6c3852bfde4d973b937edcf85))
