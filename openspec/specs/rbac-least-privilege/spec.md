# rbac-least-privilege Specification

## Purpose

The zookeeper-service Helm chart grants Kubernetes permissions only through explicit resource lists. Roles and the deployment-user permissions in the installation guide stay at least privilege, with no `*` wildcards.

## Requirements

### Requirement: Chart roles contain no wildcard resources

Every `Role` and `ClusterRole` that the `zookeeper-service` chart renders SHALL list resources explicitly. No rule SHALL use `*` in `resources`, in `apiGroups` or in `verbs`, for any combination of chart values.

#### Scenario: Default values

- **WHEN** the chart is rendered with `helm template` using default values
- **THEN** no rendered `Role` or `ClusterRole` rule contains `*` in `apiGroups`, `resources` or `verbs`

#### Scenario: Optional components enabled

- **WHEN** the chart is rendered with monitoring, backup daemon and integration tests enabled, or renders the migration hooks
- **THEN** no rendered `Role` or `ClusterRole` rule contains `*` in `apiGroups`, `resources` or `verbs`

### Requirement: Operator role grants only the ZooKeeperService permissions it uses

The operator `Role` SHALL grant access to the `netcracker.com` group only through the following rules, which match the operator's kubebuilder RBAC markers: `zookeeperservices` with create, get, list, patch, update, watch and delete; `zookeeperservices/status` with get, patch and update; `zookeeperservices/finalizers` with update.

#### Scenario: Operator role rules

- **WHEN** the chart is rendered
- **THEN** the `<name>-service-operator` Role contains exactly those three rules for `netcracker.com`, and no other rule for that group

#### Scenario: Operator keeps working after install or upgrade

- **WHEN** the chart is installed or upgraded with the narrowed Role
- **THEN** the operator reconciles the `ZooKeeperService` resource and updates its status without a `forbidden` error on `netcracker.com`

#### Scenario: Integration tests pass

- **WHEN** the integration tests run on a cluster installed with the narrowed Role
- **THEN** the suites pass

### Requirement: Installation guide matches the narrowed permissions

The "Deployment Permissions" section of `docs/public/installation.md` SHALL list the `netcracker.com` permissions as the same three rules that the operator Role grants: `zookeeperservices`, `zookeeperservices/status` and `zookeeperservices/finalizers`, each with the same verbs.

#### Scenario: No wildcard in the documented deployment Role

- **WHEN** a reader checks the deployment-user Role in the "Deployment Permissions" section
- **THEN** it has exactly those three rules for `netcracker.com` and no `*` in `apiGroups`, `resources` or `verbs`

#### Scenario: Deployment user can grant the operator permissions

- **WHEN** a deployment user holding the documented permissions installs the chart
- **THEN** no escalation error names a `netcracker.com` resource
