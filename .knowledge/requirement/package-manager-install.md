---
id: requirement:package-manager-install
type: requirement
title: Package Manager Install
---
Users must install the CLI through Homebrew or Nix without cloning the repository, installing Node.js, or building the web UI.

```yaml
requirements:
  homebrew:
    command: brew install shibukawa/tap/localotelviewer
    upgrade: brew upgrade localotelviewer
    platforms: [darwin-arm64, darwin-amd64]
    linux: not offered; homebrew installs casks on macOS only
    user_prerequisites: brew only
    build_on_user_machine: false
  nix:
    commands:
      - nix run github:shibukawa/localotelviewer
      - nix profile install github:shibukawa/localotelviewer
    systems: [aarch64-darwin, x86_64-darwin, x86_64-linux, aarch64-linux]
    user_prerequisites: nix with flakes and nix-command enabled
    build_on_user_machine: true
  shared:
    installed_command: requirement:binary-naming
    no_npm: install path must never run npm or vite
    verification: localotelviewer version prints the released semver without leading v
    first_run: viewer and OTLP receiver work offline; only language helper downloads need network
unchanged_channels:
  container: ghcr.io/shibukawa/localotelviewer
  go_install: go install github.com/shibukawa/localotelviewer@latest
  source_build: go build in a repository checkout
linux_coverage: nix, go install, container image, and release archives cover linux
references:
  - requirement:binary-naming
  - decision:distribution-channels
  - flow:install-homebrew
  - flow:install-nix
  - requirement:ephemeral-local-first
```
