## Context

See proposal.md, section Why, for the motivation.

The repository builds six images from `.qubership/docker-build-config.cfg`. All in-scope stages are Alpine based.
The Dockerfiles use CRLF line endings. No `FROM` line carries an `@sha256:` digest, so there is nothing to unpin.
The change follows the `customize-dockerfile-registries` skill and the matching `qubership-rabbitmq` change.

## Goals / Non-Goals

**Goals:**

- Redirect Alpine, PyPI and Go module downloads with `--build-arg` only.
- Keep a plain `docker build .` equivalent to today, apart from no longer forcing Alpine v3.24.
- Let Renovate automerge its own PRs under the `main` review requirement.

**Non-Goals:**

- Parameterizing base image registries (Docker Hub, `ghcr.io`, `quay.io`) or upstream download hosts
  (`archive.apache.org`, `repo1.maven.org`, `github.com`).
- Bumping any dependency or removing `apk upgrade` layers.
- Wiring `renovate-approve.yaml` into a caller workflow. It is a `workflow_call` workflow, as in
  `qubership-rabbitmq`.

## Decisions

### Scope gate per Dockerfile

| Dockerfile                            | Decision | Reason                                                                         |
| ------------------------------------- | -------- | ------------------------------------------------------------------------------ |
| `operator/Dockerfile`                 | Edit     | Builds the Go operator; final stage runs `apk`.                                |
| `docker-zookeeper/docker/Dockerfile`  | Edit     | Compiles the local Go helper `zookeeper-assistant` (`main.go`); runs `apk`.    |
| `backup-daemon/docker/Dockerfile`     | Edit     | Installs local Python scripts; runs `apk` and `pip`; had a `dl-cdn` override.  |
| `integration-tests/docker/Dockerfile` | Edit     | Packages local Robot tests and a Python checker; runs `apk` and `pip`.         |
| `monitoring/docker/Dockerfile`        | Edit     | Packages and unit-tests local Python exec scripts; runs `apk` and `pip`.       |
| `docker-transfer/Dockerfile`          | Skip     | `FROM scratch` with two `COPY` lines; no package manager or download.          |
| `operator/dev-kit/Dockerfile`         | Skip     | Developer tooling image (`quay.io` operator-sdk, `microdnf`), not built by CI. |

### One APK ARG, derived release path

`APK_REPO` holds only the mirror base. The Alpine release comes from `/etc/alpine-release`, so a base image bump
needs no Dockerfile change. An empty value leaves the base image repositories in place. The block is its own
`RUN` before the first `apk` call, in the stage that runs `apk`. Every ARG is used in one stage only, so it is
declared once after that stage's `FROM`.

### Build ARGs, not ENV

Docker exports build ARGs to every `RUN`, so `pip` reads `PIP_INDEX_URL` and `go` reads `GOPROXY` and `GOSUMDB`
without further wiring. No `ENV` is added, so mirror URLs do not reach the shipped image.

### Local build opt-out

`skip-local-build: true` is set for components whose payload is a third-party product, as `qubership-rabbitmq`
does for its RabbitMQ and Telegraf images:

- `qubership-docker-zookeeper`: Temurin base plus the Apache ZooKeeper distribution from `archive.apache.org`,
  Jolokia from Maven Central, and the JMX exporter and async-profiler from GitHub releases. The local Go helper is
  small; the image cannot be built from mirrors alone.
- `qubership-zookeeper-monitoring`: a Telegraf image with exec scripts, the same shape as the RabbitMQ Telegraf
  image.

The operator, integration tests, transfer and backup daemon images keep local builds.

### Renovate

The configuration matches `qubership-rabbitmq`: Renovate merges PRs itself (`platformAutomerge: false`,
squash), after `renovate-approve.yaml` approves them. The approval requires every commit to be authored by
`renovate[bot]` and to carry a verified signature. Container images keep plain tags: `pinDigests: false`, and
`digest` and `pinDigest` updates are disabled. The existing Go group rule and the `pipeline_branch` custom
manager are kept unchanged.

## Risks / Trade-offs

| Risk                                                                                            | Mitigation                                                                                                                           |
| ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Stages that forced Alpine v3.24 now use the base image release, which can change package versions | No interpreter path is hardcoded; `EXTERNALLY-MANAGED` is removed with a glob. The `apk upgrade` layers stay.                         |
| The mirror does not serve `<base>/v<major.minor>/{main,community}`                              | Documented in the header; the build fails inside `apk`, not silently.                                                                 |
| `GOSUMDB=off` drops checksum verification                                                       | Documented in the header comment; the default keeps `sum.golang.org`.                                                                 |
| Images without digest pins can change under the same tag                                        | Renovate still raises tag updates; this is the same trade-off as in `qubership-rabbitmq`.                                            |
