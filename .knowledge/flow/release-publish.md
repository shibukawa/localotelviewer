---
id: flow:release-publish
type: flow
title: Release Publish
---
A version tag builds cross-platform archives, publishes a GitHub release, and bumps the Homebrew tap formula in one pipeline.

```yaml
trigger:
  push_tag: v*
  manual: workflow_dispatch for dry runs
tool:
  name: goreleaser
  config: .goreleaser.yaml
  workflow: .github/workflows/release.yml
steps:
  - id: checkout
    action: checkout with fetch-depth 0 so goreleaser sees tags
  - id: setup-go
    action: install the Go version declared in go.mod
  - id: verify
    action: go test ./... must pass before any artifact is produced
  - id: build
    action: cross compile the matrix in policy:release-artifact-policy with its build flags
  - id: package
    action: produce archives and checksums.txt per policy:release-artifact-policy
  - id: release
    action: create the GitHub release with archives, checksums, and generated changelog
  - id: bump-tap
    action: render the cask and push it to system:homebrew-tap
  - id: bump-flake
    action: manual follow-up that updates the version in system:nix-flake
credentials:
  github_token: default GITHUB_TOKEN for the release in this repository
  tap_token: separate fine-grained PAT secret with contents write on the tap repository
constraints:
  - never run npm or go generate in this pipeline
  - never run upx on release binaries
  - a prerelease tag publishes the GitHub release but does not bump the tap cask
  - the container workflow stays independent and keeps building on main and on tags
failure_handling:
  - a failed test or build must abort before the GitHub release is created
  - a failed tap push leaves the GitHub release intact and is retried by re-running the job
references:
  - policy:release-artifact-policy
  - system:homebrew-tap
  - system:nix-flake
  - decision:distribution-channels
```
