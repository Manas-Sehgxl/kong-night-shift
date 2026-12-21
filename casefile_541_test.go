package kong_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

func TestEnvprefixNotPropagatedToSubCommands_541(t *testing.T) {
	type CmdCLI struct {
		InnerFlag string `kong:"env=INNER_FLAG"`
	}
	type TestCLI struct {
		TopFlag string `kong:"env=TOP_FLAG"`
		Cmd     CmdCLI `kong:"cmd,envprefix=CMD_"`
	}
	type WrapCLI struct {
		TestCLI `kong:"envprefix=APP_"`
	}

	type result struct {
		help string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			if p := recover(); p != nil {
				r.err = fmt.Errorf("panic while getting command help: %v", p)
			}
			done <- r
		}()

		var cli WrapCLI
		var help bytes.Buffer
		exitCode := -1
		parser, err := kong.New(&cli, kong.Writers(&help, &help), kong.Exit(func(code int) {
			exitCode = code
		}))
		if err != nil {
			r.err = fmt.Errorf("constructing CLI: %w", err)
			return
		}
		if _, err := parser.Parse([]string{"cmd", "-h"}); err != nil {
			r.err = fmt.Errorf("parsing cmd -h: %w", err)
			return
		}
		if exitCode != 0 {
			r.err = fmt.Errorf("cmd -h did not request a successful exit (exit code %d)", exitCode)
			return
		}
		r.help = help.String()
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	var r result
	select {
	case r = <-done:
	case <-timer.C:
		t.Fatal("timed out getting cmd -h output")
	}
	if r.err != nil {
		t.Fatal(r.err)
	}

	hasLine := func(want string) bool {
		for _, line := range strings.Split(r.help, "\n") {
			if strings.Join(strings.Fields(line), " ") == want {
				return true
			}
		}
		return false
	}
	if !hasLine("--top-flag=STRING ($APP_TOP_FLAG)") {
		t.Fatalf("expected --top-flag to document $APP_TOP_FLAG; help:\n%s", r.help)
	}
	if hasLine("--inner-flag=STRING ($APP_CMD_INNER_FLAG)") {
		return
	}
	if hasLine("--inner-flag=STRING ($INNER_FLAG)") {
		t.Fatal("CASEFILE_BUG: cmd -h documents $INNER_FLAG for --inner-flag, want $APP_CMD_INNER_FLAG")
	}
	t.Fatalf("expected --inner-flag to document $APP_CMD_INNER_FLAG; unexpected help:\n%s", r.help)
}
