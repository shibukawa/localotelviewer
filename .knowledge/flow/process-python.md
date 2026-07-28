---
id: flow:process-python
type: flow
title: Python Process Helper
---
`localotelviewer process-python` runs a prepared Python project through OpenTelemetry zero-code instrumentation without manual virtual-environment activation.

```yaml
command:
  shape: localotelviewer process-python [--cwd dir] [--venv dir] [--service-name name] [--instrumentation-cache dir] [--offline] -- command args...
  examples:
    - localotelviewer process-python -- python app.py
    - localotelviewer process-python -- python -m myapp
prerequisites:
  - project application dependencies are already installed
runtime_precedence:
  - explicit --venv directory
  - inherited VIRTUAL_ENV
  - .venv under working directory
  - venv under working directory
  - uv run when working directory contains uv.lock
  - PATH executables
steps:
  - id: select-directory
    action: apply --cwd before project discovery and child launch
  - id: select-runtime
    action: resolve python and opentelemetry-instrument from runtime_precedence
  - id: provision-instrumentation
    action: use installed tools or flow:download-python-instrumentation cache, otherwise download and install missing OpenTelemetry tools into the selected writable environment
  - id: service-name
    action: use --service-name, inherited OTEL_SERVICE_NAME, or project directory basename in that order
  - id: instrument
    action: launch the requested Python command through opentelemetry-instrument using the selected environment
  - id: run
    action: delegate viewer, exporter, child monitoring, signal, and exit behavior to flow:process-wrapper
constraints:
  - never create a project virtual environment or install application dependencies implicitly
  - automatic installation is limited to OpenTelemetry distro, exporter, and instrumentation packages
  - --offline forbids network access and requires installed tools or a complete --instrumentation-cache
  - fail with an actionable manual download command when the selected environment cannot be modified
  - keep uv-managed instrumentation ephemeral and do not rewrite project lock files
  - --venv must override automatic discovery
  - uv.lock selects uv only when no explicit, active, or conventional virtual environment was selected
related:
  - flow:process-wrapper
  - flow:download-python-instrumentation
  - term:auto-instrumentation
```
