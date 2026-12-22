// Command ruta prints the ruta documentation and checks templates for markup
// that bypasses the design system.
//
//	ruta docs [--lang uk]            list pages
//	ruta docs <name> [--lang uk]     print one page (component, alias or guide)
//	ruta lint [--max-style N] [--baseline F [--write-baseline]] <dir>  report raw markup in .templ files
//	ruta icons                       list icon names
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/infoma-tech/ruta"
	"github.com/infoma-tech/ruta/docs"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ruta:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ruta docs|lint|icons")
	}
	switch args[0] {
	case "docs":
		return runDocs(args[1:], out)
	case "lint":
		return runLint(args[1:], out)
	case "icons":
		pr := &printer{w: out}
		for _, n := range ruta.IconNames {
			pr.f("%s\n", n)
		}
		return pr.err
	default:
		return fmt.Errorf("unknown command %q: want docs, lint or icons", args[0])
	}
}

func runDocs(args []string, out io.Writer) error {
	fl := flag.NewFlagSet("docs", flag.ContinueOnError)
	lang := fl.String("lang", "en", "language of the pages ("+strings.Join(docs.Languages(), ", ")+")")
	if err := fl.Parse(reorder(args)); err != nil {
		return err
	}
	if fl.NArg() == 0 {
		return listDocs(out, *lang)
	}
	p, ok := docs.Find(fl.Arg(0), *lang)
	if !ok {
		return fmt.Errorf("no page for %q; run `ruta docs` for the list", fl.Arg(0))
	}
	pr := &printer{w: out}
	pr.f("# %s\n\n%s\n\n", p.Title, p.Summary)
	if p.Lang != *lang {
		pr.f("(no %q translation; showing %q)\n\n", *lang, p.Lang)
	}
	pr.f("%s", p.Body)
	if p.Kind == docs.Component {
		pr.f("\nProperties: go doc github.com/infoma-tech/ruta.%sProps\n", p.Covers[0])
	}
	return pr.err
}

func listDocs(out io.Writer, lang string) error {
	pr := &printer{w: out}
	for _, k := range []docs.Kind{docs.Guide, docs.Component} {
		pages, err := docs.List(k, lang)
		if err != nil {
			return err
		}
		pr.f("%s:\n", k)
		for _, p := range pages {
			pr.f("  %-18s %s\n", p.Slug, p.Summary)
		}
	}
	return pr.err
}

// printer writes formatted output and keeps the first write error.
type printer struct {
	w   io.Writer
	err error
}

func (p *printer) f(format string, args ...any) {
	if p.err == nil {
		_, p.err = fmt.Fprintf(p.w, format, args...)
	}
}

// reorder moves flags in front of positional arguments, so both
// `docs button --lang uk` and `docs --lang uk button` work.
func reorder(args []string) []string {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-") {
			flags = append(flags, args[i])
			if !strings.Contains(args[i], "=") && i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		rest = append(rest, args[i])
	}
	return append(flags, rest...)
}
