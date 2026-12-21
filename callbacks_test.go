package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"

	"github.com/alecthomas/kong"
)

type embeddedHookLog []string

type ValueHookOptions struct {
	Label string
}

func (v ValueHookOptions) AfterApply(log *embeddedHookLog) error {
	*log = append(*log, v.Label)
	return nil
}

type NestedHookOptions struct {
	ValueHookOptions
}

type OtherNestedHookOptions struct {
	ValueHookOptions
}

type PointerHookOptions struct {
	Count int `kong:"-"`
}

func (p *PointerHookOptions) AfterApply(log *embeddedHookLog) error {
	p.Count++
	*log = append(*log, "pointer")
	return nil
}

type NestedPointerHookOptions struct {
	PointerHookOptions
}

type GenericHookRoot[T any] struct {
	*PointerHookOptions
}

func (g *GenericHookRoot[T]) AfterApply(log *embeddedHookLog) error {
	*log = append(*log, "root")
	return nil
}

type HookInterface interface {
	AfterApply(*embeddedHookLog) error
}

type privateHookOptions struct {
	ValueHookOptions
}

func TestPromotedHooksRunOncePerField(t *testing.T) {
	tests := []struct {
		name  string
		cli   any
		args  []string
		calls embeddedHookLog
	}{
		{
			name: "nested anonymous and named embeds",
			cli: &struct {
				NestedHookOptions
				Other ValueHookOptions `embed:"" prefix:"other-"`
			}{},
			args:  []string{"--label=nested", "--other-label=other"},
			calls: embeddedHookLog{"nested", "other"},
		},
		{
			name: "shallow promotion alongside deeper hook of same type",
			cli: &struct {
				NestedHookOptions `prefix:"nested-"`
				ValueHookOptions
			}{},
			args:  []string{"--label=shallow", "--nested-label=nested"},
			calls: embeddedHookLog{"shallow", "nested"},
		},
		{
			name: "ambiguous equal-depth hooks",
			cli: &struct {
				NestedHookOptions      `prefix:"left-"`
				OtherNestedHookOptions `prefix:"right-"`
			}{},
			args:  []string{"--left-label=left", "--right-label=right"},
			calls: embeddedHookLog{"left", "right"},
		},
		{
			name:  "pointer receiver through anonymous pointer",
			cli:   &struct{ *PointerHookOptions }{&PointerHookOptions{}},
			calls: embeddedHookLog{"pointer"},
		},
		{
			name:  "pointer receiver through nested value embeds",
			cli:   &struct{ NestedPointerHookOptions }{},
			calls: embeddedHookLog{"pointer"},
		},
		{
			name:  "explicit generic hook shadows anonymous pointer hook",
			cli:   &GenericHookRoot[int]{&PointerHookOptions{}},
			calls: embeddedHookLog{"root", "pointer"},
		},
		{
			name:  "anonymous interface",
			cli:   &struct{ HookInterface }{&ValueHookOptions{}},
			args:  []string{"--label=interface"},
			calls: embeddedHookLog{"interface"},
		},
		{
			name:  "promotion through unexported field",
			cli:   &struct{ privateHookOptions }{},
			args:  []string{"--label=private"},
			calls: embeddedHookLog{"private"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var log embeddedHookLog
			_, err := mustNew(t, test.cli, kong.Bind(&log)).Parse(test.args)
			assert.NoError(t, err)
			assert.Equal(t, test.calls, log)
		})
	}
}
