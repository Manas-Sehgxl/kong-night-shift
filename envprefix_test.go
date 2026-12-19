package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestEnvarsEnvPrefixAcrossCommands(t *testing.T) {
	type Leaf struct {
		Value string `env:"PRIMARY,FALLBACK"`
	}
	type Embedded struct {
		Outer struct {
			Middle struct {
				Leaf Leaf `kong:"cmd,envprefix=LEAF_"`
			} `cmd:""`
		} `kong:"cmd,envprefix=OUTER_"`
		Sibling Leaf `cmd:""`
	}
	var cli struct {
		Embedded `envprefix:"KONG_"`
	}
	parser := newEnvParser(t, &cli, envMap{
		"KONG_OUTER_LEAF_FALLBACK": "nested",
		"KONG_PRIMARY":             "sibling",
		"PRIMARY":                  "unprefixed",
	})

	_, err := parser.Parse([]string{"outer", "middle", "leaf"})
	assert.NoError(t, err)
	assert.Equal(t, "nested", cli.Outer.Middle.Leaf.Value)

	_, err = parser.Parse([]string{"sibling"})
	assert.NoError(t, err)
	assert.Equal(t, "sibling", cli.Sibling.Value)
}
