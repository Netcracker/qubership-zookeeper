# Tasks

## 1. Operator Role

- [x] 1.1 In `operator/charts/helm/zookeeper-service/templates/role.yaml`, replace the `netcracker.com` / `"*"` rule with three rules: `zookeeperservices` (create, get, list, patch, update, watch, delete), `zookeeperservices/status` (get, patch, update) and `zookeeperservices/finalizers` (update). Verify with `helm template` that the `<name>-service-operator` Role has exactly these three `netcracker.com` rules.
- [x] 1.2 Compare the rendered rules with `operator/controllers/zookeeperservice_controller.go:52-54` and `operator/config/rbac/role.yaml` and verify that every verb of every marker is present and none is added.

## 2. Installation guide

- [x] 2.1 In `docs/public/installation.md`, "Deployment Permissions", replace the `netcracker.com` / `"*"` rule with the same three rules as the operator Role in 1.1. Verify that the section has no `*` and that its `netcracker.com` rules match the rendered operator Role.

## 3. Chart verification

- [x] 3.1 Run `helm lint` and the value profile loop from `AGENTS.md`, and verify that lint succeeds and every profile prints `PASS`.
- [x] 3.2 Render the chart with default values and with each value profile with monitoring, backup daemon and integration tests enabled, and verify that no `Role` or `ClusterRole` rule contains `*`.
- [x] 3.3 Search the chart's `templates/` for `*` in RBAC rules, and verify there is none. This covers the migration hook Role, which `helm template` does not render without a cluster.
- [x] 3.4 Run `make test` from `operator/` and `docker build` for `operator/`, and verify both succeed. No Go code changes, so this only confirms nothing else regressed.

## 4. Cluster verification (manual)

These steps need a cluster and cannot be done locally. The user runs them.

- [ ] 4.1 Fresh install with the narrowed Role and verify the install succeeds and the `ZooKeeperService` resource reaches the `Successful` condition. If the deployment user is limited to the documented permissions, also give them the `apps` permissions the guide lacks (see `design.md`).
- [ ] 4.2 Upgrade an existing release to the narrowed Role, and verify it succeeds. Check the operator logs for `forbidden` errors on `zookeeperservices`, `zookeeperservices/status` or `zookeeperservices/finalizers`. A `forbidden` error means a verb or subresource is missing: add it here and in the kubebuilder markers.
- [ ] 4.3 Run the integration tests, including `zookeeper_crud` and `zookeeper_backup_daemon` (`robot -i zookeeper_crudORzookeeper_backup_daemon ./tests`), and verify they pass.
