package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"

	"github.com/alecthomas/kong"
)

func TestShortFlagAliases(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
	}{
		{"short", []string{"-n", "example"}},
		{"attached", []string{"-nexample"}},
		{"long", []string{"--name=example"}},
		{"explicit short", []string{"-lexample"}},
		{"long name", []string{"--label=example"}},
		{"unicode", []string{"-ñexample"}},
		{"cluster", []string{"-vñexample"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var cli struct {
				Verbose bool   `short:"v"`
				Label   string `short:"l" aliases:"n,ñ,name"`
			}
			_, err := mustNew(t, &cli).Parse(tt.args)
			assert.NoError(t, err)
			assert.Equal(t, "example", cli.Label)
			assert.Equal(t, tt.name == "cluster", cli.Verbose)
		})
	}
}

func TestShortFlagAliasAndSingleCharacterLongName(t *testing.T) {
	var cli struct {
		Label string `aliases:"n"`
		N     string
	}
	_, err := mustNew(t, &cli).Parse([]string{"-n", "short", "--n", "long"})
	assert.NoError(t, err)
	assert.Equal(t, "short", cli.Label)
	assert.Equal(t, "long", cli.N)
}

func TestShortFlagAliasRejectsLongSpelling(t *testing.T) {
	var cli struct {
		Label string `aliases:"n"`
	}
	_, err := mustNew(t, &cli).Parse([]string{"--n", "example"})
	if err == nil {
		t.Fatal("--n unexpectedly matched the short alias")
	}
	assert.Contains(t, err.Error(), "unknown flag --n")
	assert.Contains(t, err.Error(), `"-n"`)
}

func TestDuplicateShortFlagAlias(t *testing.T) {
	var cli struct {
		Verbose bool   `short:"v"`
		Value   string `aliases:"v"`
	}
	_, err := kong.New(&cli)
	assert.EqualError(t, err, "<anonymous struct>.Value: duplicate flag -v")
}

func TestShortFlagAliasesInSiblingCommands(t *testing.T) {
	type command struct {
		Label string `aliases:"n"`
	}
	var cli struct {
		First  command `cmd:"" aliases:"f"`
		Second command `cmd:""`
	}
	_, err := mustNew(t, &cli).Parse([]string{"f", "-n", "example"})
	assert.NoError(t, err)
	assert.Equal(t, "example", cli.First.Label)
}
