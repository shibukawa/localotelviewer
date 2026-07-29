package viewer_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shibukawa/localotelviewer/viewer"
)

func TestPublicHandlerCanMountInExistingServer(t *testing.T) {
	handler := viewer.NewHandler(
		10,
		viewer.WithWebHandler(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			_, _ = response.Write([]byte("custom viewer"))
		})),
	)

	snapshotRequest := httptest.NewRequest(http.MethodGet, "/api/snapshot", nil)
	snapshotResponse := httptest.NewRecorder()
	handler.ServeHTTP(snapshotResponse, snapshotRequest)
	if snapshotResponse.Code != http.StatusOK {
		t.Fatalf("snapshot status = %d, want %d", snapshotResponse.Code, http.StatusOK)
	}

	webRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	webResponse := httptest.NewRecorder()
	handler.ServeHTTP(webResponse, webRequest)
	if webResponse.Code != http.StatusOK || webResponse.Body.String() != "custom viewer" {
		t.Fatalf("unexpected custom viewer response: %d %q", webResponse.Code, webResponse.Body.String())
	}
}

func TestPublicServerLifecycle(t *testing.T) {
	server, err := viewer.New("127.0.0.1:0", 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := server.Shutdown(context.Background()); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	})

	response, err := http.Get(server.URL() + "/api/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}

	rootResponse, err := http.Get(server.URL() + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer rootResponse.Body.Close()
	if rootResponse.StatusCode != http.StatusNotFound {
		t.Fatalf("root status = %d, want %d", rootResponse.StatusCode, http.StatusNotFound)
	}
}

func TestCustomWebHandler(t *testing.T) {
	server, err := viewer.New(
		"127.0.0.1:0",
		10,
		viewer.WithWebHandler(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			_, _ = response.Write([]byte("custom viewer"))
		})),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := server.Shutdown(context.Background()); err != nil {
			t.Errorf("shutdown: %v", err)
		}
	})

	response, err := http.Get(server.URL() + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
}
