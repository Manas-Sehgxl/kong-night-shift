package kong_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/alecthomas/kong"
)

type reproCLI struct {
	SubCmd1 reproSubcommand `kong:"cmd,name='sub-cmd1'"`
	SubCmd2 reproSubcommand `kong:"cmd,name='sub-cmd2'"`
	runs    int
}

func (c *reproCLI) Run() error {
	c.runs++
	return nil
}

type reproSubcommand struct{ runs int }

func (c *reproSubcommand) Run() error {
	c.runs++
	return nil
}

func TestAllowRootCommandsWhenThereAreSubcommands_561(t *testing.T) {
	const missingCommand = `expected one of "sub-cmd1", "sub-cmd2"`
	reportedBug := errors.New(`myapp with no arguments rejected root Run(): ` + missingCommand)

	check := func() error {
		// Check the explicit subcommand first, with a fresh CLI for each invocation.
		var subCLI reproCLI
		subParser, err := kong.New(&subCLI, kong.Name("myapp"))
		if err != nil {
			return fmt.Errorf("construct subcommand parser: %w", err)
		}
		ctx, err := subParser.Parse([]string{"sub-cmd1"})
		if err != nil {
			return fmt.Errorf("parse myapp sub-cmd1: %w", err)
		}
		if err := ctx.Run(); err != nil {
			return fmt.Errorf("run myapp sub-cmd1: %w", err)
		}
		if subCLI.SubCmd1.runs != 1 || subCLI.SubCmd2.runs != 0 {
			return fmt.Errorf("myapp sub-cmd1: subcommand runs = (%d, %d), want (1, 0)", subCLI.SubCmd1.runs, subCLI.SubCmd2.runs)
		}

		var rootCLI reproCLI
		rootParser, err := kong.New(&rootCLI, kong.Name("myapp"))
		if err != nil {
			return fmt.Errorf("construct root parser: %w", err)
		}
		ctx, err = rootParser.Parse(nil)
		if err != nil {
			if err.Error() == missingCommand {
				return reportedBug
			}
			return fmt.Errorf("parse myapp with no arguments: %w", err)
		}
		if err := ctx.Run(); err != nil {
			return fmt.Errorf("run myapp with no arguments: %w", err)
		}
		if rootCLI.runs != 1 || rootCLI.SubCmd1.runs != 0 || rootCLI.SubCmd2.runs != 0 {
			return fmt.Errorf("myapp with no arguments: root and subcommand runs = (%d, %d, %d), want (1, 0, 0)", rootCLI.runs, rootCLI.SubCmd1.runs, rootCLI.SubCmd2.runs)
		}
		return nil
	}

	done := make(chan error, 1)
	go func() {
		err := errors.New("CLI check did not return")
		defer func() {
			if p := recover(); p != nil {
				err = fmt.Errorf("CLI check panicked: %v", p)
			}
			done <- err
		}()
		err = check()
	}()

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case err := <-done:
		if err == reportedBug {
			t.Fatalf("CASEFILE_BUG: %v", err)
		}
		if err != nil {
			t.Fatal(err)
		}
	case <-timer.C:
		t.Fatal("CLI check timed out")
	}
}
