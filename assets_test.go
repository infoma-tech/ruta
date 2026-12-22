package ruta_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/infoma-tech/ruta"
)

func get(t *testing.T, url string) (*http.Response, string) {
	t.Helper()
	srv := httptest.NewServer(http.StripPrefix(ruta.AssetPrefix, ruta.Assets()))
	t.Cleanup(srv.Close)
	res, err := http.Get(srv.URL + url)
	require.NoError(t, err)
	b, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	return res, string(b)
}

func TestBundleContainsEveryModuleOnce(t *testing.T) {
	res, body := get(t, ruta.AssetURL("ruta.css"))
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "public, max-age=31536000, immutable", res.Header.Get("Cache-Control"))
	for _, m := range ruta.CSSModules {
		require.Equal(t, 1, strings.Count(body, "/* ruta/"+string(m)+".css"), m)
	}
}

func TestEveryCSSModuleIsListedAndLayered(t *testing.T) {
	files, err := filepath.Glob("assets/css/*.css")
	require.NoError(t, err)
	require.Len(t, files, len(ruta.CSSModules), "a module on disk is missing from CSSModules")
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		require.Regexp(t, `@layer ruta\.`, string(b), f)
	}
}

func TestModuleImportsArePinned(t *testing.T) {
	_, body := get(t, ruta.AssetURL("js/ruta.js"))
	imports := regexp.MustCompile(`from '(\./[^']+)'`).FindAllStringSubmatch(body, -1)
	require.NotEmpty(t, imports)
	for _, m := range imports {
		require.Regexp(t, `\?v=[0-9a-f]{12}$`, m[1])
	}
}

func TestRuntimeAvoidsUnsafeSinks(t *testing.T) {
	files, err := filepath.Glob("assets/js/*.js")
	require.NoError(t, err)
	unsafe := regexp.MustCompile(`innerHTML|outerHTML|insertAdjacentHTML|document\.write|eval\(|new Function|setTimeout\(['"]`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		require.False(t, unsafe.Match(b), "%s uses an unsafe DOM or code sink", f)
	}
}

func TestUnknownAssetIs404(t *testing.T) {
	res, _ := get(t, "/../go.mod")
	require.Equal(t, http.StatusNotFound, res.StatusCode)
}

func TestThemeInitCSPHash(t *testing.T) {
	require.Regexp(t, `^'sha256-[A-Za-z0-9+/]{43}='$`, ruta.ThemeInitCSPHash())
}
