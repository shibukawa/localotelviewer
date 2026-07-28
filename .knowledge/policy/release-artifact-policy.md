---
id: policy:release-artifact-policy
type: policy
title: Release Artifact Policy
---
Release artifact policy fixes version identity, build flags, platform matrix, and archive layout so that Homebrew and Nix consume the same release contract.

```yaml
versioning:
  trigger: annotated git tag matching v<major>.<minor>.<patch>
  semver: required; prerelease tags are marked prerelease and excluded from the tap formula
  injection: build stamps the version with -X main.version=<version without leading v>
  source_of_truth: git tag, not the literal in main.go
  fallback: untagged local builds keep the compiled-in default and may print a dev suffix
build_flags:
  cgo: CGO_ENABLED=0
  flags: -trimpath -ldflags "-s -w -X main.version=<version>"
  generate: never run go generate during release; internal/viewer/web is committed
platform_matrix:
  required: [darwin/arm64, darwin/amd64, linux/amd64, linux/arm64]
  additional: [windows/amd64, windows/arm64]
rules:
  - id: no_upx_for_releases
    statement: do not compress release binaries with upx; it breaks macOS binaries and confuses package audits
    scope: upx stays in Dockerfile for the container image only
  - id: checksums_published
    statement: publish checksums.txt with sha256 for every archive
  - id: archive_shape
    statement: tar.gz for unix, zip for windows, named localotelviewer_<version>_<os>_<arch>
  - id: archive_contents
    statement: single executable at archive root plus LICENSE, README.md, README.ja.md
  - id: license_declared
    statement: every package declares AGPL-3.0-only
  - id: macos_signing
    statement: rely on the Go linker ad-hoc signature and no notarization; the cask clears com.apple.quarantine in postflight instead
references:
  - flow:release-publish
  - system:homebrew-tap
  - system:nix-flake
  - requirement:binary-naming
```
