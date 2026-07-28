---
id: requirement:binary-naming
type: requirement
title: Binary Naming
---
The project exposes exactly one command name, `localotelviewer`, matching the Go module basename, repository name, container image name, and package name in every channel.

```yaml
canonical_name: localotelviewer
rationale:
  - go install derives the binary name from the module basename, so any other name is unreachable from that channel
  - homebrew formula name, nix pname, and mainProgram stay identical to the package name
  - one name removes the README and Dockerfile divergence
rules:
  - id: single_command
    statement: ship no alias binary and no symlink for a shorter name
  - id: docs_use_canonical
    statement: all documentation and concept examples spell the command localotelviewer
  - id: local_build_output
    statement: source build examples produce ./localotelviewer
migration:
  affected:
    - README.md and README.ja.md command examples
    - sampleapps README command examples
    - Dockerfile build output path already uses localotelviewer
    - existing flow concepts previously written with the short name
  breaking_change: users of a locally built binary under the old short name must rebuild or rename
references:
  - requirement:package-manager-install
  - requirement:simple-process-examples
  - system:go-implementation
```
