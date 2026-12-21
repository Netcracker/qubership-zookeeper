# Spec Delta

## Purpose

Defines how the Helm chart and the operator treat persistent volume claims that an external resizer changed and marked with the `pvc-changed-by-job-from` annotation. Configured sizes must match the resized volumes, and the operator clears the marker.

## ADDED Requirements

### Requirement: Helm rejects a size that differs from a resized claim
The chart MUST fail the install or upgrade when an existing operator-managed claim carries `pvc-changed-by-job-from` and its `spec.resources.requests.storage` value differs from the size in the Helm values for that claim. The chart MUST compare the two as strings exactly as written, for example `5Gi` or `100Gi`, with no unit conversion.

#### Scenario: Server data claim was shrunk by the resizer
- **WHEN** `pvc-<name>-1` carries `pvc-changed-by-job-from` with `spec.resources.requests.storage` `1Gi` and `zooKeeper.storage.size` is `2Gi`
- **THEN** `helm upgrade` fails before any resource is applied

#### Scenario: Server data claim was grown by the resizer
- **WHEN** `pvc-<name>-2` carries `pvc-changed-by-job-from` with `spec.resources.requests.storage` `5Gi` and `zooKeeper.storage.size` is `2Gi`
- **THEN** `helm upgrade` fails before any resource is applied

#### Scenario: Values match the resized size
- **WHEN** every annotated claim has a `spec.resources.requests.storage` value equal to its configured size string
- **THEN** the install or upgrade proceeds

#### Scenario: Same size written in different units
- **WHEN** an annotated claim has `spec.resources.requests.storage` `2Gi` and the configured size is `2048Mi`
- **THEN** the install or upgrade fails

### Requirement: Failure message tells the user what to change
The Helm failure MUST name each mismatched claim, its current `spec.resources.requests.storage` value, the configured size, and the values key to update.

#### Scenario: Mismatch is reported
- **WHEN** the snapshots claim carries `pvc-changed-by-job-from` with `spec.resources.requests.storage` `3Gi` and `zooKeeper.snapshotStorage.volumeSize` is `1Gi`
- **THEN** the error message contains the claim name, `3Gi`, `1Gi`, and `zooKeeper.snapshotStorage.volumeSize`

### Requirement: Size check covers every chart-sized claim
The check MUST cover ZooKeeper server data claims for ids 1 to `zooKeeper.replicas` against `zooKeeper.storage.size`, the snapshots claim against `zooKeeper.snapshotStorage.volumeSize`, and, when the backup daemon is installed, the backup storage claim against `backupDaemon.backupStorage.volumeSize`. Claims of type `predefined_claim` MUST NOT be checked.

#### Scenario: Backup storage claim mismatch
- **WHEN** the backup daemon is installed with a persistent volume type other than `predefined_claim`, its claim carries `pvc-changed-by-job-from`, and its `spec.resources.requests.storage` differs from `backupDaemon.backupStorage.volumeSize`
- **THEN** the install or upgrade fails

#### Scenario: Predefined claim is resized
- **WHEN** the snapshots storage type is `predefined_claim` and that claim carries `pvc-changed-by-job-from` with any size
- **THEN** the chart does not fail because of that claim

### Requirement: Standalone snapshots are not checked
The chart MUST NOT check the snapshots claim when `zooKeeper.snapshotStorage.persistentVolumeType` is `standalone`, because ZooKeeper then uses an `emptyDir` instead of a claim.

#### Scenario: Standalone snapshots share the backup claim name
- **WHEN** the snapshots storage type is `standalone`, the backup daemon claim `pvc-<name>-snapshots` carries `pvc-changed-by-job-from`, and its `spec.resources.requests.storage` equals `backupDaemon.backupStorage.volumeSize` but differs from `zooKeeper.snapshotStorage.volumeSize`
- **THEN** the install or upgrade proceeds

### Requirement: Unannotated claims keep existing size handling
The chart MUST NOT fail because of a size difference on a claim without the `pvc-changed-by-job-from` annotation. The operator MUST keep growing an unannotated server data claim and rejecting a shrink, as before.

#### Scenario: Regular size increase
- **WHEN** `pvc-<name>-1` has no `pvc-changed-by-job-from` annotation, its `spec.resources.requests.storage` is `2Gi`, and `zooKeeper.storage.size` is `4Gi`
- **THEN** the upgrade proceeds and the operator grows the claim to `4Gi`

### Requirement: Rendering without cluster access still works
When no cluster state is available, as with `helm template` or a client-side dry run, the chart MUST render without failing because of the size check.

#### Scenario: Offline render
- **WHEN** `helm template` runs with default values
- **THEN** the chart renders successfully

### Requirement: Operator removes the resizer annotation
When an existing claim the operator manages carries `pvc-changed-by-job-from`, the operator MUST remove that annotation from the claim during its claim update. The operator MUST NOT compare sizes for this, because the size check belongs to the Helm render of the custom resource. The operator MUST leave other annotations on the claim unchanged.

#### Scenario: Values were updated to the resized size
- **WHEN** `pvc-<name>-1` carries `pvc-changed-by-job-from` with `spec.resources.requests.storage` `1Gi` and `zooKeeper.storage.size` is `1Gi`
- **THEN** after the reconcile the claim no longer has the `pvc-changed-by-job-from` annotation
- **AND** its `spec.resources.requests.storage` is still `1Gi`

#### Scenario: Other annotations are kept
- **WHEN** a claim carries `pvc-changed-by-job-from` and other annotations
- **THEN** after the reconcile only `pvc-changed-by-job-from` is removed

#### Scenario: Predefined claim carries the annotation
- **WHEN** the snapshots storage type is `predefined_claim` and that claim carries `pvc-changed-by-job-from`
- **THEN** after the reconcile the claim no longer has the annotation and its size is unchanged
