package kong_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

func Test1160BrokeDefaultHelpWithDefaultEnvars_636(t *testing.T) {
	type result struct {
		help      string
		err       error
		panicVal  interface{}
		completed bool
	}
	done := make(chan result, 1)
	go func() {
		var res result
		defer func() {
			res.panicVal = recover()
			done <- res
		}()

		var cli struct {
			Version     bool `env:"-" help:"Print version to stdout and exit."`
			Healthcheck bool `env:"-" help:"Probe readiness and exit."`
		}
		var stdout, stderr bytes.Buffer
		parser, err := kong.New(&cli, kong.Name("xxx"), kong.DefaultEnvars(""),
			kong.Writers(&stdout, &stderr), kong.Exit(func(int) {}))
		if err == nil {
			_, err = parser.Parse([]string{"--help"})
		}
		res.help, res.err, res.completed = stdout.String(), err, true
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	var res result
	select {
	case res = <-done:
	case <-timer.C:
		t.Fatal("timed out waiting for Kong's default help")
	}
	if !res.completed {
		t.Fatalf("Kong did not finish generating help (panic: %v)", res.panicVal)
	}
	if res.err != nil {
		t.Fatalf("could not generate default help: %v", res.err)
	}

	var affected []string
	for _, want := range []struct{ flag, description string }{
		{"--version", "Print version to stdout and exit."},
		{"--healthcheck", "Probe readiness and exit."},
	} {
		var got string
		for _, line := range strings.Split(res.help, "\n") {
			name, description, ok := strings.Cut(strings.TrimSpace(line), " ")
			if ok && name == want.flag {
				got = strings.TrimSpace(description)
				break
			}
		}
		switch got {
		case want.description:
		case strings.TrimSuffix(want.description, ".") + " ($-).":
			affected = append(affected, want.flag)
		default:
			t.Fatalf("unexpected help for %s: got %q, want %q\nFull help:\n%s", want.flag, got, want.description, res.help)
		}
	}
	if len(affected) > 0 {
		t.Fatalf("CASEFILE_BUG: default help adds ($-) to %s despite env:\"-\"", strings.Join(affected, " and "))
	}
}
