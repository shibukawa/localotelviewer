---
id: decision:embedded-viewer-mounting
type: decision
title: Embedded Viewer Mounting
---
An embedding host mounts the viewer handler whole under any path prefix, and the UI addresses its API and its OTLP endpoint as two separate things.

```yaml
decision:
  handler_mounting:
    unit: the http.Handler, mounted with http.StripPrefix
    path_list: never exported; hosts do not enumerate receiver paths
    multi_mount: one handler may serve several addresses and shares one store
  asset_package:
    location: viewer/webui, holding the committed build output
    linkage: importing viewer alone links no assets; importing viewer/webui is the explicit opt-in
    api: Handler for viewer.WithWebHandler, FS for hosts that wrap the tree
  asset_references:
    form: relative, from vite base "./"
    reason: an absolute /assets/ reference 404s under any prefix but the root
  api_base:
    default: directory of the served document, via new URL(".", document.baseURI)
    override: apiBase prop, for an API on another host
    deprecated_alias: apiEndpoint
  otlp_endpoint:
    prop: otlpEndpoint, displayed and copied for exporter configuration
    default: apiBase, which is correct while receiver and UI share one listener
reasoning:
  document_relative_api:
    benefit: a prefixed mount needs no configuration and no host cooperation
    benefit_2: a page at the root behaves exactly as before
  separate_props:
    reason: the OTLP endpoint is an address a process is handed, the UI is one a person bookmarks
    consequence: a host that gives the receiver its own port can still display a true endpoint
  separate_asset_package:
    benefit: hosts stop committing a duplicate bundle to change two lines of HTML
    preserves: an application that only receives telemetry links no static files
rejected:
  receiver_path_accessor:
    reason: the /v1/... paths are OTLP specification defaults, not this project's to publish
  downstream_bundle_rewriting:
    reason: silent breakage when the path stops surviving minification as a literal, and it cannot separate two addresses
  configurable_page_title:
    reason: the upstream title is enough; configurability is not what hosts were missing
references:
  - system:go-implementation
  - ui:web-viewer
  - api:otlp-ingest
  - policy:release-artifact-policy
```
