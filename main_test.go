package main

import (
	"strings"
	"testing"
)

func TestLocalOTLPEnv(t *testing.T) {
	got := localOTLPEnv([]string{"PATH=/bin", "OTEL_EXPORTER_OTLP_ENDPOINT=https://upstream", "KEEP=yes"}, "http://127.0.0.1:1234")
	joined := strings.Join(got, "\n")
	if strings.Contains(joined, "upstream") {
		t.Fatal("upstream endpoint was not replaced")
	}
	if !strings.Contains(joined, "OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:1234") || !strings.Contains(joined, "KEEP=yes") {
		t.Fatalf("unexpected env: %s", joined)
	}
}
