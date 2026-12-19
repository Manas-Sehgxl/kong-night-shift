package kong_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

func TestSingleLetterAliasShouldBeTreatedAsA_589(t *testing.T) {
	type result struct {
		value string
		err   error
	}
	parse := func(spelling string) result {
		done := make(chan result, 1)
		go func() {
			var r result
			defer func() {
				if p := recover(); p != nil {
					r.err = fmt.Errorf("panic: %v", p)
				}
				done <- r
			}()

			var cli struct {
				Label string `aliases:"n,name"`
			}
			parser, err := kong.New(&cli)
			if err != nil {
				r.err = fmt.Errorf("create parser: %w", err)
				return
			}
			parser.Exit = func(code int) { panic(fmt.Sprintf("unexpected exit %d", code)) }
			_, r.err = parser.Parse([]string{spelling, "hello"})
			r.value = cli.Label
		}()

		select {
		case r := <-done:
			return r
		case <-time.After(5 * time.Second):
			t.Fatalf("parsing %s did not finish within 5 seconds", spelling)
			return result{}
		}
	}

	if r := parse("--name"); r.err != nil || r.value != "hello" {
		t.Fatalf("long alias --name: Label = %q, error = %v; want hello and no error", r.value, r.err)
	}
	r := parse("-n")
	if r.err != nil {
		msg := r.err.Error()
		if msg == "unknown flag -n" || strings.HasPrefix(msg, "unknown flag -n, did you mean ") {
			if long := parse("--n"); long.err == nil && long.value == "hello" {
				t.Fatalf("CASEFILE_BUG: aliases:\"n,name\" accepts --n but rejects the short alias -n: %v", r.err)
			} else {
				t.Fatalf("-n was unknown, but --n did not work either: Label = %q, error = %v", long.value, long.err)
			}
		}
		t.Fatalf("parsing -n: %v", r.err)
	}
	if r.value != "hello" {
		t.Fatalf("-n set Label to %q; want hello", r.value)
	}
}
