---
id: flow:install-homebrew
type: flow
title: Homebrew Install
---
macOS users install `localotelviewer` from the project tap and get a prebuilt binary on PATH.

```yaml
commands:
  install: brew install shibukawa/tap/localotelviewer
  install_explicit_tap:
    - brew tap shibukawa/tap
    - brew install --cask localotelviewer
  upgrade: brew upgrade localotelviewer
  uninstall: brew uninstall --cask localotelviewer
steps:
  - id: tap
    action: brew resolves shibukawa/tap to system:homebrew-tap
  - id: fetch
    action: download the archive for the current arch and verify its sha256
  - id: unquarantine
    action: cask postflight removes com.apple.quarantine so Gatekeeper does not block the binary
  - id: link
    action: link localotelviewer into the brew prefix bin directory
  - id: verify
    action: localotelviewer version prints the installed semver
platforms: [darwin-arm64, darwin-amd64]
notes:
  - no Go toolchain, Node.js, or build step on the user machine
  - linux homebrew is not supported because brew installs casks on macOS only
  - README install section must present this as the default macOS path and point linux users to flow:install-nix
references:
  - system:homebrew-tap
  - requirement:package-manager-install
  - flow:install-nix
  - flow:process-wrapper
```
