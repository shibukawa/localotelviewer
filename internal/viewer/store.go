package viewer

import (
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

type Span struct {
	TraceID, SpanID, ParentSpanID, Name, Service, Kind, Status string
	Start, End                                                 time.Time
	DurationMS                                                 float64
	Attributes                                                 map[string]any
	Events                                                     []string
}
type Trace struct {
	TraceID    string
	Service    string
	Name       string
	Start      time.Time
	DurationMS float64
	Status     string
	Spans      []Span
}
type Log struct {
	Timestamp                                time.Time
	Severity, Body, Service, TraceID, SpanID string
	Attributes                               map[string]any
}
type Metric struct {
	Timestamp                              time.Time
	Name, Description, Unit, Type, Service string
	Temporality                            string
	Monotonic                              bool
	Value                                  any
	Attributes                             map[string]any
}
type ProcessHealth struct {
	PID          int32     `json:"pid"`
	CPUPercent   float64   `json:"cpuPercent"`
	MemoryBytes  uint64    `json:"memoryBytes"`
	Threads      int32     `json:"threads,omitempty"`
	OpenFiles    int       `json:"openFiles,omitempty"`
	ReadBytes    uint64    `json:"readBytes,omitempty"`
	WrittenBytes uint64    `json:"writtenBytes,omitempty"`
	SampledAt    time.Time `json:"sampledAt"`
}
type Snapshot struct {
	GeneratedAt time.Time         `json:"generatedAt"`
	Services    []string          `json:"services"`
	Traces      []Trace           `json:"traces"`
	Logs        []Log             `json:"logs"`
	Metrics     []Metric          `json:"metrics"`
	Dropped     map[string]uint64 `json:"dropped"`
	Process     *ProcessHealth    `json:"process,omitempty"`
}

type Store struct {
	mu      sync.RWMutex
	max     int
	spans   []Span
	logs    []Log
	metrics []Metric
	dropped map[string]uint64
	process *ProcessHealth
}

func (s *Store) SetProcessHealth(health *ProcessHealth) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.process = health
}

func NewStore(max int) *Store {
	if max < 1 {
		max = 10000
	}
	return &Store{max: max, dropped: map[string]uint64{"traces": 0, "logs": 0, "metrics": 0}}
}

func (s *Store) AddTraces(groups []*tracepb.ResourceSpans) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rs := range groups {
		service := serviceName(rs.Resource)
		for _, ss := range rs.ScopeSpans {
			for _, p := range ss.Spans {
				status := "UNSET"
				if p.Status != nil {
					status = p.Status.Code.String()
				}
				events := make([]string, 0, len(p.Events))
				for _, e := range p.Events {
					events = append(events, e.Name)
				}
				sp := Span{TraceID: id(p.TraceId), SpanID: id(p.SpanId), ParentSpanID: id(p.ParentSpanId), Name: p.Name, Service: service, Kind: p.Kind.String(), Status: status, Start: ns(p.StartTimeUnixNano), End: ns(p.EndTimeUnixNano), Attributes: attrs(p.Attributes), Events: events}
				sp.DurationMS = sp.End.Sub(sp.Start).Seconds() * 1000
				s.spans = append(s.spans, sp)
			}
		}
	}
	s.trimSpans()
}
func (s *Store) AddLogs(groups []*logspb.ResourceLogs) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rl := range groups {
		service := serviceName(rl.Resource)
		for _, sl := range rl.ScopeLogs {
			for _, l := range sl.LogRecords {
				t := ns(l.TimeUnixNano)
				if t.IsZero() {
					t = ns(l.ObservedTimeUnixNano)
				}
				s.logs = append(s.logs, Log{Timestamp: t, Severity: l.SeverityText, Body: anyValue(l.Body), Service: service, TraceID: id(l.TraceId), SpanID: id(l.SpanId), Attributes: attrs(l.Attributes)})
			}
		}
	}
	s.trimLogs()
}
func (s *Store) AddMetrics(groups []*metricspb.ResourceMetrics) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rm := range groups {
		service := serviceName(rm.Resource)
		for _, sm := range rm.ScopeMetrics {
			for _, m := range sm.Metrics {
				s.addMetric(service, m)
			}
		}
	}
	s.trimMetrics()
}

func (s *Store) addMetric(service string, m *metricspb.Metric) {
	base := Metric{Name: m.Name, Description: m.Description, Unit: m.Unit, Service: service}
	switch d := m.Data.(type) {
	case *metricspb.Metric_Gauge:
		for _, p := range d.Gauge.DataPoints {
			s.number(base, "gauge", p)
		}
	case *metricspb.Metric_Sum:
		base.Temporality = d.Sum.AggregationTemporality.String()
		base.Monotonic = d.Sum.IsMonotonic
		for _, p := range d.Sum.DataPoints {
			s.number(base, "sum", p)
		}
	case *metricspb.Metric_Histogram:
		base.Temporality = d.Histogram.AggregationTemporality.String()
		for _, p := range d.Histogram.DataPoints {
			x := base
			x.Type = "histogram"
			x.Timestamp = ns(p.TimeUnixNano)
			value := map[string]any{"count": p.Count, "sum": p.GetSum(), "explicitBounds": append([]float64(nil), p.ExplicitBounds...), "bucketCounts": append([]uint64(nil), p.BucketCounts...)}
			if p.Min != nil {
				value["min"] = p.GetMin()
			}
			if p.Max != nil {
				value["max"] = p.GetMax()
			}
			x.Value = value
			x.Attributes = attrs(p.Attributes)
			s.metrics = append(s.metrics, x)
		}
	case *metricspb.Metric_ExponentialHistogram:
		base.Temporality = d.ExponentialHistogram.AggregationTemporality.String()
		for _, p := range d.ExponentialHistogram.DataPoints {
			x := base
			x.Type = "exponential_histogram"
			x.Timestamp = ns(p.TimeUnixNano)
			value := map[string]any{"count": p.Count, "sum": p.GetSum(), "scale": p.Scale, "zeroCount": p.ZeroCount}
			if p.Min != nil {
				value["min"] = p.GetMin()
			}
			if p.Max != nil {
				value["max"] = p.GetMax()
			}
			if p.Positive != nil {
				value["positive"] = map[string]any{"offset": p.Positive.Offset, "bucketCounts": append([]uint64(nil), p.Positive.BucketCounts...)}
			}
			if p.Negative != nil {
				value["negative"] = map[string]any{"offset": p.Negative.Offset, "bucketCounts": append([]uint64(nil), p.Negative.BucketCounts...)}
			}
			x.Value = value
			x.Attributes = attrs(p.Attributes)
			s.metrics = append(s.metrics, x)
		}
	case *metricspb.Metric_Summary:
		for _, p := range d.Summary.DataPoints {
			x := base
			x.Type = "summary"
			x.Timestamp = ns(p.TimeUnixNano)
			quantiles := make([]map[string]float64, 0, len(p.QuantileValues))
			for _, q := range p.QuantileValues {
				quantiles = append(quantiles, map[string]float64{"quantile": q.Quantile, "value": q.Value})
			}
			x.Value = map[string]any{"count": p.Count, "sum": p.Sum, "quantiles": quantiles}
			x.Attributes = attrs(p.Attributes)
			s.metrics = append(s.metrics, x)
		}
	}
}
func (s *Store) number(base Metric, typ string, p *metricspb.NumberDataPoint) {
	base.Type = typ
	base.Timestamp = ns(p.TimeUnixNano)
	base.Attributes = attrs(p.Attributes)
	switch v := p.Value.(type) {
	case *metricspb.NumberDataPoint_AsDouble:
		base.Value = v.AsDouble
	case *metricspb.NumberDataPoint_AsInt:
		base.Value = v.AsInt
	}
	s.metrics = append(s.metrics, base)
}

func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	services := map[string]bool{}
	grouped := map[string][]Span{}
	for _, sp := range s.spans {
		services[sp.Service] = true
		grouped[sp.TraceID] = append(grouped[sp.TraceID], sp)
	}
	for _, l := range s.logs {
		services[l.Service] = true
	}
	for _, m := range s.metrics {
		services[m.Service] = true
	}
	traces := make([]Trace, 0, len(grouped))
	for tid, spans := range grouped {
		sort.Slice(spans, func(i, j int) bool { return spans[i].Start.Before(spans[j].Start) })
		root := spans[0]
		for _, sp := range spans {
			if sp.ParentSpanID == "" {
				root = sp
				break
			}
		}
		end := root.End
		status := root.Status
		for _, sp := range spans {
			if sp.End.After(end) {
				end = sp.End
			}
			if sp.Status == "STATUS_CODE_ERROR" {
				status = sp.Status
			}
		}
		traces = append(traces, Trace{TraceID: tid, Service: root.Service, Name: root.Name, Start: root.Start, DurationMS: end.Sub(root.Start).Seconds() * 1000, Status: status, Spans: spans})
	}
	sort.Slice(traces, func(i, j int) bool { return traces[i].Start.After(traces[j].Start) })
	names := make([]string, 0, len(services))
	for n := range services {
		if n != "" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	logs := make([]Log, len(s.logs))
	copy(logs, s.logs)
	sort.Slice(logs, func(i, j int) bool { return logs[i].Timestamp.After(logs[j].Timestamp) })
	metrics := make([]Metric, len(s.metrics))
	copy(metrics, s.metrics)
	sort.Slice(metrics, func(i, j int) bool { return metrics[i].Timestamp.After(metrics[j].Timestamp) })
	dropped := map[string]uint64{}
	for k, v := range s.dropped {
		dropped[k] = v
	}
	var process *ProcessHealth
	if s.process != nil {
		copy := *s.process
		process = &copy
	}
	return Snapshot{GeneratedAt: time.Now(), Services: names, Traces: traces, Logs: logs, Metrics: metrics, Dropped: dropped, Process: process}
}
func (s *Store) trimSpans() {
	if n := len(s.spans) - s.max; n > 0 {
		s.spans = s.spans[n:]
		s.dropped["traces"] += uint64(n)
	}
}
func (s *Store) trimLogs() {
	if n := len(s.logs) - s.max; n > 0 {
		s.logs = s.logs[n:]
		s.dropped["logs"] += uint64(n)
	}
}
func (s *Store) trimMetrics() {
	if n := len(s.metrics) - s.max; n > 0 {
		s.metrics = s.metrics[n:]
		s.dropped["metrics"] += uint64(n)
	}
}
func serviceName(r *resourcepb.Resource) string {
	if r == nil {
		return "unknown"
	}
	for _, a := range r.Attributes {
		if a.Key == "service.name" {
			return anyValue(a.Value)
		}
	}
	return "unknown"
}
func attrs(in []*commonpb.KeyValue) map[string]any {
	out := map[string]any{}
	for _, a := range in {
		out[a.Key] = value(a.Value)
	}
	return out
}
func anyValue(v *commonpb.AnyValue) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(value(v))
}
func value(v *commonpb.AnyValue) any {
	if v == nil {
		return nil
	}
	switch x := v.Value.(type) {
	case *commonpb.AnyValue_StringValue:
		return x.StringValue
	case *commonpb.AnyValue_BoolValue:
		return x.BoolValue
	case *commonpb.AnyValue_IntValue:
		return x.IntValue
	case *commonpb.AnyValue_DoubleValue:
		return x.DoubleValue
	case *commonpb.AnyValue_BytesValue:
		return hex.EncodeToString(x.BytesValue)
	case *commonpb.AnyValue_ArrayValue:
		r := make([]any, 0, len(x.ArrayValue.Values))
		for _, v := range x.ArrayValue.Values {
			r = append(r, value(v))
		}
		return r
	case *commonpb.AnyValue_KvlistValue:
		return attrs(x.KvlistValue.Values)
	}
	return nil
}
func id(b []byte) string { return hex.EncodeToString(b) }
func ns(n uint64) time.Time {
	if n == 0 {
		return time.Time{}
	}
	return time.Unix(0, int64(n))
}
