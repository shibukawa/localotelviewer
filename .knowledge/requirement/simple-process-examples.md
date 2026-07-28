---
id: requirement:simple-process-examples
type: requirement
title: Simple Process Examples
---
Top-level README process examples should demonstrate direct product commands and leave build or dependency preparation to sample documentation.

```yaml
rules:
  - assume localotelviewer and sample artifacts are built before run examples
  - use flow:process-java for Java zero-code instrumentation
  - use flow:process-dotnet for framework-dependent .NET zero-code instrumentation
  - use flow:process-node for Node.js zero-code instrumentation
  - use flow:process-python for Python zero-code instrumentation
  - use flow:process-wrapper for Go, Micronaut JVM with application instrumentation, and GraalVM native images
  - avoid sh -c and sample run scripts when a direct command expresses the same launch
  - keep build, dependency installation, JFR, and sample-specific details in sample README files
top_level_examples:
  generic: localotelviewer process -- command args...
  java_zero_code: localotelviewer process-java -- java -jar build/app.jar
  dotnet_zero_code: localotelviewer process-dotnet -- dotnet app.dll
  node_zero_code: localotelviewer process-node -- node app.js
  python_zero_code: localotelviewer process-python -- python app.py
```
