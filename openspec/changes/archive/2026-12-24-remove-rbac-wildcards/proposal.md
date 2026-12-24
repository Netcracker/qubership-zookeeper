# Proposal

## Why

Ticket: CPCAP-17946

Deployment roles in production need explicit permissions. The RBAC wildcard check flags one Role in `operator/charts/helm/zookeeper-service` that grants `resources: ["*"]` under `apiGroups: netcracker.com`. The chart ships exactly one kind in that group, `ZooKeeperService` (plural `zookeeperservices`, see `crds/crd.yaml`), so the wildcard grants more than the operator needs and can be narrowed without losing access.

## What Changes

- **Operator Role** (`templates/role.yaml`, Role `<name>-service-operator`): replace the `netcracker.com` / `*` rule with three explicit rules matching the kubebuilder markers at `operator/controllers/zookeeperservice_controller.go:52-54` and `operator/config/rbac/role.yaml`:
  - `zookeeperservices`: create, get, list, patch, update, watch, delete
  - `zookeeperservices/status`: get, patch, update
  - `zookeeperservices/finalizers`: update
- **Installation guide** (`docs/public/installation.md`, "Deployment Permissions"): replace the `netcracker.com` / `*` rule in the deployment user's Role with the same three rules as the operator Role. Escalation prevention requires the deployer to hold every permission that the operator Role it creates grants.
- No new Helm values, no CRD or API change, no change to rendered resources other than the operator Role.

## Capabilities

### New Capabilities
- `rbac-least-privilege`: the Roles and ClusterRoles that the chart renders, and the deployment-user permissions documented in the installation guide, grant only explicit resources, with no `*` wildcards.

### Modified Capabilities

None. `openspec/specs/` is empty, so there is no existing capability to modify.

## Impact

- Files: `operator/charts/helm/zookeeper-service/templates/role.yaml`, `docs/public/installation.md`.
- Backward compatibility: the operator keeps every permission it uses today (the markers list all of them), so install and upgrade behaviour is unchanged.
- Risk: a missing verb or subresource shows up as a `forbidden` error on `netcracker.com` in the operator logs. Install, upgrade and the integration tests must be run on a cluster; this cannot be verified locally.
- Out of scope: the `apps` permissions that the installation guide already lacks (`daemonsets`, `replicasets`, and `watch` on `statefulsets`), to be fixed separately. A separate RBAC reference document is not part of this change.
