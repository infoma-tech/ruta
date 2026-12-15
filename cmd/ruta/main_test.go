package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDocsFallsBackAndShowsProps(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, run([]string{"docs", "badge", "--lang", "uk"}, &out))
	require.Contains(t, out.String(), `no "uk" translation`)
	require.Contains(t, out.String(), "go doc github.com/infoma-tech/ruta.BadgeProps")
}

func TestDocsTranslated(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, run([]string{"docs", "--lang", "uk", "IconButton"}, &out))
	require.Contains(t, out.String(), "# Кнопка")
}

func TestLintFindsRawMarkup(t *testing.T) {
	dir := t.TempDir()
	src := "templ X() {\n\t<dialog open></dialog>\n\t<input type=\"hidden\" name=\"a\"/>\n\t<div style=\"color:red\"></div>\n\t<select></select> // ruta:ignore\n}\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "x.templ"), []byte(src), 0o600))

	var out bytes.Buffer
	err := run([]string{"lint", dir}, &out)
	require.Error(t, err)
	require.Contains(t, out.String(), "x.templ:2: raw <dialog>")
	require.Contains(t, out.String(), "x.templ:4: inline style")
	require.NotContains(t, out.String(), ":3:")
	require.NotContains(t, out.String(), ":5:")

	out.Reset()
	err = run([]string{"lint", "--max-style", "1", dir}, &out)
	require.Error(t, err)
	require.NotContains(t, out.String(), "inline style")
}
