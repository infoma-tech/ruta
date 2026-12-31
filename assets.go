package ruta

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

//go:embed assets
var assetsFS embed.FS

func (m CSSModule) path() string { return "css/" + string(m) + ".css" }

// CSSModules lists the stylesheet modules in bundle order. Each module
// declares its own cascade layer, so a page may also link any subset of them
// (always including "tokens") in any order: see HeadProps.CSSModules.
var CSSModules = []CSSModule{
	CSSTokens, CSSReset, CSSBase,
	CSSButton, CSSBadge, CSSFeedback, CSSSurface, CSSForm, CSSPicker, CSSOverlay, CSSNav, CSSTable, CSSPanels, CSSShell, CSSLayout, CSSList, CSSTree,
	CSSUtilities,
}

type asset struct {
	body    []byte
	version string
	ctype   string
}

var assets = buildAssets()

var jsImport = regexp.MustCompile(`from '\./([a-z-]+\.js)'`)

func buildAssets() map[string]asset {
	raw := map[string][]byte{}
	_ = fs.WalkDir(assetsFS, "assets", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := assetsFS.ReadFile(p)
		if err != nil {
			return err
		}
		raw[strings.TrimPrefix(p, "assets/")] = b
		return nil
	})

	out := map[string]asset{}
	add := func(name string, body []byte) {
		sum := sha256.Sum256(body)
		out[name] = asset{body: body, version: hex.EncodeToString(sum[:])[:12], ctype: mime.TypeByExtension(path.Ext(name))}
	}

	var bundle bytes.Buffer
	for _, m := range CSSModules {
		bundle.Write(raw[m.path()])
		bundle.WriteByte('\n')
	}
	add("ruta.css", bundle.Bytes())

	for name, body := range raw {
		if !strings.HasPrefix(name, "js/") {
			add(name, body)
		}
	}
	versionModules(raw, add, out)
	return out
}

// versionModules adds every js/ module with its relative imports pinned to
// the imported module's version (?v=…), so all modules can be cached as
// immutable. Versions depend on imports, so it repeats until they settle.
func versionModules(raw map[string][]byte, add func(string, []byte), out map[string]asset) {
	var names []string
	for name := range raw {
		if strings.HasPrefix(name, "js/") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for range len(names) + 1 {
		changed := false
		for _, name := range names {
			body := jsImport.ReplaceAllFunc(raw[name], func(m []byte) []byte {
				dep := "js/" + string(jsImport.FindSubmatch(m)[1])
				return []byte("from './" + path.Base(dep) + "?v=" + out[dep].version + "'")
			})
			before := out[name].version
			add(name, body)
			changed = changed || out[name].version != before
		}
		if !changed {
			return
		}
	}
}

// JSModules lists the runtime's module files, for modulepreload.
func JSModules() []string {
	var names []string
	for name := range assets {
		if strings.HasPrefix(name, "js/") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// AssetPrefix is the path the application mounts Assets() under. Change it
// before the first render if you mount it elsewhere.
var AssetPrefix = "/_ruta/"

// AssetURL returns the URL of a bundled file with a content version (?v=hash):
// the file can be cached forever, and new content gets a new URL. Names are
// "ruta.css", "css/<module>.css", "js/ruta.js", "js/<module>.js" and
// "datastar.js".
func AssetURL(name string) string {
	return AssetPrefix + name + "?v=" + assets[name].version
}

// Assets serves the stylesheets and scripts. Mount it with
// http.StripPrefix(ruta.AssetPrefix, ruta.Assets()). Requests with ?v= are
// cached as immutable; others revalidate with the ETag.
func Assets() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, ok := assets[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("ETag", `"`+a.version+`"`)
		h.Set("Content-Type", a.ctype)
		h.Set("X-Content-Type-Options", "nosniff")
		if r.URL.Query().Get("v") != "" {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(a.body))
	})
}

// ThemeInitJS is the inline <head> script that sets data-theme (light or
// dark) and data-brand before first paint, from the saved choice or else the
// system preference. ThemeInitCSPHash gives its hash for a CSP.
const ThemeInitJS = `{let t=null,b=null;try{t=localStorage.getItem('ruta-theme');b=localStorage.getItem('ruta-brand')}catch{}const r=document.documentElement;if(t!=='light'&&t!=='dark')t=null;r.dataset.themePref=t??'system';r.dataset.theme=t??(matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light');if(b)r.dataset.brand=b}`

// ThemeInitCSPHash returns the script-src source ('sha256-…') for ThemeInitJS.
func ThemeInitCSPHash() string {
	sum := sha256.Sum256([]byte(ThemeInitJS))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}
