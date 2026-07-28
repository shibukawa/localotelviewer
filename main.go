package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/shibukawa/localotelviewer/internal/viewer"
)

const (
	defaultServeListen   = "127.0.0.1:4318"
	defaultProcessListen = "127.0.0.1:19999"
)

// version is the release identifier. Release builds overwrite it with
// -ldflags "-X main.version=<version>"; local builds keep the dev default.
var version = "0.1.0-dev"

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		var exitErr exitCodeError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.code)
		}
		log.Printf("localotelviewer: %v", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage(os.Stderr)
		return errors.New("subcommand is required")
	}
	switch args[0] {
	case "serve":
		return serve(args[1:])
	case "process", "run":
		return process(args[1:])
	case "process-java":
		return processJava(args[1:])
	case "process-python":
		return processPython(args[1:])
	case "process-node":
		return processNode(args[1:])
	case "process-dotnet":
		return processDotnet(args[1:])
	case "download":
		return downloadInstrumentation(args[1:])
	case "version", "--version", "-v":
		fmt.Println(version)
		return nil
	case "help", "--help", "-h":
		usage(os.Stdout)
		return nil
	default:
		usage(os.Stderr)
		return fmt.Errorf("unknown subcommand %q", args[0])
	}
}

type options struct {
	listen string
	open   bool
	max    int
	cwd    string
}

func flags(name, defaultListen string, args []string) (*flag.FlagSet, options, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var o options
	fs.StringVar(&o.listen, "listen", defaultListen, "OTLP/HTTP and viewer listen address (port 0 chooses a free port)")
	fs.BoolVar(&o.open, "open", false, "open the viewer in the default browser")
	fs.IntVar(&o.max, "max-items", 10000, "maximum retained items per signal")
	if name == "process" {
		fs.StringVar(&o.cwd, "cwd", "", "working directory for the child process")
	}
	err := fs.Parse(args)
	return fs, o, err
}

func serve(args []string) error {
	fs, o, err := flags("serve", defaultServeListen, args)
	if err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("serve does not accept positional arguments")
	}
	s, err := viewer.New(o.listen, o.max)
	if err != nil {
		return err
	}
	printReady(s.URL())
	if o.open {
		openBrowser(s.URL())
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return s.Shutdown(ctx)
}

func process(args []string) error {
	fs, o, err := flags("process", defaultProcessListen, args)
	if err != nil {
		return err
	}
	cmdArgs := fs.Args()
	if len(cmdArgs) > 0 && cmdArgs[0] == "--" {
		cmdArgs = cmdArgs[1:]
	}
	if len(cmdArgs) == 0 {
		return errors.New("usage: localotelviewer process [flags] -- command [args...]")
	}

	cwd := ""
	if o.cwd != "" {
		cwd, err = workingDir(o.cwd)
		if err != nil {
			return err
		}
	}
	return executeProcess(o, cwd, cmdArgs, nil)
}

func executeProcess(o options, cwd string, cmdArgs, extraEnv []string) error {
	baseEnv := os.Environ()
	if hasExplicitOTLPConfig(baseEnv) {
		fmt.Fprintln(os.Stderr, "OpenTelemetry viewer disabled: using the configured OTLP exporter")
		return executeChild(cwd, cmdArgs, mergeEnv(baseEnv, extraEnv...), nil)
	}

	s, err := viewer.New(o.listen, o.max)
	if err != nil {
		return err
	}
	defer s.Shutdown(context.Background())
	printReady(s.URL())
	if o.open {
		openBrowser(s.URL())
	}

	return executeChild(cwd, cmdArgs, mergeEnv(localOTLPEnv(baseEnv, s.URL()), extraEnv...), s.MonitorProcess)
}

func executeChild(cwd string, cmdArgs, env []string, monitor func(int) func()) error {
	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Dir = cwd
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", cmdArgs[0], err)
	}
	if monitor != nil {
		stopMonitoring := monitor(cmd.Process.Pid)
		defer stopMonitoring()
	}

	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigs)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return childResult(err)
	case sig := <-sigs:
		_ = cmd.Process.Signal(sig)
		return childResult(<-done)
	}
}

func hasExplicitOTLPConfig(env []string) bool {
	var endpoint, protocol bool
	for _, item := range env {
		key, _, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		switch key {
		case "OTEL_EXPORTER_OTLP_ENDPOINT":
			endpoint = true
		case "OTEL_EXPORTER_OTLP_PROTOCOL":
			protocol = true
		}
	}
	return endpoint && protocol
}

func mergeEnv(env []string, values ...string) []string {
	replace := make(map[string]string, len(values))
	for _, item := range values {
		key, _, ok := strings.Cut(item, "=")
		if ok {
			replace[key] = item
		}
	}
	out := make([]string, 0, len(env)+len(replace))
	for _, item := range env {
		key, _, _ := strings.Cut(item, "=")
		if _, ok := replace[key]; !ok {
			out = append(out, item)
		}
	}
	for _, item := range replace {
		out = append(out, item)
	}
	return out
}

func localOTLPEnv(env []string, endpoint string) []string {
	remove := map[string]bool{
		"OTEL_EXPORTER_OTLP_ENDPOINT": true, "OTEL_EXPORTER_OTLP_PROTOCOL": true,
		"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT": true, "OTEL_EXPORTER_OTLP_METRICS_ENDPOINT": true,
		"OTEL_EXPORTER_OTLP_LOGS_ENDPOINT": true,
	}
	out := make([]string, 0, len(env)+2)
	for _, item := range env {
		key, _, _ := strings.Cut(item, "=")
		if !remove[key] {
			out = append(out, item)
		}
	}
	return append(out, "OTEL_EXPORTER_OTLP_ENDPOINT="+endpoint, "OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf")
}

func childResult(err error) error {
	if err == nil {
		return nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return exitCodeError{code: ee.ExitCode()}
	}
	return err
}

type exitCodeError struct{ code int }

func (e exitCodeError) Error() string { return fmt.Sprintf("child exited with status %d", e.code) }

func printReady(url string) {
	fmt.Fprintf(os.Stderr, "OpenTelemetry viewer: %s\nOTLP/HTTP endpoint: %s\n", url, url)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("could not open browser: %v", err)
	}
}

func usage(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  localotelviewer serve [--listen %s] [--open]
  localotelviewer process [--listen %s] [--open] [--cwd dir] -- command [args...]
  localotelviewer process-java [flags] -- command [args...]
  localotelviewer process-python [flags] -- command [args...]
  localotelviewer process-node [flags] -- command [args...]
  localotelviewer process-dotnet [flags] -- command [args...]
  localotelviewer download <java-agent|python-instrumentation|node-instrumentation|dotnet-instrumentation> [flags]

The process commands inject a local OTLP/HTTP endpoint into the child environment.
When OTEL_EXPORTER_OTLP_ENDPOINT and OTEL_EXPORTER_OTLP_PROTOCOL are both set,
their values are preserved and no local receiver or viewer is started.
Use --listen 127.0.0.1:0 to choose an available port.
`, defaultServeListen, defaultProcessListen)
}
