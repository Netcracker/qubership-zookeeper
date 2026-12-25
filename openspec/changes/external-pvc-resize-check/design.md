# Design

## Context

The chart renders one `ZooKeeperService` CR (`templates/cr.yaml`). The operator creates and updates the claims from that CR:

- Server data: `pvc-<cr>-<id>`, built by `NewZooKeeperPersistentVolumeClaimForCR`, sized from `zooKeeper.storage.size`. `growServerDataClaim` grows it in place and rejects a shrink.
- Snapshots: `zooKeeper.snapshotStorage.persistentVolumeClaimName`, defaulting to `pvc-<cr>-snapshots` and sized from `volumeSize`. Types are `standalone`, `predefined`, `storage_class`, and `predefined_claim`. The ZooKeeper reconciler skips `standalone` for snapshots.
- Backup storage: `backupDaemon.backupStorage`, built through the same `processSnapshotsPersistentVolumeClaim`. Its claim name also defaults to `pvc-<cr>-snapshots`.

The external resizer job scales every pod down, including the operator, sets the claims to the new size, marks them, and exits. Only the next Helm or Argo CD upgrade brings the pods back.

Every existing claim goes through `createPersistentVolumeClaim` → `updatePersistentVolumeClaim`. This path runs only when the ZooKeeper, backup daemon, or global spec hash changes, or after an operator restart, because `ResourceHashes` lives in memory.

The chart already calls `lookup` in `zookeeper.groupMigrationRequired` (`_helpers.tpl`). The CR name is `include "zookeeper.name" .`. See proposal.md for why this change is needed and specs/pvc-external-resize/spec.md for the required behavior.

## Goals / Non-Goals

**Goals:**

- Stop a release whose values disagree with an annotated claim, before any object is applied.
- Clear the marker with no new RBAC, Job, or hook.

**Non-Goals:**

- Checking `status.capacity` or the bound PV size.
- Changing the resizer pipeline or the annotation key or value.
- Checking excess server claims with ids above `zooKeeper.replicas`.

## Decisions

### Compare against `spec.resources.requests.storage`

The chart reads the claim's `spec.resources.requests.storage`. The resizer writes this field, and the CR size values map to it. `status.capacity` and the PV size are not used: capacity can lag behind or be rounded up by the provisioner, and the chart values describe the request, not the provisioned size.

### Validate in a helper included from `cr.yaml`

Add two helpers to `_helpers.tpl` and include `zookeeper.validateResizedPvcs` at the top of `cr.yaml`. There is no intermediate list of claims.

- `zookeeper.validateResizedPvc` checks one claim. It takes a dict with `name` (claim name), `namespace` (claim namespace), `size` (desired size), and `key` (values key). It runs `lookup "v1" "PersistentVolumeClaim" .namespace .name`. Callers pass `.Release.Namespace`, or `$.Release.Namespace` inside the replica loop: inside a named template `$` is the passed dict, not the root context. If the claim exists, has the `pvc-changed-by-job-from` annotation, and its stored size differs from `size`, it returns the error line `PVC <name> was resized to <current> by the volume resizer, but <key> is <size>. Set <key> to <current> and retry.` Otherwise it returns an empty string.
- `zookeeper.validateResizedPvcs` calls the single-claim helper on the spot for each claim and appends every non-empty result to an error list:
  - `pvc-<cr>-<i>` for `i` in `1..zooKeeper.replicas`, with `zooKeeper.storage.size` (default `2Gi`, as in `cr.yaml`).
  - The snapshots claim, when `zooKeeper.snapshotStorage.persistentVolumeType` is set and is neither `predefined_claim` nor `standalone` (ZooKeeper uses an `emptyDir` for `standalone`, and the default name would otherwise point at the backup daemon's claim), with `volumeSize` (default `1Gi`).
  - The backup storage claim, when `backupDaemon.install` is true and `backupStorage.persistentVolumeType` is set and is not `predefined_claim`, with `backupStorage.volumeSize` (default `1Gi`). The name defaults to `pvc-<cr>-snapshots`.

  If the error list is not empty, it calls `fail` once with every line, so the user sees all mismatched claims in one run.

Alternative: a `pre-upgrade` hook Job that checks claims with `kubectl`. That needs an image, a ServiceAccount, and RBAC, and it fails later in the upgrade. `lookup` fails during rendering, before anything is applied. Per-name `lookup` is preferred over listing all claims, because it needs only `get` on known names.

### Compare sizes as strings in Helm

The helper compares `toString <value>` with `index $pvc.spec.resources.requests "storage"` using `eq`. The documentation specifies sizes in Gi, for example `5Gi` or `100Gi`, so plain string equality is enough. `toString` also covers a plain integer value.

Alternative: a template helper that parses quantities into bytes. Rejected as needless complexity. When the strings differ, the error message prints the exact stored string, so the user can copy it into values.

### Operator removes the annotation without comparing sizes

In `updatePersistentVolumeClaim`, `growServerDataClaim` runs first and is unchanged. A `pvc-changed-by-job-from` annotation on the found claim then counts as a change, alongside a size or `global.pvc.annotations` change, so the early return is skipped. The marker is deleted once, after the `global.pvc.annotations` copy, and the existing `Client.Update` call writes the claim. The operator does not compare sizes: Helm checked them when it rendered the custom resource, so by the time the operator reconciles, the sizes match.

This applies to every claim type that reaches this function. For `predefined_claim`, the desired object is a second copy of the found claim that still carries the marker. Deleting after the copy step keeps the copy from restoring it.

Alternative: repeat the size comparison in the operator as a backstop for renders where `lookup` returns nothing. Not chosen, to keep a single place that owns the check.

Alternative: run the cleanup in a separate pass on every reconcile, outside the hash gate. Not chosen: after a resizer run, the operator only comes back with the next upgrade, so it starts with empty hashes and its first reconcile processes every claim. Keeping the logic inside the existing claim update avoids a second Get/Update path.

### Shared snapshots/backup claim

When the snapshots and backup storage both resolve to `pvc-<cr>-snapshots` with different `volumeSize` values, the chart reports the annotated claim against each key that disagrees, in the same `fail` message. Today the operator already reconciles that claim from both specs, so this case gains no new conflict.

## Risks / Trade-offs

- [`lookup` returns nothing in `helm template` and `--dry-run` without `=server`] → No size check runs there, but these renders do not deploy anything. `helm install`/`upgrade` run `lookup` against the cluster, and the project's Argo CD plugin is configured to render against the cluster so `lookup` returns live objects there too. Every deployment is therefore checked, and the operator only reconciles matching sizes.
- [The marker could stay if the operator never processed the claim again] → Does not happen after a resizer run: the job leaves the operator scaled down, the upgrade that restores it has already passed the Helm check, and the restarted operator starts with empty hashes, so its first reconcile processes every claim and removes the marker.
- [The Helm user lacks `get` on PVCs] → `lookup` returns nothing, the same as for a missing claim, so the check is silently skipped and the operator then reconciles normally. This is not fail-safe. Document the `get` grant on `persistentvolumeclaims` in the release namespace as a requirement, and state that the check is skipped without it.
- [A size written in another unit, e.g. `2048Mi` vs a stored `2Gi`] → The documentation specifies sizes in Gi. If another unit is used anyway, the release fails, and the message shows the exact stored string to put in values.
- [A user deliberately put `pvc-changed-by-job-from` in `global.pvc.annotations`] → The operator adds it when `global.pvc.annotations` changes and removes it on a later claim pass, so the Helm check switches on and off. This is not a supported setup. The docs will say the key is reserved.

## Migration Plan

1. Release the chart and the operator together. Neither needs a CRD or values change.
2. After the resizer runs, set the size values to the sizes the resizer applied, then run `helm upgrade`. The operator clears the annotation on its next claim pass.
3. Rollback: an older chart skips the check, and an older operator ignores the annotation. A server data claim that was shrunk and is paired with old larger values would be grown again by an older operator. Restore matching values before rolling back.
