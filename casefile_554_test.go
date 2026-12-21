package kong_test

import (
	"errors"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

var errEmbeddedValidation = errors.New("embedded validator rejected the input")

type embeddedOptions struct {
	Value string
	calls int
}

func (o *embeddedOptions) Validate() error {
	o.calls++
	return errEmbeddedValidation
}

func TestCustomValidatorDoesNotRunForEmbeddedStructs_554(t *testing.T) {
	type result struct {
		setupErr error
		parseErr error
		panicVal any
		finished bool
		value    string
		calls    int
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			r.panicVal = recover()
			done <- r
		}()

		// A named embed flattens the flags without promoting Validate to the CLI.
		var cli struct {
			Options embeddedOptions `embed:""`
		}
		parser, err := kong.New(&cli)
		r.setupErr = err
		if err == nil {
			_, r.parseErr = parser.Parse([]string{"--value=invalid"})
			r.value = cli.Options.Value
			r.calls = cli.Options.calls
		}
		r.finished = true
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		if !r.finished {
			t.Fatalf("Kong did not return normally (panic: %v)", r.panicVal)
		}
		if r.setupErr != nil {
			t.Fatalf("constructing parser: %v", r.setupErr)
		}
		if r.parseErr != nil && !errors.Is(r.parseErr, errEmbeddedValidation) {
			t.Fatalf("unexpected parse error: %v", r.parseErr)
		}
		if r.value != "invalid" {
			t.Fatalf("embedded option was not populated: got %q", r.value)
		}
		if r.calls == 0 && r.parseErr == nil {
			t.Fatal("CASEFILE_BUG: Kong accepted --value=invalid without calling Validate on the embedded struct")
		}
		if r.calls == 0 || !errors.Is(r.parseErr, errEmbeddedValidation) {
			t.Fatalf("expected the embedded validator's error; got %v after %d calls", r.parseErr, r.calls)
		}
	case <-timer.C:
		t.Fatal("Kong parser did not finish within 5 seconds")
	}
}
