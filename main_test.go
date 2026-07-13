package main

import (
	"strings"
	"testing"
)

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

func TestMergeEnv(t *testing.T) {
	got := strings.Join(mergeEnv([]string{"A=old", "B=keep"}, "A=new", "C=added"), "\n")
	if strings.Contains(got, "A=old") || !strings.Contains(got, "A=new") || !strings.Contains(got, "B=keep") || !strings.Contains(got, "C=added") {
		t.Fatalf("unexpected merged environment: %s", got)
	}
}
