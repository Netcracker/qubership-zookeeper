## 1. Dockerfile package mirrors

- [x] 1.1 Apply the scope gate to every Dockerfile outside `charts/` and record skipped files
- [x] 1.2 Add `APK_REPO` and the APK mirror block to the operator, ZooKeeper, backup daemon, integration tests
      and monitoring Dockerfiles
- [x] 1.3 Remove the hardcoded `dl-cdn.alpinelinux.org` overrides
- [x] 1.4 Add `PIP_INDEX_URL` to the backup daemon, integration tests and monitoring Dockerfiles
- [x] 1.5 Add `GOPROXY` and `GOSUMDB` to the Go builder stages of the operator and ZooKeeper Dockerfiles
- [x] 1.6 Add the header comment to every touched Dockerfile
- [x] 1.7 Replace the hardcoded `python3.14` path in the monitoring Dockerfile with a glob
- [x] 1.8 Preserve CRLF line endings

> Covers: Package Mirror Build Arguments, Unchanged Default Build, No Mirror URLs in the Image

---

## 2. Build configuration

- [x] 2.1 Add `"skip-local-build": true` to `qubership-zookeeper-monitoring` and `qubership-docker-zookeeper`

> Covers: Local Build Opt-out for Third-Party Product Images

---

## 3. Renovate

- [x] 3.1 Add `.github/workflows/renovate-approve.yaml`, identical to `qubership-rabbitmq`
- [x] 3.2 Add `automergeType`, `automergeStrategy` and `platformAutomerge` to `renovate.json`
- [x] 3.3 Add the docker rules that disable digest pinning and digest-only updates
- [x] 3.4 Keep the Go group rule and the `pipeline_branch` custom manager
- [x] 3.5 Validate `renovate.json` and `.qubership/docker-build-config.cfg` as JSON

> Covers: Renovate PR Approval, Renovate Automerge, Plain Image Tags
