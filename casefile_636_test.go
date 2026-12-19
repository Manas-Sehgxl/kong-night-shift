package kong_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

func Test1160BrokeDefaultHelpWithDefaultEnvars_636(t *testing.T) {
	type result struct {
		help string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		var r result
		completed := false
		defer func() {
			if !completed {
				r.err = fmt.Errorf("help generation aborted (panic: %v)", recover())
			}
			done <- r
		}()

		var cli struct {
			Version     bool `env:"-" help:"Print version to stdout and exit."`
			Healthcheck bool `env:"-" help:"Probe readiness and exit."`
		}
		var stdout, stderr bytes.Buffer
		exitCode := -1
		app, err := kong.New(&cli, kong.Name("xxx"), kong.DefaultEnvars("XXX"),
			kong.Writers(&stdout, &stderr), kong.Exit(func(code int) { exitCode = code }))
		if err != nil {
			r.err = fmt.Errorf("construct CLI: %w", err)
		} else if _, err := app.Parse([]string{"--help"}); err != nil {
			r.err = fmt.Errorf("parse --help: %w", err)
		} else if exitCode != 0 || stderr.Len() != 0 {
			r.err = fmt.Errorf("unexpected help exit code %d, stderr: %q", exitCode, stderr.String())
		} else {
			r.help = stdout.String()
		}
		completed = true
	}()

	var r result
	select {
	case r = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out generating default help")
	}
	if r.err != nil {
		t.Fatal(r.err)
	}

	var affected []string
	for _, flag := range []struct{ name, description string }{
		{"--version", "Print version to stdout and exit."},
		{"--healthcheck", "Probe readiness and exit."},
	} {
		var descriptions []string
		for _, line := range strings.Split(r.help, "\n") {
			fields := strings.Fields(line)
			if len(fields) > 0 && fields[0] == flag.name {
				descriptions = append(descriptions, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), flag.name)))
			}
		}
		if len(descriptions) != 1 {
			t.Fatalf("expected one help line for %s, got %d in:\n%s", flag.name, len(descriptions), r.help)
		}
		switch descriptions[0] {
		case flag.description:
		case strings.TrimSuffix(flag.description, ".") + " ($-).":
			affected = append(affected, flag.name)
		default:
			t.Fatalf("unexpected help description for %s: %q (want %q)", flag.name, descriptions[0], flag.description)
		}
	}
	if len(affected) != 0 {
		t.Fatalf("CASEFILE_BUG: default help adds ($-) to %s despite env:\"-\" with DefaultEnvars", strings.Join(affected, ", "))
	}
}
