package kong_test

import (
	"errors"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/alecthomas/kong"
)

var errInvalidEmbeddedOption = errors.New("invalid embedded option")

// EmbeddedValidationOptions is exported so reflection can access it as an anonymous field.
type EmbeddedValidationOptions struct {
	Value string `default:"valid"`
	calls int
}

func (o *EmbeddedValidationOptions) Validate() error {
	o.calls++
	if o.Value != "valid" {
		return errInvalidEmbeddedOption
	}
	return nil
}

func TestValidateNestedEmbed(t *testing.T) {
	var cli struct {
		Outer struct {
			Options *EmbeddedValidationOptions `embed:""`
		} `embed:""`
	}
	p := mustNew(t, &cli)
	_, err := p.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, "valid", cli.Outer.Options.Value)
	assert.Equal(t, 1, cli.Outer.Options.calls)

	_, err = p.Parse([]string{"--value=invalid"})
	assert.True(t, errors.Is(err, errInvalidEmbeddedOption))
	assert.Equal(t, 2, cli.Outer.Options.calls)
}

type contextValidatedEmbed struct {
	Option  string
	command string
}

func (o *contextValidatedEmbed) Validate(ctx *kong.Context) error {
	o.command = ctx.Selected().Name
	if o.Option == "invalid" {
		return errInvalidEmbeddedOption
	}
	return nil
}

func TestValidateEmbedOnSelectedCommand(t *testing.T) {
	var cli struct {
		First struct {
			Options contextValidatedEmbed `embed:""`
		} `cmd:""`
		Second struct {
			Options contextValidatedEmbed `embed:""`
		} `cmd:""`
	}
	p := mustNew(t, &cli)
	_, err := p.Parse([]string{"first", "--option=invalid"})
	assert.EqualError(t, err, "first: invalid embedded option")
	assert.True(t, errors.Is(err, errInvalidEmbeddedOption))
	assert.Equal(t, "first", cli.First.Options.command)
	assert.Equal(t, "", cli.Second.Options.command)
}

func TestValidatePromotedEmbedOnce(t *testing.T) {
	var cli struct {
		EmbeddedValidationOptions
	}
	p := mustNew(t, &cli)
	_, err := p.Parse(nil)
	assert.NoError(t, err)
	assert.Equal(t, 1, cli.calls)
}

func TestValidatePluginEmbed(t *testing.T) {
	var cli struct {
		kong.Plugins
	}
	plugin := &EmbeddedValidationOptions{}
	cli.Plugins = kong.Plugins{plugin}
	p := mustNew(t, &cli)
	_, err := p.Parse([]string{"--value=invalid"})
	assert.True(t, errors.Is(err, errInvalidEmbeddedOption))
	assert.Equal(t, 1, plugin.calls)
}
