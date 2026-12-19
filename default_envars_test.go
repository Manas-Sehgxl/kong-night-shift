package kong_test

import (
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/alecthomas/kong"
)

func TestDefaultEnvarsOptOut(t *testing.T) {
	var cli struct {
		Disabled  string `env:"-" help:"An opted-out flag."`
		Generated string `help:"An automatically configured flag."`
		Explicit  string `env:"KONG_TEST_EXPLICIT" help:"An explicitly configured flag."`
	}
	w := &strings.Builder{}
	app := newEnvParser(t, &cli, envMap{
		"-":                        "literal sentinel",
		"KONG_TEST_AUTO_DISABLED":  "generated despite opt-out",
		"KONG_TEST_AUTO_GENERATED": "generated value",
		"KONG_TEST_EXPLICIT":       "explicit value",
	}, kong.DefaultEnvars("KONG_TEST_AUTO"), kong.Writers(w, w), kong.Exit(func(int) {}))

	_, err := app.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, "", cli.Disabled)
	assert.Equal(t, "generated value", cli.Generated)
	assert.Equal(t, "explicit value", cli.Explicit)

	_, err = app.Parse([]string{"--help"})
	assert.NoError(t, err)
	help := strings.Join(strings.Fields(w.String()), " ")
	assert.Contains(t, help, "An opted-out flag.")
	assert.Contains(t, help, "An automatically configured flag ($KONG_TEST_AUTO_GENERATED).")
	assert.Contains(t, help, "An explicitly configured flag ($KONG_TEST_EXPLICIT).")
}
