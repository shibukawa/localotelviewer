package main

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	defaultJavaAgentVersion = "2.29.0"
	defaultDotnetVersion    = "1.16.0"
	defaultNodeVersion      = "0.70.0"
)

var downloadClient = http.DefaultClient

type languageOptions struct {
	viewer          options
	cwd             string
	venv            string
	serviceName     string
	instrumentation string
	version         string
	offline         bool
}

func languageFlags(name string, args []string) (*flag.FlagSet, languageOptions, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var o languageOptions
	fs.StringVar(&o.viewer.listen, "listen", defaultProcessListen, "OTLP/HTTP and viewer listen address")
	fs.BoolVar(&o.viewer.open, "open", false, "open the viewer in the default browser")
	fs.IntVar(&o.viewer.max, "max-items", 10000, "maximum retained items per signal")
	fs.StringVar(&o.cwd, "cwd", "", "working directory used for discovery and launch")
	fs.StringVar(&o.serviceName, "service-name", "", "OpenTelemetry service name")
	fs.BoolVar(&o.offline, "offline", false, "forbid instrumentation downloads")
	switch name {
	case "process-java":
		fs.StringVar(&o.instrumentation, "agent", "", "pre-downloaded Java agent jar")
		fs.StringVar(&o.version, "agent-version", "", "Java agent version")
	case "process-python":
		fs.StringVar(&o.venv, "venv", "", "Python virtual environment directory")
		fs.StringVar(&o.instrumentation, "instrumentation-cache", "", "offline Python wheel cache")
	case "process-node", "process-dotnet":
		fs.StringVar(&o.instrumentation, "instrumentation", "", "pre-downloaded instrumentation directory")
		fs.StringVar(&o.version, "instrumentation-version", "", "instrumentation version")
	}
	err := fs.Parse(args)
	return fs, o, err
}

func commandArgs(fs *flag.FlagSet, usage string) ([]string, error) {
	args := fs.Args()
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		return nil, errors.New(usage)
	}
	return args, nil
}

func workingDir(dir string) (string, error) {
	if dir == "" {
		return os.Getwd()
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("working directory: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("working directory is not a directory: %s", abs)
	}
	return abs, nil
}

func processJava(args []string) error {
	fs, o, err := languageFlags("process-java", args)
	if err != nil {
		return err
	}
	cmdArgs, err := commandArgs(fs, "usage: localotelviewer process-java [flags] -- command [args...]")
	if err != nil {
		return err
	}
	cwd, err := workingDir(o.cwd)
	if err != nil {
		return err
	}
	version := o.version
	if version == "" {
		version = defaultJavaAgentVersion
	}
	agent := o.instrumentation
	if agent == "" {
		agent = javaAgentCachePath(version)
		if _, err := os.Stat(agent); err != nil {
			if o.offline {
				return fmt.Errorf("Java agent %s is not cached; run localotelviewer download java-agent --version %s", version, version)
			}
			if err := downloadJavaAgent(context.Background(), version, agent); err != nil {
				return err
			}
		}
	}
	agent, err = filepath.Abs(agent)
	if err != nil {
		return err
	}
	if _, err := os.Stat(agent); err != nil {
		return fmt.Errorf("Java agent: %w", err)
	}
	extra := []string{"JAVA_TOOL_OPTIONS=" + appendOption(os.Getenv("JAVA_TOOL_OPTIONS"), "-javaagent:"+agent)}
	if name := chooseServiceName(o.serviceName, os.Getenv("OTEL_SERVICE_NAME"), inferJavaServiceName(cwd, cmdArgs)); name != "" {
		extra = append(extra, "OTEL_SERVICE_NAME="+name)
	}
	return executeProcess(o.viewer, cwd, cmdArgs, extra)
}

func processPython(args []string) error {
	fs, o, err := languageFlags("process-python", args)
	if err != nil {
		return err
	}
	cmdArgs, err := commandArgs(fs, "usage: localotelviewer process-python [flags] -- command [args...]")
	if err != nil {
		return err
	}
	cwd, err := workingDir(o.cwd)
	if err != nil {
		return err
	}
	if o.venv != "" && !filepath.IsAbs(o.venv) {
		o.venv = filepath.Join(cwd, o.venv)
	}
	if o.venv != "" && !fileExists(filepath.Join(o.venv, pythonBin("python"))) {
		return fmt.Errorf("invalid Python virtual environment: %s", o.venv)
	}
	venv := discoverVenv(cwd, chooseServiceName(o.venv, os.Getenv("VIRTUAL_ENV")))
	if venv == "" && fileExists(filepath.Join(cwd, "uv.lock")) {
		uv, err := exec.LookPath("uv")
		if err != nil {
			return errors.New("uv.lock found but uv is not installed")
		}
		required, err := uvInstrumentationRequirements(uv, cwd, o.offline)
		if err != nil {
			return err
		}
		uvArgs := []string{"run", "--with", "opentelemetry-distro", "--with", "opentelemetry-exporter-otlp-proto-http"}
		for _, requirement := range required {
			uvArgs = append(uvArgs, "--with", requirement)
		}
		uvArgs = append(uvArgs, "opentelemetry-instrument")
		if o.offline {
			uvArgs = append([]string{"run", "--offline"}, uvArgs[1:]...)
		}
		cmdArgs = append([]string{uv}, append(uvArgs, cmdArgs...)...)
	} else {
		if venv == "" {
			return errors.New("no Python environment found; create .venv/venv, activate VIRTUAL_ENV, or use a uv.lock project")
		}
		python := filepath.Join(venv, pythonBin("python"))
		instrument := filepath.Join(venv, pythonBin("opentelemetry-instrument"))
		if !fileExists(instrument) {
			if err := installPythonInstrumentation(python, o.instrumentation, o.offline); err != nil {
				return err
			}
		}
		if len(cmdArgs) > 0 && (cmdArgs[0] == "python" || cmdArgs[0] == "python3") {
			cmdArgs[0] = python
		}
		cmdArgs = append([]string{instrument}, cmdArgs...)
	}
	extra := []string{}
	if venv != "" {
		binDir := filepath.Dir(filepath.Join(venv, pythonBin("python")))
		extra = append(extra, "VIRTUAL_ENV="+venv, "PATH="+appendPathList(binDir, os.Getenv("PATH")))
	}
	if name := chooseServiceName(o.serviceName, os.Getenv("OTEL_SERVICE_NAME"), filepath.Base(cwd)); name != "" {
		extra = append(extra, "OTEL_SERVICE_NAME="+name)
	}
	return executeProcess(o.viewer, cwd, cmdArgs, extra)
}

func uvInstrumentationRequirements(uv, cwd string, offline bool) ([]string, error) {
	code := "from opentelemetry.instrumentation.bootstrap import run; run()"
	args := []string{"run", "--with", "opentelemetry-distro", "python", "-c", code, "-a", "requirements"}
	if offline {
		args = append([]string{"run", "--offline"}, args[1:]...)
	}
	cmd := exec.Command(uv, args...)
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("resolve Python instrumentation with uv: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("resolve Python instrumentation with uv: %w", err)
	}
	var result []string
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			result = append(result, line)
		}
	}
	return result, scanner.Err()
}

func processNode(args []string) error {
	fs, o, err := languageFlags("process-node", args)
	if err != nil {
		return err
	}
	cmdArgs, err := commandArgs(fs, "usage: localotelviewer process-node [flags] -- command [args...]")
	if err != nil {
		return err
	}
	cwd, err := workingDir(o.cwd)
	if err != nil {
		return err
	}
	root := o.instrumentation
	if root == "" {
		projectRoot := filepath.Join(cwd, "node_modules")
		if nodeRegisterPath(projectRoot) != "" {
			root = projectRoot
		} else {
			version := o.version
			if version == "" {
				version = defaultNodeVersion
			}
			root = nodeCacheDir(version)
			if nodeRegisterPath(filepath.Join(root, "node_modules")) == "" {
				if o.offline {
					return fmt.Errorf("Node.js instrumentation is not cached; run localotelviewer download node-instrumentation --version %s", version)
				}
				if err := installNodeInstrumentation(root, version); err != nil {
					return err
				}
			}
			root = filepath.Join(root, "node_modules")
		}
	}
	register := nodeRegisterPath(root)
	if register == "" {
		register = nodeRegisterPath(filepath.Join(root, "node_modules"))
	}
	if register == "" {
		return fmt.Errorf("invalid Node.js instrumentation directory: %s", root)
	}
	extra := []string{"NODE_OPTIONS=" + appendOption(os.Getenv("NODE_OPTIONS"), "--require="+register)}
	if os.Getenv("OTEL_NODE_RESOURCE_DETECTORS") == "" {
		extra = append(extra, "OTEL_NODE_RESOURCE_DETECTORS=env,host,os")
	}
	if name := chooseServiceName(o.serviceName, os.Getenv("OTEL_SERVICE_NAME"), inferNodeServiceName(cwd)); name != "" {
		extra = append(extra, "OTEL_SERVICE_NAME="+name)
	}
	return executeProcess(o.viewer, cwd, cmdArgs, extra)
}

func processDotnet(args []string) error {
	fs, o, err := languageFlags("process-dotnet", args)
	if err != nil {
		return err
	}
	cmdArgs, err := commandArgs(fs, "usage: localotelviewer process-dotnet [flags] -- command [args...]")
	if err != nil {
		return err
	}
	cwd, err := workingDir(o.cwd)
	if err != nil {
		return err
	}
	home := o.instrumentation
	version := o.version
	if version == "" {
		version = defaultDotnetVersion
	}
	if home == "" {
		home = dotnetCacheDir(version)
		if !fileExists(filepath.Join(home, "net", "OpenTelemetry.AutoInstrumentation.StartupHook.dll")) {
			if o.offline {
				return fmt.Errorf(".NET instrumentation is not cached; run localotelviewer download dotnet-instrumentation --version %s", version)
			}
			if err := installDotnetInstrumentation(context.Background(), version, home); err != nil {
				return err
			}
		}
	}
	env, err := dotnetEnvironment(home)
	if err != nil {
		return err
	}
	if os.Getenv("DOTNET_EnableDiagnostics") == "0" || os.Getenv("DOTNET_EnableDiagnostics_Profiler") == "0" {
		return errors.New(".NET diagnostics/profiling is disabled; enable DOTNET_EnableDiagnostics and DOTNET_EnableDiagnostics_Profiler")
	}
	if name := chooseServiceName(o.serviceName, os.Getenv("OTEL_SERVICE_NAME"), inferDotnetServiceName(cwd, cmdArgs)); name != "" {
		env = append(env, "OTEL_SERVICE_NAME="+name)
	}
	return executeProcess(o.viewer, cwd, cmdArgs, env)
}

func downloadInstrumentation(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: localotelviewer download <java-agent|python-instrumentation|node-instrumentation|dotnet-instrumentation> [flags]")
	}
	switch args[0] {
	case "java-agent":
		return downloadJavaCommand(args[1:])
	case "python-instrumentation":
		return downloadPythonCommand(args[1:])
	case "node-instrumentation":
		return downloadNodeCommand(args[1:])
	case "dotnet-instrumentation":
		return downloadDotnetCommand(args[1:])
	default:
		return fmt.Errorf("unknown download target %q", args[0])
	}
}

func downloadJavaCommand(args []string) error {
	fs := flag.NewFlagSet("download java-agent", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	version, output := defaultJavaAgentVersion, ""
	fs.StringVar(&version, "version", version, "Java agent version")
	fs.StringVar(&output, "output", output, "output jar")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("download java-agent does not accept positional arguments")
	}
	if output == "" {
		output = javaAgentCachePath(version)
	}
	if err := downloadJavaAgent(context.Background(), version, output); err != nil {
		return err
	}
	abs, _ := filepath.Abs(output)
	fmt.Println(abs)
	return nil
}

func downloadPythonCommand(args []string) error {
	fs := flag.NewFlagSet("download python-instrumentation", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	venv, python, output := "", "", ""
	fs.StringVar(&venv, "venv", "", "virtual environment")
	fs.StringVar(&python, "python", "", "Python executable")
	fs.StringVar(&output, "output", "", "wheel cache directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if output == "" {
		return errors.New("--output is required")
	}
	if python == "" && venv != "" {
		python = filepath.Join(venv, pythonBin("python"))
	}
	if python == "" {
		python = "python3"
	}
	if err := os.MkdirAll(output, 0o755); err != nil {
		return err
	}
	packages := []string{"opentelemetry-distro", "opentelemetry-exporter-otlp-proto-http"}
	if detected, err := detectPythonInstrumentations(python); err == nil {
		packages = append(packages, detected...)
	} else {
		fmt.Fprintf(os.Stderr, "localotelviewer: could not detect framework instrumentations; downloading core tooling only: %v\n", err)
	}
	cmdArgs := append([]string{"-m", "pip", "download", "--dest", output}, packages...)
	cmd := exec.Command(python, cmdArgs...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("download Python instrumentation: %w", err)
	}
	pythonVersion := "unknown"
	if out, err := exec.Command(python, "--version").CombinedOutput(); err == nil {
		pythonVersion = strings.TrimSpace(string(out))
	}
	manifest, _ := json.MarshalIndent(map[string]string{
		"kind": "python-instrumentation", "pythonVersion": pythonVersion,
		"os": runtime.GOOS, "arch": runtime.GOARCH,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(output, "localotelviewer-manifest.json"), append(manifest, '\n'), 0o644); err != nil {
		return err
	}
	abs, _ := filepath.Abs(output)
	fmt.Println(abs)
	return nil
}

func downloadNodeCommand(args []string) error {
	fs := flag.NewFlagSet("download node-instrumentation", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	version, output := defaultNodeVersion, ""
	nodeVersion := nodeRuntimeVersion()
	fs.StringVar(&version, "version", version, "instrumentation package version")
	fs.StringVar(&nodeVersion, "node-version", nodeVersion, "target Node.js version")
	fs.StringVar(&output, "output", "", "output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if output == "" {
		output = nodeCacheDir(version)
	}
	if err := installNodeInstrumentationFor(output, version, nodeVersion); err != nil {
		return err
	}
	abs, _ := filepath.Abs(output)
	fmt.Println(abs)
	return nil
}

func downloadDotnetCommand(args []string) error {
	fs := flag.NewFlagSet("download dotnet-instrumentation", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	version, output := defaultDotnetVersion, ""
	targetOS, targetArch, targetLibc := runtime.GOOS, goArch(), ""
	if runtime.GOOS == "linux" {
		targetLibc = currentLibc()
	}
	fs.StringVar(&version, "version", version, "instrumentation version")
	fs.StringVar(&output, "output", "", "output directory")
	fs.StringVar(&targetOS, "os", targetOS, "target operating system (linux, darwin, windows)")
	fs.StringVar(&targetArch, "arch", targetArch, "target architecture (x64, arm64)")
	fs.StringVar(&targetLibc, "libc", targetLibc, "target Linux libc (glibc, musl)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if output == "" {
		output = dotnetCacheDirFor(version, targetOS, targetArch, targetLibc)
	}
	if err := installDotnetInstrumentationFor(context.Background(), version, output, targetOS, targetArch, targetLibc); err != nil {
		return err
	}
	abs, _ := filepath.Abs(output)
	fmt.Println(abs)
	return nil
}

func javaAgentCachePath(version string) string {
	return filepath.Join(os.TempDir(), "localotelviewer", "java", version, "opentelemetry-javaagent.jar")
}
func nodeCacheDir(version string) string {
	target := runtime.GOOS + "-" + runtime.GOARCH + "-node" + nodeMajor(nodeRuntimeVersion())
	return filepath.Join(os.TempDir(), "localotelviewer", "node", strings.ReplaceAll(version, "/", "_"), target)
}
func dotnetCacheDir(version string) string {
	return dotnetCacheDirFor(version, runtime.GOOS, goArch(), currentLibc())
}

func dotnetCacheDirFor(version, targetOS, targetArch, targetLibc string) string {
	target := targetOS + "-" + normalizeArch(targetArch)
	if targetOS == "linux" && targetLibc != "" {
		target += "-" + targetLibc
	}
	return filepath.Join(os.TempDir(), "localotelviewer", "dotnet", version, target)
}

func downloadJavaAgent(ctx context.Context, version, output string) error {
	url := "https://github.com/open-telemetry/opentelemetry-java-instrumentation/releases/download/" + releaseTag(version) + "/opentelemetry-javaagent.jar"
	return downloadFile(ctx, url, output)
}

func downloadFile(ctx context.Context, url, output string) error {
	if fileExists(output) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download %s: %s", url, resp.Status)
	}
	tmp := output + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	if err := os.Rename(tmp, output); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func installNodeInstrumentation(dir, version string) error {
	return installNodeInstrumentationFor(dir, version, nodeRuntimeVersion())
}

func installNodeInstrumentationFor(dir, version, nodeVersion string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	pkg := "@opentelemetry/auto-instrumentations-node"
	if version != "" {
		pkg += "@" + version
	}
	cmd := exec.Command("npm", "install", "--prefix", dir, "--ignore-scripts", "--no-audit", "--no-fund", "--no-save", "@opentelemetry/api", pkg)
	if nodeVersion != "" {
		cmd.Env = mergeEnv(os.Environ(), "npm_config_node_version="+strings.TrimPrefix(nodeVersion, "v"))
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("install Node.js instrumentation: %w", err)
	}
	resolved := version
	if b, err := os.ReadFile(filepath.Join(dir, "node_modules", "@opentelemetry", "auto-instrumentations-node", "package.json")); err == nil {
		var p struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(b, &p) == nil && p.Version != "" {
			resolved = p.Version
		}
	}
	manifest, _ := json.MarshalIndent(map[string]string{
		"kind": "node-instrumentation", "version": resolved, "nodeVersion": strings.TrimPrefix(nodeVersion, "v"),
		"os": runtime.GOOS, "arch": runtime.GOARCH,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "localotelviewer-manifest.json"), append(manifest, '\n'), 0o644); err != nil {
		return err
	}
	return nil
}

func nodeRuntimeVersion() string {
	out, err := exec.Command("node", "--version").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}

func nodeMajor(version string) string {
	version = strings.TrimPrefix(strings.TrimSpace(version), "v")
	major, _, _ := strings.Cut(version, ".")
	if major == "" {
		return "unknown"
	}
	return major
}

func installDotnetInstrumentation(ctx context.Context, version, home string) error {
	return installDotnetInstrumentationFor(ctx, version, home, runtime.GOOS, goArch(), currentLibc())
}

func installDotnetInstrumentationFor(ctx context.Context, version, home, targetOS, targetArch, targetLibc string) error {
	if fileExists(filepath.Join(home, "net", "OpenTelemetry.AutoInstrumentation.StartupHook.dll")) {
		return nil
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	asset, err := dotnetAssetNameFor(targetOS, targetArch, targetLibc)
	if err != nil {
		return err
	}
	archive := home + ".zip"
	url := "https://github.com/open-telemetry/opentelemetry-dotnet-instrumentation/releases/download/" + releaseTag(version) + "/" + asset
	if err := downloadFile(ctx, url, archive); err != nil {
		return err
	}
	if err := unzipArchive(archive, home); err != nil {
		return fmt.Errorf("extract .NET instrumentation: %w", err)
	}
	manifest, _ := json.MarshalIndent(map[string]string{
		"kind": "dotnet-instrumentation", "version": strings.TrimPrefix(version, "v"),
		"os": targetOS, "arch": normalizeArch(targetArch), "libc": targetLibc,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(home, "localotelviewer-manifest.json"), append(manifest, '\n'), 0o644); err != nil {
		return err
	}
	return nil
}

func dotnetAssetName() (string, error) {
	return dotnetAssetNameFor(runtime.GOOS, goArch(), currentLibc())
}

func dotnetAssetNameFor(targetOS, targetArch, targetLibc string) (string, error) {
	arch := normalizeArch(targetArch)
	switch targetOS {
	case "darwin":
		return "opentelemetry-dotnet-instrumentation-macos.zip", nil
	case "windows":
		return "opentelemetry-dotnet-instrumentation-windows.zip", nil
	case "linux":
		if targetLibc == "" {
			targetLibc = "glibc"
		}
		if targetLibc != "glibc" && targetLibc != "musl" {
			return "", fmt.Errorf("unsupported Linux libc %q", targetLibc)
		}
		if arch != "x64" && arch != "arm64" {
			return "", fmt.Errorf(".NET automatic instrumentation is unsupported on linux/%s", targetArch)
		}
		return fmt.Sprintf("opentelemetry-dotnet-instrumentation-linux-%s-%s.zip", targetLibc, arch), nil
	default:
		return "", fmt.Errorf(".NET automatic instrumentation is unsupported on %s", targetOS)
	}
}

func normalizeArch(arch string) string {
	if arch == "amd64" {
		return "x64"
	}
	if arch == "386" {
		return "x86"
	}
	return arch
}

func currentLibc() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	if fileExists("/etc/alpine-release") {
		return "musl"
	}
	return "glibc"
}

func unzipArchive(archive, destination string) error {
	r, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer r.Close()
	root, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	for _, file := range r.File {
		target := filepath.Join(root, filepath.FromSlash(file.Name))
		if target != root && !strings.HasPrefix(target, root+string(os.PathSeparator)) {
			return fmt.Errorf("archive contains unsafe path %q", file.Name)
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		mode := file.Mode()
		if mode == 0 {
			mode = 0o644
		}
		dst, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			src.Close()
			return err
		}
		_, copyErr := io.Copy(dst, src)
		closeErr := dst.Close()
		srcErr := src.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if srcErr != nil {
			return srcErr
		}
	}
	return nil
}

func releaseTag(version string) string {
	if strings.HasPrefix(version, "v") {
		return version
	}
	return "v" + version
}

func dotnetEnvironment(home string) ([]string, error) {
	home, _ = filepath.Abs(home)
	hook := filepath.Join(home, "net", "OpenTelemetry.AutoInstrumentation.StartupHook.dll")
	if !fileExists(hook) {
		return nil, fmt.Errorf("invalid .NET instrumentation directory: missing %s", hook)
	}
	base := []string{
		"CORECLR_ENABLE_PROFILING=1", "CORECLR_PROFILER={918728DD-259F-4A6A-AC2B-B85E1B658318}",
		"DOTNET_STARTUP_HOOKS=" + appendPathList(hook, os.Getenv("DOTNET_STARTUP_HOOKS")), "OTEL_DOTNET_AUTO_HOME=" + home,
		"DOTNET_ADDITIONAL_DEPS=" + appendPathList(filepath.Join(home, "AdditionalDeps"), os.Getenv("DOTNET_ADDITIONAL_DEPS")),
		"DOTNET_SHARED_STORE=" + appendPathList(filepath.Join(home, "store"), os.Getenv("DOTNET_SHARED_STORE")),
	}
	platform := ""
	lib := "OpenTelemetry.AutoInstrumentation.Native.so"
	switch runtime.GOOS {
	case "linux":
		platform = "linux-" + goArch()
		if fileExists("/etc/alpine-release") {
			platform = "linux-musl-" + goArch()
		}
	case "darwin":
		platform = "osx-" + goArch()
		lib = "OpenTelemetry.AutoInstrumentation.Native.dylib"
	case "windows":
		x86 := filepath.Join(home, "win-x86", "OpenTelemetry.AutoInstrumentation.Native.dll")
		x64 := filepath.Join(home, "win-x64", "OpenTelemetry.AutoInstrumentation.Native.dll")
		if !fileExists(x86) || !fileExists(x64) {
			return nil, fmt.Errorf("missing .NET Windows native profilers under %s", home)
		}
		return append(base,
			"CORECLR_PROFILER_PATH_32="+x86, "CORECLR_PROFILER_PATH_64="+x64,
			"COR_ENABLE_PROFILING=1", "COR_PROFILER={918728DD-259F-4A6A-AC2B-B85E1B658318}",
			"COR_PROFILER_PATH_32="+x86, "COR_PROFILER_PATH_64="+x64,
		), nil
	default:
		return nil, fmt.Errorf(".NET automatic instrumentation is unsupported on %s", runtime.GOOS)
	}
	native := filepath.Join(home, platform, lib)
	if !fileExists(native) {
		return nil, fmt.Errorf("missing .NET native profiler: %s", native)
	}
	return append(base, "CORECLR_PROFILER_PATH="+native), nil
}

func goArch() string {
	if runtime.GOARCH == "amd64" {
		return "x64"
	}
	if runtime.GOARCH == "386" {
		return "x86"
	}
	return runtime.GOARCH
}
func pythonBin(name string) string {
	if runtime.GOOS == "windows" {
		if name == "python" {
			return filepath.Join("Scripts", "python.exe")
		}
		return filepath.Join("Scripts", name+".exe")
	}
	return filepath.Join("bin", name)
}
func fileExists(path string) bool { info, err := os.Stat(path); return err == nil && !info.IsDir() }
func discoverVenv(cwd, active string) string {
	for _, p := range []string{active, filepath.Join(cwd, ".venv"), filepath.Join(cwd, "venv")} {
		if p != "" && fileExists(filepath.Join(p, pythonBin("python"))) {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	return ""
}

func installPythonInstrumentation(python, wheelhouse string, offline bool) error {
	args := []string{"-m", "pip", "install"}
	if wheelhouse != "" {
		args = append(args, "--no-index", "--find-links", wheelhouse)
	} else if offline {
		return errors.New("Python instrumentation is missing; use --instrumentation <wheel-cache> or run localotelviewer download python-instrumentation")
	}
	args = append(args, "opentelemetry-distro", "opentelemetry-exporter-otlp-proto-http")
	cmd := exec.Command(python, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("install Python instrumentation: %w", err)
	}
	bootstrap := filepath.Join(filepath.Dir(python), executableName("opentelemetry-bootstrap"))
	bargs := []string{"-a", "install"}
	b := exec.Command(bootstrap, bargs...)
	if wheelhouse != "" {
		b.Env = mergeEnv(os.Environ(), "PIP_NO_INDEX=1", "PIP_FIND_LINKS="+wheelhouse)
	}
	b.Stdin, b.Stdout, b.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := b.Run(); err != nil {
		return fmt.Errorf("install detected Python instrumentations: %w", err)
	}
	return nil
}

func detectPythonInstrumentations(python string) ([]string, error) {
	tmp, err := os.MkdirTemp("", "localotelviewer-python-bootstrap-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	install := exec.Command(python, "-m", "pip", "install", "--disable-pip-version-check", "--target", tmp, "opentelemetry-distro")
	if out, err := install.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("prepare bootstrap: %w: %s", err, strings.TrimSpace(string(out)))
	}
	code := "from opentelemetry.instrumentation.bootstrap import run; run()"
	cmd := exec.Command(python, "-c", code, "-a", "requirements")
	cmd.Env = mergeEnv(os.Environ(), "PYTHONPATH="+tmp)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("inspect installed packages: %w", err)
	}
	var result []string
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			result = append(result, line)
		}
	}
	return result, scanner.Err()
}

func executableName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}
func appendOption(existing, value string) string {
	if strings.TrimSpace(existing) == "" {
		return value
	}
	return strings.TrimSpace(existing) + " " + value
}

func appendPathList(first, existing string) string {
	if existing == "" {
		return first
	}
	return first + string(os.PathListSeparator) + existing
}
func chooseServiceName(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func inferNodeServiceName(cwd string) string {
	b, err := os.ReadFile(filepath.Join(cwd, "package.json"))
	if err != nil {
		return filepath.Base(cwd)
	}
	var p struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(b, &p) == nil && p.Name != "" {
		return p.Name
	}
	return filepath.Base(cwd)
}

func inferJavaServiceName(cwd string, cmd []string) string {
	for _, name := range []string{"settings.gradle", "settings.gradle.kts"} {
		b, err := os.ReadFile(filepath.Join(cwd, name))
		if err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.Contains(line, "rootProject.name") {
					if _, rhs, ok := strings.Cut(line, "="); ok {
						return strings.Trim(strings.TrimSpace(rhs), "\"'")
					}
				}
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(cwd, "pom.xml")); err == nil {
		if value := xmlFirst(string(b), "artifactId"); value != "" {
			return value
		}
	}
	for i, arg := range cmd {
		if arg == "-jar" && i+1 < len(cmd) {
			return strings.TrimSuffix(filepath.Base(cmd[i+1]), filepath.Ext(cmd[i+1]))
		}
	}
	return filepath.Base(cwd)
}

func inferDotnetServiceName(cwd string, cmd []string) string {
	matches, _ := filepath.Glob(filepath.Join(cwd, "*.csproj"))
	if len(matches) == 1 {
		if b, err := os.ReadFile(matches[0]); err == nil {
			for _, tag := range []string{"AssemblyName", "PackageId"} {
				if value := xmlFirst(string(b), tag); value != "" {
					return value
				}
			}
			return strings.TrimSuffix(filepath.Base(matches[0]), ".csproj")
		}
	}
	for _, arg := range cmd {
		if strings.HasSuffix(arg, ".dll") || strings.HasSuffix(arg, ".exe") {
			return strings.TrimSuffix(filepath.Base(arg), filepath.Ext(arg))
		}
	}
	return filepath.Base(cwd)
}

func xmlFirst(s, tag string) string {
	start := "<" + tag + ">"
	end := "</" + tag + ">"
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	rest := s[i+len(start):]
	j := strings.Index(rest, end)
	if j < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:j])
}

func nodeRegisterPath(nodeModules string) string {
	for _, rel := range []string{filepath.Join("@opentelemetry", "auto-instrumentations-node", "register.js"), filepath.Join("@opentelemetry", "auto-instrumentations-node", "build", "src", "register.js")} {
		p := filepath.Join(nodeModules, rel)
		if fileExists(p) {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	return ""
}
