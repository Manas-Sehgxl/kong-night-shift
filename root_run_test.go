package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

type rootWithSubcommands struct {
	Flag string             `required:""`
	Sub  runnableSubcommand `cmd:""`
	Nest struct {
		Leaf runnableSubcommand `cmd:""`
	} `cmd:""`
	runs []string
}

func (c *rootWithSubcommands) Run() error {
	c.runs = append(c.runs, "root")
	return nil
}

type runnableSubcommand struct{}

func (runnableSubcommand) Run(c *rootWithSubcommands) error {
	c.runs = append(c.runs, "sub")
	return nil
}

func TestRunnableRootWithSubcommands(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
		runs []string
		err  string
	}{
		{name: "root", args: []string{"--flag=value"}, runs: []string{"root"}},
		{name: "explicit subcommand", args: []string{"--flag=value", "sub"}, runs: []string{"sub", "root"}},
		{name: "missing required flag", err: "missing flags: --flag=STRING"},
		{name: "missing nested command", args: []string{"--flag=value", "nest"}, err: `expected "leaf"`},
		{name: "unknown command", args: []string{"--flag=value", "unknown"}, err: "unexpected argument unknown"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var cli rootWithSubcommands
			ctx, err := mustNew(t, &cli).Parse(test.args)
			if test.err != "" {
				assert.EqualError(t, err, test.err)
				return
			}
			assert.NoError(t, err)
			assert.NoError(t, ctx.Run())
			assert.Equal(t, test.runs, cli.runs)
		})
	}
}
