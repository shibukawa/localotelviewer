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

const version = "0.1.0"

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		var exitErr exitCodeError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.code)
		}
		log.Printf("otelviewer: %v", err)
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
}

func flags(name, defaultListen string, args []string) (*flag.FlagSet, options, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var o options
	fs.StringVar(&o.listen, "listen", defaultListen, "OTLP/HTTP and viewer listen address (port 0 chooses a free port)")
	fs.BoolVar(&o.open, "open", false, "open the viewer in the default browser")
	fs.IntVar(&o.max, "max-items", 10000, "maximum retained items per signal")
	err := fs.Parse(args)
	return fs, o, err
}

func serve(args []string) error {
	fs, o, err := flags("serve", "127.0.0.1:4318", args)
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
	fs, o, err := flags("process", "127.0.0.1:0", args)
	if err != nil {
		return err
	}
	cmdArgs := fs.Args()
	if len(cmdArgs) > 0 && cmdArgs[0] == "--" {
		cmdArgs = cmdArgs[1:]
	}
	if len(cmdArgs) == 0 {
		return errors.New("usage: otelviewer process [flags] -- command [args...]")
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

	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = localOTLPEnv(os.Environ(), s.URL())
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", cmdArgs[0], err)
	}
	stopMonitoring := s.MonitorProcess(cmd.Process.Pid)
	defer stopMonitoring()

	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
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
	fmt.Fprintln(w, `Usage:
  otelviewer serve [--listen 127.0.0.1:4318] [--open]
  otelviewer process [--listen 127.0.0.1:0] [--open] -- command [args...]

The process command injects a local OTLP/HTTP endpoint into the child environment.`)
}
