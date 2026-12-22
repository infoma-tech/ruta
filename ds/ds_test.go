package ds_test

import (
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/stretchr/testify/require"

	"github.com/infoma-tech/ruta/ds"
)

func TestOnWithModifiers(t *testing.T) {
	require.Equal(t, templ.Attributes{"data-on:input__debounce.300ms": "@get('/q')"},
		ds.On(ds.Input, ds.Get("/q"), ds.Debounce(300*time.Millisecond)))
}

func TestActionURLIsQuoted(t *testing.T) {
	require.Equal(t, `@post('/a\'b')`, ds.Post("/a'b"))
}

func TestSignalsAsJSON(t *testing.T) {
	require.Equal(t, `{"open":false}`, ds.Signals(map[string]any{"open": false})["data-signals"])
}

func TestMergeLaterWins(t *testing.T) {
	require.Equal(t, templ.Attributes{"a": "2", "b": "1"},
		ds.Merge(templ.Attributes{"a": "1", "b": "1"}, templ.Attributes{"a": "2"}))
}
