package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestStandardViewerHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	standardViewerHandler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "<title>Local OTel Viewer</title>") {
		t.Fatal("standard viewer index was not served")
	}
}

func TestDefaultListenAddresses(t *testing.T) {
	_, serveOptions, err := flags("serve", defaultServeListen, nil)
	if err != nil {
		t.Fatal(err)
	}
	if serveOptions.listen != "127.0.0.1:4318" {
		t.Fatalf("unexpected serve address: %s", serveOptions.listen)
	}

	_, processOptions, err := flags("process", defaultProcessListen, []string{"--", "true"})
	if err != nil {
		t.Fatal(err)
	}
	if processOptions.listen != "127.0.0.1:19999" {
		t.Fatalf("unexpected process address: %s", processOptions.listen)
	}
}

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

func TestHasExplicitOTLPConfig(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want bool
	}{
		{name: "both", env: []string{"OTEL_EXPORTER_OTLP_ENDPOINT=https://collector", "OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf"}, want: true},
		{name: "both empty", env: []string{"OTEL_EXPORTER_OTLP_ENDPOINT=", "OTEL_EXPORTER_OTLP_PROTOCOL="}, want: true},
		{name: "endpoint only", env: []string{"OTEL_EXPORTER_OTLP_ENDPOINT=https://collector"}},
		{name: "protocol only", env: []string{"OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf"}},
		{name: "per-signal endpoint", env: []string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=https://collector/v1/traces", "OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasExplicitOTLPConfig(test.env); got != test.want {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestExplicitOTLPConfigSkipsLocalViewer(t *testing.T) {
	if os.Getenv("OTELVIEWER_TEST_CHILD") == "1" {
		return
	}
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "https://collector.example")
	t.Setenv("OTEL_EXPORTER_OTLP_PROTOCOL", "http/protobuf")
	t.Setenv("OTELVIEWER_TEST_CHILD", "1")
	err := executeProcess(
		options{listen: "not-a-listen-address"},
		"",
		[]string{os.Args[0], "-test.run=^TestExplicitOTLPConfigSkipsLocalViewer$"},
		nil,
	)
	if err != nil {
		t.Fatalf("explicit exporter config should bypass the local listener: %v", err)
	}
}

func TestMergeEnv(t *testing.T) {
	got := strings.Join(mergeEnv([]string{"A=old", "B=keep"}, "A=new", "C=added"), "\n")
	if strings.Contains(got, "A=old") || !strings.Contains(got, "A=new") || !strings.Contains(got, "B=keep") || !strings.Contains(got, "C=added") {
		t.Fatalf("unexpected merged environment: %s", got)
	}
}
