package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type rule struct {
	re  *regexp.Regexp
	msg string
	// allow exempts lines that match it (hidden inputs carry form state).
	allow *regexp.Regexp
}

var rules = []rule{
	{regexp.MustCompile(`<dialog\b`), "raw <dialog>: use ruta.Dialog", nil},
	{regexp.MustCompile(`<select\b`), "raw <select>: use ruta.Select", nil},
	{regexp.MustCompile(`<textarea\b`), "raw <textarea>: use ruta.TextArea", nil},
	{regexp.MustCompile(`<input\b`), "raw <input>: use ruta.Input, Checkbox or Switch", regexp.MustCompile(`<input\b[^>]*type="hidden"`)},
	{regexp.MustCompile(`<table\b`), "raw <table>: wrap it in ruta.Table", nil},
	{regexp.MustCompile(`window\.confirm|\bconfirm\(`), "native confirm: use ruta.ConfirmButton", nil},
}

var inlineStyle = regexp.MustCompile(`\sstyle=`)

type finding struct {
	file string
	line int
	msg  string
}

func runLint(args []string, out io.Writer) error {
	fl := flag.NewFlagSet("lint", flag.ContinueOnError)
	maxStyle := fl.Int("max-style", 0, "allowed number of inline style= attributes (ratchet it down over time)")
	if err := fl.Parse(reorder(args)); err != nil {
		return err
	}
	dirs := fl.Args()
	if len(dirs) == 0 {
		dirs = []string{"."}
	}
	var found []finding
	var styles []finding
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".templ") {
				return err
			}
			f, s, err := lintFile(p)
			found = append(found, f...)
			styles = append(styles, s...)
			return err
		})
		if err != nil {
			return fmt.Errorf("lint %s: %w", dir, err)
		}
	}
	pr := &printer{w: out}
	for _, f := range found {
		pr.f("%s:%d: %s\n", f.file, f.line, f.msg)
	}
	if len(styles) > *maxStyle {
		for _, f := range styles {
			pr.f("%s:%d: %s\n", f.file, f.line, f.msg)
		}
		pr.f("%d inline style attributes, limit %d\n", len(styles), *maxStyle)
	}
	if pr.err != nil {
		return fmt.Errorf("write report: %w", pr.err)
	}
	if len(found) > 0 || len(styles) > *maxStyle {
		return fmt.Errorf("%d findings", len(found)+max(0, len(styles)-*maxStyle))
	}
	return nil
}

func lintFile(path string) (found, styles []finding, err error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	sc := bufio.NewScanner(bytes.NewReader(src))
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if strings.Contains(line, "ruta:ignore") {
			continue
		}
		for _, r := range rules {
			if r.re.MatchString(line) && (r.allow == nil || !r.allow.MatchString(line)) {
				found = append(found, finding{path, n, r.msg})
			}
		}
		if inlineStyle.MatchString(line) {
			styles = append(styles, finding{path, n, "inline style: use a component, a layout primitive or a utility class"})
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	return found, styles, nil
}
