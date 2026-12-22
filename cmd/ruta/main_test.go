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
	require.NoError(t, run([]string{"docs", "badge", "--lang", "de"}, &out))
	require.Contains(t, out.String(), `no "de" translation`)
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

func TestLintBaselineFailsOnlyOnNewFindings(t *testing.T) {
	dir := t.TempDir()
	views := filepath.Join(dir, "views")
	require.NoError(t, os.Mkdir(views, 0o755))
	page := filepath.Join(views, "x.templ")
	base := filepath.Join(dir, "baseline")
	require.NoError(t, os.WriteFile(page, []byte("templ X() {\n\t<table></table>\n}\n"), 0o600))

	var out bytes.Buffer
	require.NoError(t, run([]string{"lint", "--baseline", base, "--write-baseline", views}, &out))
	require.NoError(t, run([]string{"lint", "--baseline", base, views}, &out), "a known finding passes")

	// A line added above moves the known finding; it is still known.
	require.NoError(t, os.WriteFile(page, []byte("templ X() {\n\t<p></p>\n\t<table></table>\n\t<textarea></textarea>\n}\n"), 0o600))
	out.Reset()
	require.Error(t, run([]string{"lint", "--baseline", base, views}, &out))
	require.Contains(t, out.String(), "x.templ:4: raw <textarea>")
	require.NotContains(t, out.String(), "<table>")

	require.NoError(t, os.WriteFile(page, []byte("templ X() {}\n"), 0o600))
	out.Reset()
	require.NoError(t, run([]string{"lint", "--baseline", base, views}, &out))
	require.Contains(t, out.String(), "1 known findings are gone")
}
