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
		var res result
		defer func() {
			if p := recover(); p != nil {
				res.err = fmt.Errorf("panic generating command help: %v", p)
			}
			done <- res
		}()

		var output bytes.Buffer
		parser, err := kong.New(&WrapCLI{}, kong.Writers(&output, &output), kong.Exit(func(int) {}))
		if err != nil {
			res.err = fmt.Errorf("build CLI: %w", err)
			return
		}
		if _, err := parser.Parse([]string{"cmd", "-h"}); err != nil {
			res.err = fmt.Errorf("parse cmd -h: %w", err)
			return
		}
		res.help = output.String()
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	var help string
	select {
	case res := <-done:
		if res.err != nil {
			t.Fatal(res.err)
		}
		help = res.help
	case <-timer.C:
		t.Fatal("timed out generating help for cmd -h")
	}

	flagHelp := func(flag string) string {
		for _, line := range strings.Split(help, "\n") {
			fields := strings.Fields(line)
			if len(fields) > 0 && fields[0] == flag {
				return strings.Join(fields[1:], " ")
			}
		}
		return ""
	}
	if got := flagHelp("--top-flag=STRING"); got != "($APP_TOP_FLAG)" {
		t.Fatalf("cmd -h: expected --top-flag=STRING to show ($APP_TOP_FLAG), got %q\n%s", got, help)
	}
	const want = "($APP_CMD_INNER_FLAG)"
	switch got := flagHelp("--inner-flag=STRING"); got {
	case want:
	case "($INNER_FLAG)":
		t.Fatalf("CASEFILE_BUG: cmd -h shows %s for --inner-flag; want %s", got, want)
	default:
		t.Fatalf("cmd -h: unexpected help for --inner-flag=STRING: got %q, want %q\n%s", got, want, help)
	}
}
