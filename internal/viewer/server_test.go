package viewer

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	collectortrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

func TestTraceIngest(t *testing.T) {
	handler := NewHandler(10, nil)
	server := httptest.NewServer(handler)
	defer server.Close()
	req := &collectortrace.ExportTraceServiceRequest{
		ResourceSpans: []*tracepb.ResourceSpans{{
			Resource: &resourcepb.Resource{},
			ScopeSpans: []*tracepb.ScopeSpans{{
				Spans: []*tracepb.Span{{
					TraceId: make([]byte, 16), SpanId: []byte{1, 2, 3, 4, 5, 6, 7, 8},
					Name: "hello", StartTimeUnixNano: 1, EndTimeUnixNano: 1001,
				}},
			}},
		}},
	}
	body, _ := proto.Marshal(req)
	res, err := http.Post(server.URL+"/v1/traces", "application/x-protobuf", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	if got := handler.store.Snapshot(); len(got.Traces) != 1 || got.Traces[0].Name != "hello" {
		t.Fatalf("unexpected snapshot: %#v", got)
	}
}

func TestHistogramKeepsDistribution(t *testing.T) {
	store := NewStore(10)
	store.addMetric("service", &metricspb.Metric{Name: "duration", Data: &metricspb.Metric_Histogram{Histogram: &metricspb.Histogram{
		AggregationTemporality: metricspb.AggregationTemporality_AGGREGATION_TEMPORALITY_DELTA,
		DataPoints:             []*metricspb.HistogramDataPoint{{Count: 4, Sum: float64Ptr(9), ExplicitBounds: []float64{1, 5}, BucketCounts: []uint64{1, 2, 1}}},
	}}})
	got := store.Snapshot().Metrics
	if len(got) != 1 || got[0].Temporality != "AGGREGATION_TEMPORALITY_DELTA" {
		t.Fatalf("unexpected histogram: %#v", got)
	}
	value, ok := got[0].Value.(map[string]any)
	if !ok || len(value["bucketCounts"].([]uint64)) != 3 || len(value["explicitBounds"].([]float64)) != 2 {
		t.Fatalf("histogram distribution was not retained: %#v", got[0].Value)
	}
}

func float64Ptr(value float64) *float64 { return &value }
