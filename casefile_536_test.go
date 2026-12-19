package kong_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

type Cli struct{ CommonOptions }
type CommonOptions struct{ VerboseOption }
type VerboseOption struct{ Verbose bool }

// Only the parse goroutine accesses this log; the result channel publishes it.
var afterApplyCalls []bool

func (v VerboseOption) AfterApply() error {
	afterApplyCalls = append(afterApplyCalls, v.Verbose)
	return nil
}

func TestHooksUnexpectedlyInvokedMultipleTimesWhenStructEmbedding_536(t *testing.T) {
	type result struct {
		calls []bool
		err   error
	}
	done := make(chan result, 1)
	go func() {
		out := result{err: fmt.Errorf("Kong did not return normally")}
		defer func() {
			if p := recover(); p != nil {
				out.err = fmt.Errorf("Kong panicked: %v", p)
			}
			done <- out
		}()

		afterApplyCalls = nil
		parser, err := kong.New(&Cli{})
		if err != nil {
			out.err = fmt.Errorf("construct parser: %w", err)
			return
		}
		if _, err := parser.Parse(nil); err != nil {
			out.err = fmt.Errorf("parse empty arguments: %w", err)
			return
		}
		out = result{calls: afterApplyCalls}
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case out := <-done:
		if out.err != nil {
			t.Fatal(out.err)
		}
		switch {
		case len(out.calls) == 1 && !out.calls[0]:
			// The single declared hook fired once with the default flag value.
		case len(out.calls) == 3 && !out.calls[0] && !out.calls[1] && !out.calls[2]:
			t.Fatal("CASEFILE_BUG: the embedded AfterApply hook ran three times with Verbose=false; want one call")
		default:
			t.Fatalf("unexpected AfterApply calls (Verbose values): got %v, want [false]", out.calls)
		}
	case <-timer.C:
		t.Fatal("Kong did not finish parsing empty arguments within 5 seconds")
	}
}
