---
id: system:nix-flake
type: system
title: Nix Flake
---
`flake.nix` in this repository builds the CLI from source with `buildGoModule` and exposes a package, a runnable app, an overlay, and a development shell.

```yaml
location: flake.nix and flake.lock at repository root
inputs:
  nixpkgs: nixos-unstable
  extra_inputs: none; systems are iterated with a local helper instead of flake-utils
systems: [aarch64-darwin, x86_64-darwin, x86_64-linux, aarch64-linux]
outputs:
  packages.<system>.default:
    builder: buildGoModule
    pname: localotelviewer
    version: mirrors the latest release tag; bumped manually after flow:release-publish
    src: repository root
    vendorHash: pinned hash of the Go module dependencies
    subPackages: unset, so checkPhase covers internal/viewer as well as the main package
    ldflags: ["-s" "-w" "-X" "main.version=<version>"]
    doCheck: true
    meta:
      mainProgram: localotelviewer
      license: agpl3Only
      platforms: unix
  apps.<system>.default: runs the package binary for nix run
  overlays.default: adds localotelviewer to an existing nixpkgs set
  devShells.<system>.default:
    packages: [go, gopls, nodejs, upx]
    purpose: webui development and container parity; not used by the package build
constraints:
  - id: no_network_in_build
    statement: the build must not run npm, vite, or go generate; internal/viewer/web is committed
  - id: vendor_hash_maintenance
    statement: vendorHash must be refreshed whenever go.mod or go.sum changes
  - id: ci_guard
    statement: a CI job runs nix build on linux so a stale vendorHash fails fast
  - id: tests_are_hermetic
    statement: go tests stub the download client, so doCheck stays enabled
references:
  - flow:install-nix
  - decision:distribution-channels
  - system:go-implementation
  - requirement:binary-naming
```
