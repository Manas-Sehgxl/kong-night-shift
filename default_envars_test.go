package kong_test

import (
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/alecthomas/kong"
)

func TestDefaultEnvarsOptOut(t *testing.T) {
	var cli struct {
		OptOut    bool   `env:"-" help:"An opt-out flag."`
		Generated string `help:"A generated environment binding."`
	}
	var output strings.Builder
	parser := newEnvParser(t, &cli, envMap{
		"-":              "true",
		"KONG_OPT_OUT":   "true",
		"KONG_GENERATED": "from-env",
	}, kong.DefaultEnvars("KONG"), kong.Writers(&output, &output), kong.Exit(func(int) {}))

	_, err := parser.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, false, cli.OptOut)
	assert.Equal(t, "from-env", cli.Generated)

	_, err = parser.Parse([]string{"--help"})
	assert.NoError(t, err)
	assert.Contains(t, output.String(), "An opt-out flag.")
	assert.Contains(t, output.String(), "A generated environment binding ($KONG_GENERATED).")
}
