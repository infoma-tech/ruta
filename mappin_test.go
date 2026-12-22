package ruta_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/infoma-tech/ruta"
)

func TestMapPinColorsOnlyWithAHexColor(t *testing.T) {
	html := render(t, context.Background(), ruta.MapPin(ruta.MapPinProps{Icon: "🔧", Color: "#2563eb", Tone: ruta.Danger}))
	require.Contains(t, html, `data-ruta-pin-color="#2563eb"`)
	require.Contains(t, html, `r-tone-danger`)
	require.Contains(t, html, `aria-hidden="true"`)
	require.Contains(t, html, `>🔧</span>`)

	html = render(t, context.Background(), ruta.MapPin(ruta.MapPinProps{Color: "red;background:url(x)", Label: "Pump"}))
	require.NotContains(t, html, `data-ruta-pin-color`)
	require.Contains(t, html, `role="img" aria-label="Pump"`)
	require.Contains(t, html, ">"+ruta.DefaultMapPinIcon+"</span>")
}
