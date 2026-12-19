package kong_test

import (
	"testing"

	"github.com/alecthomas/assert/v2"

	"github.com/alecthomas/kong"
)

type embeddedHookLog []string

type EmbeddedValueHook struct {
	Verbose bool
}

func (h EmbeddedValueHook) AfterApply(log *embeddedHookLog) error {
	if h.Verbose {
		*log = append(*log, "verbose")
	}
	return nil
}

type EmbeddedPointerHook struct{}

func (*EmbeddedPointerHook) AfterApply(log *embeddedHookLog) error {
	*log = append(*log, "pointer")
	return nil
}

type EmbeddedHookLayer struct{ EmbeddedValueHook }

type explicitEmbeddedHook struct {
	EmbeddedHookLayer
	Pointer *EmbeddedPointerHook `embed:""`
}

func (*explicitEmbeddedHook) AfterApply(log *embeddedHookLog) error {
	*log = append(*log, "root")
	return nil
}

type privateEmbeddedHook struct{}

func (privateEmbeddedHook) AfterApply(log *embeddedHookLog) error {
	*log = append(*log, "private")
	return nil
}

type EmbeddedPrivateHookLayer struct{ privateEmbeddedHook }

type EmbeddedHookInterface interface {
	AfterApply(*embeddedHookLog) error
}

type genericEmbeddedHook[T any] struct{ EmbeddedPointerHook }

func (*genericEmbeddedHook[T]) AfterApply(log *embeddedHookLog) error {
	*log = append(*log, "generic")
	return nil
}

func TestEmbeddedHooksRunOnce(t *testing.T) {
	for _, test := range []struct {
		name string
		cli  any
		args []string
		want embeddedHookLog
	}{
		{"nested value receiver", &struct{ EmbeddedHookLayer }{}, []string{"--verbose"}, embeddedHookLog{"verbose"}},
		{"embedded pointer", &struct{ *EmbeddedPointerHook }{&EmbeddedPointerHook{}}, nil, embeddedHookLog{"pointer"}},
		{"pointer receiver on embedded value", &struct{ EmbeddedPointerHook }{}, nil, embeddedHookLog{"pointer"}},
		{"explicit and tagged hooks", &explicitEmbeddedHook{}, []string{"--verbose"}, embeddedHookLog{"root", "verbose", "pointer"}},
		{"ambiguous promoted hooks", &struct {
			EmbeddedValueHook
			*EmbeddedPointerHook
		}{EmbeddedValueHook{}, &EmbeddedPointerHook{}}, []string{"--verbose"}, embeddedHookLog{"verbose", "pointer"}},
		{"private promoted hook", &struct {
			privateEmbeddedHook
			EmbeddedHookLayer
		}{}, []string{"--verbose"}, embeddedHookLog{"private", "verbose"}},
		{"nested private promoted hook", &struct{ EmbeddedPrivateHookLayer }{}, nil, embeddedHookLog{"private"}},
		{"distinct hooks of the same type", &struct {
			First  EmbeddedPointerHook `embed:""`
			Second EmbeddedPointerHook `embed:""`
		}{}, nil, embeddedHookLog{"pointer", "pointer"}},
		{"hook through embedded interface", &struct{ EmbeddedHookInterface }{&EmbeddedPointerHook{}}, nil, embeddedHookLog{"pointer"}},
		{"explicit generic hook", &genericEmbeddedHook[int]{}, nil, embeddedHookLog{"generic", "pointer"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var log embeddedHookLog
			_, err := mustNew(t, test.cli, kong.Bind(&log)).Parse(test.args)
			assert.NoError(t, err)
			assert.Equal(t, test.want, log)
		})
	}
}
