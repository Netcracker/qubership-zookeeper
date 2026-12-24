# dockerfile-package-mirrors Specification

## Purpose

TBD - the delta for this capability did not provide a Purpose. Update Purpose after archive.

## Requirements

### Requirement: Package Mirror Build Arguments

Every Dockerfile that builds or packages local code SHALL accept package mirror overrides as build ARGs. A stage
that runs `apk` SHALL declare `APK_REPO` with an empty default and SHALL, before its first `apk` call, write
`<APK_REPO>/v<major.minor>/main` and `<APK_REPO>/v<major.minor>/community` to `/etc/apk/repositories` only when
`APK_REPO` is not empty, with the release taken from `/etc/alpine-release`. A stage that runs `pip` SHALL declare
`PIP_INDEX_URL` with default `https://pypi.org/simple`. A stage that runs `go mod download` SHALL declare
`GOPROXY` with default `https://proxy.golang.org,direct` and `GOSUMDB` with default `sum.golang.org`. A Dockerfile
SHALL NOT hardcode `dl-cdn.alpinelinux.org` repositories.

#### Scenario: Alpine mirror set

- **WHEN** an image is built with `--build-arg APK_REPO=https://mirror.example.com/alpine`
- **THEN** every `apk` call in the stage resolves packages from
  `https://mirror.example.com/alpine/v<major.minor>/main` and `.../community`

#### Scenario: PyPI mirror set

- **WHEN** the backup daemon, integration tests or monitoring image is built with
  `--build-arg PIP_INDEX_URL=<index>`
- **THEN** `pip` installs packages from `<index>`

#### Scenario: Go proxy set

- **WHEN** the operator or ZooKeeper image is built with `--build-arg GOPROXY=<proxy>`
- **THEN** `go mod download` in the builder stage fetches modules from `<proxy>`

### Requirement: Unchanged Default Build

A build without `--build-arg` SHALL use the base image's own Alpine repositories, PyPI and the public Go proxy.
A Dockerfile SHALL NOT hardcode a Python interpreter version path.

#### Scenario: Plain build

- **WHEN** an image is built with `docker build` and no mirror build arguments
- **THEN** `/etc/apk/repositories` is the one shipped by the base image and packages come from public sources

#### Scenario: Base image Alpine release changes

- **WHEN** the monitoring base image ships a different Python 3 minor version
- **THEN** the `EXTERNALLY-MANAGED` marker is still removed and the build succeeds

### Requirement: No Mirror URLs in the Image

Mirror settings SHALL be build ARGs only and SHALL NOT be declared as `ENV`.

#### Scenario: Inspect a mirror build

- **WHEN** an image built with mirror build arguments is inspected with `docker image inspect`
- **THEN** its `Config.Env` contains no mirror URL

### Requirement: Local Build Opt-out for Third-Party Product Images

`.qubership/docker-build-config.cfg` SHALL set `"skip-local-build": true` for `qubership-docker-zookeeper` and
`qubership-zookeeper-monitoring`, and SHALL NOT set it for the operator, integration tests, transfer and backup
daemon components.

#### Scenario: Local build of all components

- **WHEN** the CI pre-check builds components locally
- **THEN** it skips the ZooKeeper and monitoring images and builds the other components
