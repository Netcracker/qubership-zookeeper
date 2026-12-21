# Proposal

Implements CPCAP-16978.

## Why

An automatic persistent volume resizer pipeline runs outside this chart. It scales down all pods, resizes the volumes (shrinking them and handling storage classes that cannot expand), and marks every claim it changed with the `pvc-changed-by-job-from` annotation. If the Helm values still hold the old size, the next deployment works against the resizer. The operator grows a shrunk server data claim back, or the rendered custom resource silently disagrees with the real volume. A user who forgot to update the values must get a clear failure before anything is applied.

## What Changes

- The Helm chart looks up existing operator-managed PVCs that carry the `pvc-changed-by-job-from` annotation. It fails the install or upgrade when the claim's `spec.resources.requests.storage` value differs from the size in the Helm values. The two are compared as strings exactly as written, for example `5Gi` or `100Gi`, because the documentation specifies sizes in Gi. The error names each mismatched claim, its current size, the expected size, and the value to change.
- The size check covers ZooKeeper server data claims (`pvc-<name>-<id>`, `zooKeeper.storage.size`), the snapshots claim (`zooKeeper.snapshotStorage.volumeSize`), and the backup daemon storage claim (`backupDaemon.backupStorage.volumeSize`). Claims of type `predefined_claim` are skipped, because the chart does not set their size. The snapshots claim is also skipped for the `standalone` type, because ZooKeeper then uses an `emptyDir`.
- PVCs without the annotation keep today's behavior: a larger server data size grows the claim and a smaller size is rejected.
- The operator removes the `pvc-changed-by-job-from` annotation from every claim it manages. It does not compare sizes again: the size check belongs to the Helm render of the custom resource.
- Documentation describes the resizer workflow: update the size values to the resized size, then upgrade.
- Not **BREAKING**: there is no CRD or values schema change. Releases without annotated claims render and reconcile as before.

## Capabilities

### New Capabilities

- `pvc-external-resize`: How the chart and the operator treat persistent volume claims that an external resizer has changed and marked with `pvc-changed-by-job-from`, covering the size consistency check and the annotation cleanup.

### Modified Capabilities

- None. `openspec/specs/` has no capabilities yet. The unarchived `resize-zookeeper-pvc` change defines in-place growth for unannotated claims, and this change leaves that behavior unchanged.

## Impact

- `operator/charts/helm/zookeeper-service/templates/_helpers.tpl`: new validation helper that uses `lookup` and compares `spec.resources.requests.storage` with the values as strings.
- `operator/charts/helm/zookeeper-service/templates/cr.yaml`: includes the validation helper so it runs on every install or upgrade.
- `operator/controllers/zookeeperservice_reconciler.go`: `updatePersistentVolumeClaim` removes the annotation. `zookeeperservice_reconciler_test.go` covers it.
- `docs/public/installation.md` and the troubleshooting docs/skill: the resizer workflow and the new error message.
- The user who runs Helm needs the `get` grant on PersistentVolumeClaims in the release namespace for the `lookup` check to run. Helm users normally have this already. `docs/public/installation.md` documents the grant.
