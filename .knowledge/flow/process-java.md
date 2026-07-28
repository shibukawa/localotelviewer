---
id: flow:process-java
type: flow
title: Java Process Helper
---
`localotelviewer process-java` runs a previously built JVM application with local OTLP export and zero-code Java agent activation.

```yaml
command:
  shape: localotelviewer process-java [--cwd dir] [--service-name name] [--agent path] [--agent-version version] -- command args...
  accepted_launchers:
    - java
    - gradle or ./gradlew
    - mvn or ./mvnw
prerequisites:
  - application build is already complete when the selected command requires an artifact
  - Java is installed
steps:
  - id: select-agent
    action: use --agent, a cached version, or flow:download-java-agent in that order
  - id: cache-agent
    action: download missing opentelemetry-javaagent.jar once into an OS temporary cache keyed by version
  - id: service-name
    action: resolve service name from explicit input, inherited configuration, or project metadata
  - id: configure-java
    action: append -javaagent:<cached-path> to inherited JAVA_TOOL_OPTIONS
  - id: run
    action: delegate viewer, exporter, child monitoring, signal, and exit behavior to flow:process-wrapper
service_name_precedence:
  - --service-name
  - inherited OTEL_SERVICE_NAME
  - Gradle rootProject.name from settings.gradle or settings.gradle.kts
  - Maven artifactId from pom.xml
  - jar basename or project directory basename
constraints:
  - never run build tasks implicitly
  - preserve existing JAVA_TOOL_OPTIONS entries
  - a cache miss may require network access; a cache hit must run offline
  - do not use this helper for native images because a Java agent requires a JVM
examples:
  - localotelviewer process-java -- java -jar build/app.jar
  - localotelviewer process-java -- ./gradlew run
  - localotelviewer process-java -- ./mvnw exec:java
related:
  - flow:process-wrapper
  - flow:download-java-agent
  - term:auto-instrumentation
  - policy:network-policy
```
