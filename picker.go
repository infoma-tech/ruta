package ruta

import (
	"strconv"

	"github.com/a-h/templ"
)

func optionLabel(options []Option, value string) string {
	for _, o := range options {
		if o.Value == value && value != "" {
			return o.Label
		}
	}
	return ""
}

func boolStr(b bool) string { return strconv.FormatBool(b) }

func comboboxAttrs(p ComboboxProps) templ.Attributes {
	a := templ.Attributes{}
	if p.SearchURL != "" {
		a["data-remote"] = true
	}
	if p.Bind != "" {
		// The signal may change from outside (a dialog opened for another
		// record): the field text follows it. $signal is read first so
		// Datastar tracks it.
		a["data-effect"] = "el.dispatchEvent(new CustomEvent('ruta-combobox-sync', {detail: $" + p.Bind + "}))"
	}
	return a
}

func comboboxInputAttrs(p ComboboxProps) templ.Attributes {
	a := templ.Attributes{}
	if p.SearchURL != "" {
		a["data-bind:"+p.SearchSignal] = true
		a["data-on:input__debounce.250ms"] = "@get(" + jsString(p.SearchURL) + ")"
	}
	return merge(a, p.Attrs)
}

func jsString(s string) string {
	q := strconv.Quote(s)
	out := make([]byte, 0, len(q))
	out = append(out, '\'')
	for i := 1; i < len(q)-1; i++ {
		if q[i] == '\'' {
			out = append(out, '\\')
		}
		out = append(out, q[i])
	}
	return string(append(out, '\''))
}

func countLabel(n int) string {
	if n > 99 {
		return "99+"
	}
	return strconv.Itoa(n)
}
