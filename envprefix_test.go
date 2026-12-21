package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestEnvarsCommandEnvPrefix(t *testing.T) {
	type Commands struct {
		Parent struct {
			Flag  string `env:"FLAG"`
			Child struct {
				ChildFlag string `env:"CHILD_FLAG"`
			} `cmd:""`
		} `cmd:"" envprefix:"PARENT_"`
	}
	var cli struct {
		Commands `envprefix:"KONG_"`
		Sibling  struct {
			Flag string `env:"FLAG"`
		} `cmd:"" envprefix:"SIBLING_"`
	}
	parser := newEnvParser(t, &cli, envMap{
		"FLAG":                   "unprefixed",
		"KONG_PARENT_FLAG":       "parent env",
		"KONG_PARENT_CHILD_FLAG": "child env",
		"SIBLING_FLAG":           "sibling",
		"KONG_SIBLING_FLAG":      "wrong scope",
		"PARENT_FLAG":            "missing outer prefix",
	})

	_, err := parser.Parse([]string{"parent", "child", "--child-flag=override"})
	assert.NoError(t, err)
	assert.Equal(t, "parent env", cli.Parent.Flag)
	assert.Equal(t, "override", cli.Parent.Child.ChildFlag)

	_, err = parser.Parse([]string{"parent", "child"})
	assert.NoError(t, err)
	assert.Equal(t, "child env", cli.Parent.Child.ChildFlag)

	_, err = parser.Parse([]string{"sibling"})
	assert.NoError(t, err)
	assert.Equal(t, "sibling", cli.Sibling.Flag)
}
