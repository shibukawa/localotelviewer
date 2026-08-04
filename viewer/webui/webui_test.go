package webui_test

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shibukawa/localotelviewer/viewer"
	"github.com/shibukawa/localotelviewer/viewer/webui"
)

// A host mounts the handler whole, without naming any of its paths.
func TestStandardUIMountsUnderPrefix(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/telemetry/", http.StripPrefix("/telemetry", viewer.NewHandler(10, viewer.WithWebHandler(webui.Handler()))))

	for _, path := range []string{"/telemetry/", "/telemetry/api/snapshot"} {
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, want %d", path, response.Code, http.StatusOK)
		}
	}
}

func TestHandlerServesIndex(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	webui.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "<title>Local OTel Viewer</title>") {
		t.Fatal("standard viewer index was not served")
	}
}

// The UI must be mountable under a path prefix, which absolute asset
// references would break.
func TestIndexReferencesAssetsRelatively(t *testing.T) {
	index, err := fs.ReadFile(webui.FS(), "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(index), `"/assets/`) {
		t.Fatalf("index.html references assets absolutely:\n%s", index)
	}
	if !strings.Contains(string(index), `"./assets/`) {
		t.Fatalf("index.html has no relative asset reference:\n%s", index)
	}
}

func TestHandlerServesAssetsUnderPrefix(t *testing.T) {
	entries, err := fs.ReadDir(webui.FS(), "assets")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no built assets are embedded")
	}
	handler := http.StripPrefix("/telemetry", webui.Handler())
	for _, entry := range entries {
		request := httptest.NewRequest(http.MethodGet, "/telemetry/assets/"+entry.Name(), nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, want %d", entry.Name(), response.Code, http.StatusOK)
		}
	}
}
