---
id: decision:distribution-channels
type: decision
title: Distribution Channels
---
Homebrew is served from a self-owned tap using prebuilt release binaries, and Nix is served from an in-repository flake that builds from source.

```yaml
decision:
  homebrew:
    channel: system:homebrew-tap
    artifact: prebuilt archive from flow:release-publish
    package_kind: cask, because homebrew rejects formulae that install prebuilt binaries
    scope: macOS only; linux users are directed to nix, go install, or the container image
    cask_maintenance: generated and pushed by the release pipeline
  nix:
    channel: system:nix-flake
    artifact: source build with buildGoModule
    flake_maintenance: committed in this repository, updated by hand with the release version
reasoning:
  homebrew_prebuilt:
    benefit: no Go toolchain and no compile time on the user machine
    benefit_2: cask bump is automatic on every tag, so the tap never drifts
    cost: release pipeline must publish per-platform archives and checksums
    cost_2: cask downloads are quarantined, so the cask must clear the attribute in postflight
  nix_source:
    benefit: any commit, branch, or tag is runnable with nix run without waiting for a release
    benefit_2: idiomatic nix, reproducible, no per-platform hash table
    cost: vendorHash must be refreshed when go.mod changes
    enabled_by: internal/viewer/web build output is committed, so no npm step is needed
rejected:
  homebrew_core:
    reason: notability bar plus an external pull request per release
  homebrew_source_formula:
    reason: forces a Go toolchain and build time on every user
  nix_prebuilt_fetchurl:
    reason: per-platform sha256 table to maintain and no source reproducibility
  nixpkgs_submission:
    reason: review latency and update chasing; revisit after adoption grows
open_for_later:
  - scoop or winget for Windows
  - nixpkgs submission once the tap and flake are stable
references:
  - requirement:package-manager-install
  - system:homebrew-tap
  - system:nix-flake
  - flow:release-publish
  - policy:release-artifact-policy
```
