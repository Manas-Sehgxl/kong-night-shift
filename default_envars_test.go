package kong_test

import (
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/alecthomas/kong"
)

func TestDefaultEnvarsOptOut(t *testing.T) {
	var cli struct {
		Disabled  string `env:"-" default:"fallback" help:"Opt out."`
		Generated string `help:"Use the generated name."`
		Explicit  string `env:"KONG_TEST_EXPLICIT" help:"Use the explicit name."`
	}
	t.Setenv("-", "from-dash")
	t.Setenv("KONG_TEST_DISABLED", "from-generated-name")
	t.Setenv("KONG_TEST_GENERATED", "generated")
	t.Setenv("KONG_TEST_EXPLICIT", "explicit")

	w := &strings.Builder{}
	k := mustNew(t, &cli, kong.DefaultEnvars("KONG_TEST"), kong.Exit(func(int) {}), kong.Writers(w, w))
	_, err := k.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, "fallback", cli.Disabled)
	assert.Equal(t, "generated", cli.Generated)
	assert.Equal(t, "explicit", cli.Explicit)

	_, err = k.Parse([]string{"--help"})
	assert.NoError(t, err)
	assert.Contains(t, w.String(), "Opt out.")
	assert.Contains(t, w.String(), "Use the generated name ($KONG_TEST_GENERATED).")
	assert.Contains(t, w.String(), "Use the explicit name ($KONG_TEST_EXPLICIT).")
}
