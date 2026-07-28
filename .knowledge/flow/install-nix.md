---
id: flow:install-nix
type: flow
title: Nix Install
---
Nix users run or install `localotelviewer` directly from the repository flake without a release artifact.

```yaml
commands:
  run_once: nix run github:shibukawa/localotelviewer -- process -- your-command
  run_pinned: nix run github:shibukawa/localotelviewer/v<version>
  install: nix profile install github:shibukawa/localotelviewer
  shell: nix shell github:shibukawa/localotelviewer
  local_dev: nix develop
steps:
  - id: resolve
    action: nix evaluates system:nix-flake for the current system
  - id: build
    action: buildGoModule compiles from source using the pinned vendorHash
  - id: cache
    action: subsequent invocations reuse the nix store path
  - id: verify
    action: localotelviewer version prints the flake version
platforms: [aarch64-darwin, x86_64-darwin, x86_64-linux, aarch64-linux]
prerequisites:
  - nix with experimental features nix-command and flakes enabled
notes:
  - first build compiles Go sources; later runs are instant from the store
  - importing overlays.default adds the package to a NixOS or home-manager configuration
  - no binary cache is published, so users build locally
references:
  - system:nix-flake
  - requirement:package-manager-install
  - flow:process-wrapper
```
