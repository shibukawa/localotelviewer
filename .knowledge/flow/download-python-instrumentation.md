---
id: flow:download-python-instrumentation
type: flow
title: Python Instrumentation Download
---
`localotelviewer download python-instrumentation` prepares a wheel cache that can provision zero-code tooling without external network access.

```yaml
command:
  shape: localotelviewer download python-instrumentation [--venv dir] [--python executable] --output dir
steps:
  - id: inspect
    action: inspect the selected Python environment and installed application packages
  - id: resolve
    action: resolve compatible OpenTelemetry distro, OTLP exporter, bootstrap, and detected instrumentation packages
  - id: download
    action: download packages and transitive dependencies as wheels into --output without installing them
  - id: manifest
    action: record package versions and target Python/platform compatibility in the output directory
offline_use: localotelviewer process-python --instrumentation-cache <dir> --offline -- python app.py
constraints:
  - do not download application dependencies
  - run with a Python version and platform compatible with the offline target
  - fail before launch when the cache cannot satisfy required instrumentation packages
  - manual download never mutates the selected virtual environment
related:
  - flow:process-python
  - term:auto-instrumentation
```
