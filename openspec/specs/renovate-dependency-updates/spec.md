# renovate-dependency-updates Specification

## Purpose

TBD - the delta for this capability did not provide a Purpose. Update Purpose after archive.

## Requirements

### Requirement: Renovate PR Approval

The repository SHALL provide `.github/workflows/renovate-approve.yaml`, a `workflow_call` workflow with
top-level `permissions: contents: read`. It SHALL approve a pull request only when the PR author is
`renovate[bot]` and every commit is authored by `renovate[bot]` and carries a verified signature.

#### Scenario: Verified Renovate PR

- **WHEN** the workflow runs for a Renovate PR whose commits are all verified and authored by `renovate[bot]`
- **THEN** it approves the PR

#### Scenario: Foreign or unverified commit

- **WHEN** a Renovate PR contains a commit that is unverified or authored by another account
- **THEN** the workflow lists the rejected commits and does not approve the PR

#### Scenario: Non-Renovate PR

- **WHEN** the workflow runs for a PR opened by any other user
- **THEN** the approval job is skipped

### Requirement: Renovate Automerge

`renovate.json` SHALL set `automergeType` to `pr`, `automergeStrategy` to `squash` and `platformAutomerge` to
`false`, so Renovate merges an approved PR itself. The existing Go group rule and the `pipeline_branch` custom
manager SHALL be kept.

#### Scenario: Approved automerge PR

- **WHEN** a Renovate PR eligible for automerge is approved and its checks pass
- **THEN** Renovate squash-merges it on its next run

### Requirement: Plain Image Tags

Renovate SHALL NOT pin container image digests and SHALL NOT raise `digest` or `pinDigest` updates for the
`docker` datasource.

#### Scenario: Image with a plain tag

- **WHEN** Renovate processes a `FROM` line with a plain tag
- **THEN** it raises no PR that adds or updates an `@sha256:` digest
