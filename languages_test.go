package main

import (
	"archive/zip"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLanguageFlagAliases(t *testing.T) {
	fs, java, err := languageFlags("process-java", []string{"--agent", "/tmp/agent.jar", "--agent-version", "1.2.3", "--", "java", "-jar", "app.jar"})
	if err != nil {
		t.Fatal(err)
	}
	if java.instrumentation != "/tmp/agent.jar" || java.version != "1.2.3" {
		t.Fatalf("unexpected Java flags: %+v", java)
	}
	if got := strings.Join(fs.Args(), " "); got != "java -jar app.jar" {
		t.Fatalf("unexpected command: %s", got)
	}

	_, python, err := languageFlags("process-python", []string{"--venv", ".venv", "--instrumentation-cache", "wheels", "--", "python", "app.py"})
	if err != nil {
		t.Fatal(err)
	}
	if python.venv != ".venv" || python.instrumentation != "wheels" {
		t.Fatalf("unexpected Python flags: %+v", python)
	}
}

func TestReleaseTag(t *testing.T) {
	if releaseTag("1.16.0") != "v1.16.0" || releaseTag("v1.16.0") != "v1.16.0" {
		t.Fatal("release tag normalization failed")
	}
}

func TestDotnetAssetNameForTarget(t *testing.T) {
	tests := map[string]struct {
		goos, arch, libc, want string
	}{
		"linux glibc": {"linux", "amd64", "glibc", "opentelemetry-dotnet-instrumentation-linux-glibc-x64.zip"},
		"linux musl":  {"linux", "arm64", "musl", "opentelemetry-dotnet-instrumentation-linux-musl-arm64.zip"},
		"macOS":       {"darwin", "arm64", "", "opentelemetry-dotnet-instrumentation-macos.zip"},
		"Windows":     {"windows", "x64", "", "opentelemetry-dotnet-instrumentation-windows.zip"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := dotnetAssetNameFor(test.goos, test.arch, test.libc)
			if err != nil || got != test.want {
				t.Fatalf("got %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestNodeMajor(t *testing.T) {
	if nodeMajor("v22.14.0") != "22" || nodeMajor("unknown") != "unknown" {
		t.Fatal("Node.js major version parsing failed")
	}
}

func TestAppendPathList(t *testing.T) {
	want := "first" + string(os.PathListSeparator) + "existing"
	if got := appendPathList("first", "existing"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDiscoverVenvPrecedence(t *testing.T) {
	root := t.TempDir()
	active := filepath.Join(root, "active")
	local := filepath.Join(root, ".venv")
	for _, dir := range []string{active, local} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, pythonBin("python"))), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, pythonBin("python")), []byte("python"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got := discoverVenv(root, active); got != active {
		t.Fatalf("active environment did not win: %s", got)
	}
	if got := discoverVenv(root, ""); got != local {
		t.Fatalf(".venv was not discovered: %s", got)
	}
}

func TestServiceNameInference(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "settings.gradle"), []byte("rootProject.name = 'orders'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := inferJavaServiceName(root, []string{"java", "-jar", "fallback.jar"}); got != "orders" {
		t.Fatalf("unexpected Java service name: %s", got)
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"name":"node-orders"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := inferNodeServiceName(root); got != "node-orders" {
		t.Fatalf("unexpected Node service name: %s", got)
	}
	if err := os.WriteFile(filepath.Join(root, "orders.csproj"), []byte(`<Project><PropertyGroup><AssemblyName>dotnet-orders</AssemblyName></PropertyGroup></Project>`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := inferDotnetServiceName(root, nil); got != "dotnet-orders" {
		t.Fatalf("unexpected .NET service name: %s", got)
	}
}

func TestNodeRegisterPath(t *testing.T) {
	modules := filepath.Join(t.TempDir(), "node_modules")
	register := filepath.Join(modules, "@opentelemetry", "auto-instrumentations-node", "build", "src", "register.js")
	if err := os.MkdirAll(filepath.Dir(register), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(register, []byte("module.exports = {}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := nodeRegisterPath(modules); got != register {
		t.Fatalf("unexpected register path: %s", got)
	}
}

func TestDownloadFileCachesSuccessfulResponse(t *testing.T) {
	requests := 0
	oldClient := downloadClient
	downloadClient = &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		requests++
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: io.NopCloser(strings.NewReader("agent"))}, nil
	})}
	t.Cleanup(func() { downloadClient = oldClient })
	output := filepath.Join(t.TempDir(), "cache", "agent.jar")
	if err := downloadFile(context.Background(), "https://example.invalid/agent", output); err != nil {
		t.Fatal(err)
	}
	if err := downloadFile(context.Background(), "https://example.invalid/agent", output); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("cache was not reused; requests=%d", requests)
	}
	if content, _ := os.ReadFile(output); string(content) != "agent" {
		t.Fatalf("unexpected content: %q", content)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestDotnetEnvironment(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		t.Skip("unsupported test platform")
	}
	home := t.TempDir()
	hook := filepath.Join(home, "net", "OpenTelemetry.AutoInstrumentation.StartupHook.dll")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	platform, library := "", "OpenTelemetry.AutoInstrumentation.Native.so"
	switch runtime.GOOS {
	case "linux":
		platform = "linux-" + goArch()
		if fileExists("/etc/alpine-release") {
			platform = "linux-musl-" + goArch()
		}
	case "darwin":
		platform, library = "osx-"+goArch(), "OpenTelemetry.AutoInstrumentation.Native.dylib"
	case "windows":
		platform, library = "win-"+goArch(), "OpenTelemetry.AutoInstrumentation.Native.dll"
	}
	native := filepath.Join(home, platform, library)
	if err := os.MkdirAll(filepath.Dir(native), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(native, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	env, err := dotnetEnvironment(home)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(env, "\n")
	for _, expected := range []string{"CORECLR_ENABLE_PROFILING=1", "DOTNET_STARTUP_HOOKS=" + hook, "OTEL_DOTNET_AUTO_HOME=" + home} {
		if !strings.Contains(joined, expected) {
			t.Fatalf("missing %q in %s", expected, joined)
		}
	}
}

func TestUnzipArchive(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "bundle.zip")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	entry, err := w.Create("net/hook.dll")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("hook")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "bundle")
	if err := unzipArchive(archive, destination); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(filepath.Join(destination, "net", "hook.dll")); err != nil || string(content) != "hook" {
		t.Fatalf("unexpected extracted file: %q, %v", content, err)
	}
}
