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
		bug bool
		err error
	}
	check := func() result {
		type cli struct {
			Label string `aliases:"n,name"`
		}
		const want = "example"

		var short cli
		parser, err := kong.New(&short)
		if err != nil {
			return result{err: fmt.Errorf("construct parser: %w", err)}
		}
		_, err = parser.Parse([]string{"-n", want})
		if err == nil {
			if short.Label != want {
				return result{err: fmt.Errorf("-n set Label to %q, want %q", short.Label, want)}
			}
			return result{}
		}
		if msg := err.Error(); msg != "unknown flag -n" && !strings.HasPrefix(msg, "unknown flag -n, ") {
			return result{err: fmt.Errorf("unexpected error parsing -n: %w", err)}
		}
		shortErr := err

		// Confirm the rejected spelling is specifically being treated as a long alias.
		var long cli
		parser, err = kong.New(&long)
		if err != nil {
			return result{err: fmt.Errorf("construct control parser: %w", err)}
		}
		if _, err := parser.Parse([]string{"--n", want}); err != nil {
			return result{err: fmt.Errorf("--n control failed: %w", err)}
		}
		if long.Label != want {
			return result{err: fmt.Errorf("--n control set Label to %q, want %q", long.Label, want)}
		}
		return result{bug: true, err: fmt.Errorf("alias n works as --n but is rejected as -n: %w", shortErr)}
	}

	done := make(chan result, 1)
	go func() {
		out := result{err: fmt.Errorf("alias check exited without returning")}
		defer func() {
			if p := recover(); p != nil {
				out = result{err: fmt.Errorf("alias check panicked: %v", p)}
			}
			done <- out
		}()
		out = check()
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case out := <-done:
		if out.bug {
			t.Fatalf("CASEFILE_BUG: %v", out.err)
		}
		if out.err != nil {
			t.Fatal(out.err)
		}
	case <-timer.C:
		t.Fatal("timed out checking flag aliases")
	}
}
