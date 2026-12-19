package kong_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

func Test1160BrokeDefaultHelpWithDefaultEnvars_636(t *testing.T) {
	t.Setenv("COLUMNS", "80")

	type result struct {
		help string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		finished := false
		defer func() {
			if !finished {
				done <- result{err: fmt.Errorf("rendering help did not return normally (panic: %v)", recover())}
			}
		}()

		var cli struct {
			Version     bool `env:"-" help:"Print version to stdout and exit."`
			Healthcheck bool `env:"-" help:"Probe readiness and exit."`
		}
		var stdout, stderr strings.Builder
		parser, err := kong.New(&cli, kong.Name("xxx"), kong.DefaultEnvars("XXX"),
			kong.Writers(&stdout, &stderr), kong.Exit(func(int) {}))
		if err == nil {
			_, err = parser.Parse([]string{"--help"})
		}
		finished = true
		done <- result{help: stdout.String(), err: err}
	}()

	var rendered result
	select {
	case rendered = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out rendering --help")
	}
	if rendered.err != nil {
		t.Fatalf("could not render --help: %v", rendered.err)
	}

	var affected []string
	for _, flag := range []struct{ name, description string }{
		{"--version", "Print version to stdout and exit."},
		{"--healthcheck", "Probe readiness and exit."},
	} {
		var got string
		for _, line := range strings.Split(rendered.help, "\n") {
			fields := strings.Fields(line)
			if len(fields) > 0 && fields[0] == flag.name {
				got = strings.Join(fields[1:], " ")
				break
			}
		}
		switch got {
		case flag.description:
		case strings.TrimSuffix(flag.description, ".") + " ($-).":
			affected = append(affected, flag.name)
		default:
			t.Fatalf("unexpected help description for %s: %q\nFull help:\n%s", flag.name, got, rendered.help)
		}
	}
	if len(affected) != 0 {
		t.Fatalf("CASEFILE_BUG: DefaultEnvars adds ($-) to help for %s despite env:\"-\"", strings.Join(affected, ", "))
	}
}
