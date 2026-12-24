# Design

## Context

- The chart ships one kind in the `netcracker.com` group, `ZooKeeperService`. A `*` in `resources` also matches subresources. The plural name does not, so `/status` and `/finalizers` need their own entries.
- The operator's needs are already declared in the kubebuilder markers at `operator/controllers/zookeeperservice_controller.go:52-54` and mirrored in the generated `operator/config/rbac/role.yaml`. The Helm Role is hand-written, so it has drifted from those markers by using the wildcard.
- The operator sets the `ZooKeeperService` as controller owner of Services, Deployments and Secrets. Clusters that enforce owner reference permissions require `update` on `zookeeperservices/finalizers` for this.
- The hook, backup daemon and integration-tests Roles have no wildcard and no `netcracker.com` rule.
- The deployment user creates the operator Role, so Kubernetes escalation prevention requires that user to hold at least the same permissions. The installation guide's "Deployment Permissions" Role must therefore list the same resources.

## Goals / Non-Goals

**Goals:**
- No `*` in any rendered Role or ClusterRole rule.
- Operator permissions that cover everything its code uses today.

**Non-Goals:**
- Auditing or trimming other non-wildcard permissions (for example the operator's `daemonsets` and `replicasets` access).
- Adding the missing `apps` permissions to the installation guide.
- A new RBAC reference document.
- Changing the CRD, the operator code or its kubebuilder markers.

## Decisions

1. **Operator: mirror the kubebuilder markers as three rules.** Three explicit rules (`zookeeperservices`, `/status`, `/finalizers`) keep the markers and the chart Role aligned and keep the status and finalizer verbs minimal. Alternative: one rule listing all three resources with the union of verbs. Rejected because it would grant `create`, `delete` and `watch` on subresources that never use them.
2. **Docs: list the same three rules in the deployment-user Role.** The documented `netcracker.com` rules then match the operator Role one to one, which satisfies escalation prevention and grants the deployer no extra verbs on the subresources. Alternative: one rule listing all three resources with the full verb set. Rejected because it documents more than the deployer needs.
3. **Keep to `netcracker.com`.** The similar change in `qubership-opensearch` also lists `qubership.org`, at review request. The ZooKeeper operator Role does not grant that group today and the operator code does not use it, so adding it would widen permissions.

## Risks / Trade-offs

- [The operator needs a verb or subresource the markers do not list] → The markers are the generated source for `config/rbac/role.yaml`; a `forbidden` error on `netcracker.com` in the operator logs during install or upgrade means a rule is missing. Add the verb or subresource and update the markers.
- [A deployment user limited to the documented rules hits an escalation error on `apps` resources] → This gap exists today and is out of scope. Give the test user those permissions during cluster verification.

## Migration Plan

1. Merge the chart change. A normal `helm upgrade` replaces the operator Role; no data migration is needed.
2. Run install and upgrade on a cluster and watch the operator logs for `forbidden` errors.
3. Rollback: revert the commit, or restore the single `netcracker.com` rule in the operator Role.
