package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"

	"github.com/alecthomas/kong"
)

func TestShortFlagAliases(t *testing.T) {
	for _, args := range [][]string{
		{"-q", "-s", "hello"},
		{"-qéhello"},
		{"-q", "--label=hello"},
		{"-q", "-t", "hello"},
	} {
		t.Run(args[len(args)-1], func(t *testing.T) {
			var cli struct {
				Quiet bool   `aliases:"q"`
				Text  string `short:"t" aliases:"s,é,label"`
			}
			_, err := mustNew(t, &cli).Parse(args)
			assert.NoError(t, err)
			assert.True(t, cli.Quiet)
			assert.Equal(t, "hello", cli.Text)
		})
	}
}

func TestShortFlagAliasIsNotLong(t *testing.T) {
	var cli struct {
		Quiet bool `aliases:"q"`
	}
	_, err := mustNew(t, &cli).Parse([]string{"--q"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown flag --q")
}

func TestShortFlagAliasConflictsWithShortFlag(t *testing.T) {
	var cli struct {
		Quiet bool `short:"q"`
		Quick bool `aliases:"q"`
	}
	_, err := kong.New(&cli)
	assert.EqualError(t, err, "<anonymous struct>.Quick: duplicate flag -q")
}

func TestShortFlagAliasesOnPeerCommands(t *testing.T) {
	type command struct {
		Quiet bool `aliases:"q"`
	}
	var cli struct {
		One command `cmd:"" aliases:"o"`
		Two command `cmd:""`
	}
	_, err := mustNew(t, &cli).Parse([]string{"o", "-q"})
	assert.NoError(t, err)
	assert.True(t, cli.One.Quiet)
	assert.False(t, cli.Two.Quiet)
}
