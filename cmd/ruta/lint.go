package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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
	baselinePath := fl.String("baseline", "", "file of known findings, counted per file and rule; only new ones fail")
	writeBaseline := fl.Bool("write-baseline", false, "record the current findings in --baseline and exit")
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
	if *baselinePath != "" {
		if *writeBaseline {
			return writeBaselineFile(*baselinePath, found)
		}
		known, err := readBaseline(*baselinePath)
		if err != nil {
			return err
		}
		var fixed int
		found, fixed = subtractBaseline(found, known)
		if fixed > 0 {
			fmt.Fprintf(out, "%d known findings are gone: run with --write-baseline to lock that in\n", fixed)
		}
	} else if *writeBaseline {
		return errors.New("--write-baseline needs --baseline")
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

// A baseline counts findings per file and rule, not per line, so editing
// above a known finding does not turn it into a new one. Lines are
// "count<TAB>file<TAB>rule", sorted.
type baselineKey struct{ file, msg string }

func readBaseline(path string) (map[baselineKey]int, error) {
	src, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[baselineKey]int{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read baseline: %w", err)
	}
	known := map[baselineKey]int{}
	for n, line := range strings.Split(strings.TrimSpace(string(src)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			return nil, fmt.Errorf("baseline %s:%d: want count, file and rule separated by tabs", path, n+1)
		}
		c, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("baseline %s:%d: count: %w", path, n+1, err)
		}
		known[baselineKey{filepath.ToSlash(parts[1]), parts[2]}] += c
	}
	return known, nil
}

func writeBaselineFile(path string, found []finding) error {
	counts := map[baselineKey]int{}
	for _, f := range found {
		counts[baselineKey{filepath.ToSlash(f.file), f.msg}]++
	}
	lines := make([]string, 0, len(counts))
	for k, c := range counts {
		lines = append(lines, fmt.Sprintf("%d\t%s\t%s", c, k.file, k.msg))
	}
	slices.SortFunc(lines, func(a, b string) int {
		return strings.Compare(a[strings.IndexByte(a, '\t'):], b[strings.IndexByte(b, '\t'):])
	})
	body := strings.Join(lines, "\n")
	if body != "" {
		body += "\n"
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return fmt.Errorf("write baseline: %w", err)
	}
	return nil
}

// subtractBaseline drops as many findings per file and rule as the baseline
// knows, and reports how many known ones no longer occur.
func subtractBaseline(found []finding, known map[baselineKey]int) (fresh []finding, fixed int) {
	left := map[baselineKey]int{}
	for k, c := range known {
		left[k] = c
	}
	for _, f := range found {
		k := baselineKey{filepath.ToSlash(f.file), f.msg}
		if left[k] > 0 {
			left[k]--
			continue
		}
		fresh = append(fresh, f)
	}
	for _, c := range left {
		fixed += c
	}
	return fresh, fixed
}
