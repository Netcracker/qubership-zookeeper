## Why

Internal builds cannot reach the public Alpine CDN, PyPI or the Go module proxy. Several Dockerfiles also force
`dl-cdn.alpinelinux.org/alpine/v3.24` into `/etc/apk/repositories`, so the package source cannot be redirected
without editing the file. The CI pre-check needs every Dockerfile that builds local code to accept mirror
overrides through `--build-arg`, while a plain `docker build .` keeps its current behaviour.

Renovate PRs also need to merge without manual work. The `main` ruleset requires an approving review, so Renovate
needs a workflow that approves its own verified PRs and a configuration that merges them itself. Digest pins on
container images create digest-only PRs that add noise, so images keep plain tags.

This change mirrors the same work in `qubership-rabbitmq`.

## What Changes

- Add one `APK_REPO` build ARG (default `""`, meaning "keep the base image repositories") to every in-scope
  Dockerfile stage that runs `apk`. Add a separate `RUN` block before the first `apk` call that writes
  `<APK_REPO>/v<major.minor>/{main,community}` to `/etc/apk/repositories` only when `APK_REPO` is set.
- Remove the hardcoded `dl-cdn.alpinelinux.org/alpine/v3.24` repository overrides from
  `backup-daemon/docker/Dockerfile`, `integration-tests/docker/Dockerfile` and `monitoring/docker/Dockerfile`.
- Add `PIP_INDEX_URL` (default `https://pypi.org/simple`) where pip runs: backup daemon, integration tests and
  monitoring.
- Add `GOPROXY` (default `https://proxy.golang.org,direct`) and `GOSUMDB` (default `sum.golang.org`) to the Go
  builder stages of `operator/Dockerfile` and `docker-zookeeper/docker/Dockerfile`, which run `go mod download`.
- Add a header comment to every touched Dockerfile that documents the overrides and one internal build example.
- Replace the hardcoded `rm /usr/lib/python3.14/EXTERNALLY-MANAGED` in the monitoring image with
  `rm -f /usr/lib/python3*/EXTERNALLY-MANAGED`, because the stage now uses the base image Alpine release.
- Mark `qubership-zookeeper-monitoring` and `qubership-docker-zookeeper` with `"skip-local-build": true` in
  `.qubership/docker-build-config.cfg`.
- Add `.github/workflows/renovate-approve.yaml`, a reusable workflow that approves a Renovate PR when every commit
  is verified and authored by `renovate[bot]`.
- Update `renovate.json`: `automergeType: pr`, `automergeStrategy: squash`, `platformAutomerge: false`, never pin
  container image digests, and disable digest-only updates for container images.

**BREAKING:** No.

- A build without `--build-arg` resolves the same packages from the base image repositories. For stages that used
  to force Alpine v3.24, the base image's own Alpine release now applies.
- Image names, tags, contexts and platforms are unchanged. No `ENV` is added, so no mirror URL reaches the image.

## Capabilities

### New Capabilities

- `dockerfile-package-mirrors`: build-time overrides for Alpine, PyPI and Go module sources, with unchanged
  default builds, and the local-build opt-out for third-party product images.
- `renovate-dependency-updates`: Renovate automerge through approved PRs and plain image tags without digest
  pins.

### Modified Capabilities

None.

## Impact

- `backup-daemon/docker/Dockerfile`, `docker-zookeeper/docker/Dockerfile`, `integration-tests/docker/Dockerfile`,
  `monitoring/docker/Dockerfile`, `operator/Dockerfile`.
- `.qubership/docker-build-config.cfg`.
- `.github/workflows/renovate-approve.yaml` (new), `renovate.json`.
- Not changed: `docker-transfer/Dockerfile` (`FROM scratch`, only copies charts and docs) and
  `operator/dev-kit/Dockerfile` (developer tooling image based on `quay.io` with `microdnf`, not built by CI).
