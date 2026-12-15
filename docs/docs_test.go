package docs_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/infoma-tech/ruta/docs"
)

func exportedComponents(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("../*_templ.go")
	require.NoError(t, err)
	var out []string
	fset := token.NewFileSet()
	for _, f := range files {
		file, err := parser.ParseFile(fset, f, nil, 0)
		require.NoError(t, err)
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() || fn.Type.Results == nil {
				continue
			}
			if sel, ok := fn.Type.Results.List[0].Type.(*ast.SelectorExpr); ok && sel.Sel.Name == "Component" {
				out = append(out, fn.Name.Name)
			}
		}
	}
	return out
}

func TestEveryComponentIsDocumented(t *testing.T) {
	pages, err := docs.List(docs.Component, "en")
	require.NoError(t, err)
	covered := map[string]bool{}
	for _, p := range pages {
		for _, c := range p.Covers {
			covered[c] = true
		}
	}
	for _, c := range exportedComponents(t) {
		require.True(t, covered[c], "component %s has no docs page (add it to some page's covers)", c)
	}
}

func TestPagesParseInEveryLanguage(t *testing.T) {
	for _, lang := range docs.Languages() {
		for _, k := range []docs.Kind{docs.Component, docs.Guide} {
			pages, err := docs.List(k, lang)
			require.NoError(t, err)
			for _, p := range pages {
				require.NotEmpty(t, p.Summary, "%s/%s.%s", k, p.Slug, p.Lang)
				require.NotEmpty(t, p.Body, "%s/%s.%s", k, p.Slug, p.Lang)
			}
		}
	}
}

func TestTranslationsHaveOriginalsAndSameMetadata(t *testing.T) {
	for _, k := range []docs.Kind{docs.Component, docs.Guide} {
		err := fs.WalkDir(os.DirFS(string(k)), ".", func(name string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			parts := strings.Split(strings.TrimSuffix(name, ".md"), ".")
			if len(parts) == 1 {
				return nil
			}
			slug, lang := parts[0], parts[1]
			en, err := docs.Get(k, slug, "en")
			require.NoError(t, err, "translation %s/%s has no English original", k, name)
			tr, err := docs.Get(k, slug, lang)
			require.NoError(t, err)
			require.Equal(t, lang, tr.Lang)
			require.Equal(t, en.Category, tr.Category, "%s/%s: keep category", k, name)
			require.Equal(t, en.Covers, tr.Covers, "%s/%s: keep covers", k, name)
			return nil
		})
		require.NoError(t, err)
	}
}

func TestFallbackToEnglish(t *testing.T) {
	p, err := docs.Get(docs.Component, "badge", "xx")
	require.NoError(t, err)
	require.Equal(t, "en", p.Lang)
}

func TestFindByCoveredComponent(t *testing.T) {
	p, ok := docs.Find("MenuItem", "en")
	require.True(t, ok)
	require.Equal(t, "menu", p.Slug)
}
