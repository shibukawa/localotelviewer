---
id: ui:web-viewer
type: ui
title: Web Viewer
---
Web viewer provides immediate browser inspection for local telemetry and child process health.

```yaml
ui:
  root:
    kind: application
    id: local-otel-viewer
    state:
      theme:
        options: [light, dark]
        persistence: local
      updates: automatic
    children:
      - kind: view
        id: overview
        title: Overview
        children:
          - kind: summary
            id: telemetry-summary
            values: [services, signal_counts, dropped_counts, recent_activity]
          - kind: summary
            id: child-process-health
            values: [cpu_usage, memory_usage]
            source: requirement:child-process-health
      - kind: view
        id: activity
        title: Log / Trace
        children:
          - kind: textbox
            id: activity-filter
            label: Filter
            action: filter_on_type
            match: case-insensitive substring across displayed log and trace fields
          - kind: split_pane
            id: activity-inspector
            state:
              direction: vertical
              list_scroll: independent
              detail_scroll: independent
              simultaneous_visibility: required
              resilience: list remains usable with at least 1000 items
            children:
              - kind: timeline
                id: activity-list
                pane: top
                items: [trace, standalone_log]
                excludes: correlated_log
                order: timestamp descending
                sizing: bounded height with vertical scrolling
              - kind: detail
                id: trace-detail
                pane: bottom
                target: selected trace
                sizing: always visible while activity list grows
                children:
                  - kind: waterfall
                    id: trace-waterfall
                    content: [span_tree, span_timing, log_markers]
                  - kind: list
                    id: correlated-logs
                    source: requirement:trace-log-inspection
                    interaction: selecting log highlights waterfall time and owning span
                  - kind: code
                    id: telemetry-json
                    presentation: pretty printed JSON
            correlation: requirement:trace-log-inspection
      - kind: view
        id: metrics
        title: Metrics
        children:
          - kind: control
            id: metric-presentation
            label: Presentation
            options: [time_series, current_value]
          - kind: dashboard
            id: metric-dashboard
            fields: [name, type, resource, labels, unit]
            presentation:
              time_series: chart datapoints over session time
              current_value: show latest scalar value
      - kind: empty_state
        id: no-telemetry
        content: exact OTLP endpoint and exporter environment variables
interaction:
  refresh_button: absent
  live_updates: stream or automatic polling
  filtering: local in-session
references:
  - requirement:signals-scope
  - requirement:child-process-health
  - requirement:trace-log-inspection
  - data:telemetry-store
  - flow:process-wrapper
  - flow:standalone-collector
```
