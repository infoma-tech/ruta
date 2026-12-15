// Package docs holds the ruta usage documentation for people and agents:
// one page per component group and a few guides, in English with optional
// translations.
//
// A page is a markdown file with a small front matter block. The English
// file, <slug>.md, is canonical; a translation sits next to it as
// <slug>.<lang>.md. Lookups fall back to English when a translation is
// missing, and Page.Lang says which language was returned. Property
// reference stays in godoc, so pages never repeat it.
package docs

import (
	"bufio"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

//go:embed components/*.md guides/*.md
var files embed.FS

// Kind separates component pages from guides.
type Kind string

// Page kinds.
const (
	Component Kind = "components"
	Guide     Kind = "guides"
)

// Page is one documentation page in one language.
type Page struct {
	Kind Kind
	// Slug is the file name without language and extension ("button").
	Slug string
	// Lang is the language of this text ("en", "uk").
	Lang  string
	Title string
	// Category groups component pages in listings.
	Category string
	Summary  string
	// Covers lists the exported components a component page documents.
	Covers []string
	// Body is the markdown after the front matter.
	Body string
}

// Languages lists every language that has at least one page, English first.
func Languages() []string {
	seen := map[string]bool{"en": true}
	out := []string{"en"}
	for _, k := range []Kind{Component, Guide} {
		entries, _ := fs.ReadDir(files, string(k))
		for _, e := range entries {
			_, lang := splitName(e.Name())
			if !seen[lang] {
				seen[lang] = true
				out = append(out, lang)
			}
		}
	}
	return out
}

// List returns every page of kind in lang, falling back to English per page,
// sorted by category and title.
func List(kind Kind, lang string) ([]Page, error) {
	entries, err := fs.ReadDir(files, string(kind))
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", kind, err)
	}
	var pages []Page
	for _, e := range entries {
		slug, l := splitName(e.Name())
		if l != "en" {
			continue
		}
		p, err := Get(kind, slug, lang)
		if err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	slices.SortFunc(pages, func(a, b Page) int {
		if c := strings.Compare(a.Category, b.Category); c != 0 {
			return c
		}
		return strings.Compare(a.Title, b.Title)
	})
	return pages, nil
}

// Get returns one page in lang, or in English when there is no translation.
func Get(kind Kind, slug, lang string) (Page, error) {
	if lang != "" && lang != "en" {
		if p, err := read(kind, slug, lang); err == nil {
			return p, nil
		}
	}
	return read(kind, slug, "en")
}

// Find looks a page up by slug, title or covered component name, case
// insensitive, across both kinds.
func Find(name, lang string) (Page, bool) {
	name = strings.ToLower(name)
	for _, k := range []Kind{Component, Guide} {
		pages, err := List(k, "en")
		if err != nil {
			continue
		}
		for _, p := range pages {
			match := p.Slug == name || strings.ToLower(p.Title) == name
			for _, c := range p.Covers {
				match = match || strings.ToLower(c) == name
			}
			if match {
				out, err := Get(k, p.Slug, lang)
				return out, err == nil
			}
		}
	}
	return Page{}, false
}

func read(kind Kind, slug, lang string) (Page, error) {
	name := slug + ".md"
	if lang != "en" {
		name = slug + "." + lang + ".md"
	}
	b, err := files.ReadFile(path.Join(string(kind), name))
	if err != nil {
		return Page{}, fmt.Errorf("read %s/%s: %w", kind, name, err)
	}
	p, err := parse(string(b))
	if err != nil {
		return Page{}, fmt.Errorf("parse %s/%s: %w", kind, name, err)
	}
	p.Kind, p.Slug, p.Lang = kind, slug, lang
	return p, nil
}

func splitName(file string) (slug, lang string) {
	base := strings.TrimSuffix(file, ".md")
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		return base[:i], base[i+1:]
	}
	return base, "en"
}

func parse(src string) (Page, error) {
	rest, ok := strings.CutPrefix(src, "---\n")
	if !ok {
		return Page{}, fmt.Errorf("missing front matter")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return Page{}, fmt.Errorf("unterminated front matter")
	}
	var p Page
	sc := bufio.NewScanner(strings.NewReader(head))
	for sc.Scan() {
		key, val, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		val = strings.TrimSpace(val)
		switch strings.TrimSpace(key) {
		case "title":
			p.Title = val
		case "category":
			p.Category = val
		case "summary":
			p.Summary = val
		case "covers":
			for c := range strings.SplitSeq(val, ",") {
				if c = strings.TrimSpace(c); c != "" {
					p.Covers = append(p.Covers, c)
				}
			}
		}
	}
	if p.Title == "" {
		return Page{}, fmt.Errorf("front matter has no title")
	}
	p.Body = strings.TrimLeft(body, "\n")
	return p, nil
}
