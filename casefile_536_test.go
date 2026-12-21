package kong_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

type VerboseOption struct {
	Verbose bool
	calls   *[]bool
}

func (v VerboseOption) AfterApply() error {
	*v.calls = append(*v.calls, v.Verbose)
	return nil
}

type CommonOptions struct {
	VerboseOption
}

func TestHooksUnexpectedlyInvokedMultipleTimesWhenStructEmbedding_536(t *testing.T) {
	type CLI struct {
		CommonOptions
	}
	type result struct {
		calls []bool
		err   error
	}
	done := make(chan result, 1)
	go func() {
		var got result
		defer func() {
			if p := recover(); p != nil {
				got.err = fmt.Errorf("Kong panicked: %v", p)
			}
			done <- got
		}()

		cli := &CLI{}
		cli.calls = &got.calls
		parser, err := kong.New(cli)
		if err != nil {
			got.err = fmt.Errorf("construct parser: %w", err)
			return
		}
		if _, err := parser.Parse(nil); err != nil {
			got.err = fmt.Errorf("parse without arguments: %w", err)
		}
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case got := <-done:
		if got.err != nil {
			t.Fatal(got.err)
		}
		for _, verbose := range got.calls {
			if verbose {
				t.Fatal("AfterApply saw Verbose=true without a --verbose flag")
			}
		}
		if len(got.calls) == 0 {
			t.Fatal("AfterApply did not run")
		}
		if len(got.calls) > 1 {
			t.Fatalf("CASEFILE_BUG: twice-embedded VerboseOption.AfterApply ran %d times with Verbose=false; want exactly once", len(got.calls))
		}
	case <-timer.C:
		t.Fatal("timed out constructing the Kong parser or parsing without arguments")
	}
}
