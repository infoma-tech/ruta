// Package ruta is a design system for server-rendered Go applications built
// with templ and Datastar.
//
// Every component takes a single Props struct whose zero value renders the
// default look. Content goes in as children; extra slots are fields of type
// templ.Component. Arbitrary attributes (Datastar data-*, id, aria-*) go in
// Attrs and land on the root element.
//
// Properties that accessibility depends on (the label of an icon-only button,
// the verb of a confirmation) are checked at render time: the component
// returns an error instead of quietly rendering inaccessible markup.
//
// Text the components add themselves comes from the Locale in the request
// context (see WithLocale).
package ruta

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// Tone is the semantic role of a color. Color always means a role; the system
// has no decorative color.
type Tone string

// Tones. Neutral is the default (no color); Brand marks the brand and the
// primary action.
const (
	Neutral Tone = ""
	Brand   Tone = "brand"
	Info    Tone = "info"
	Success Tone = "success"
	Warning Tone = "warning"
	Danger  Tone = "danger"
)

// Size is the size of a control. The zero value is Medium.
type Size string

// Control sizes; heights come from the --r-control-h-* tokens.
const (
	Medium Size = ""
	Small  Size = "sm"
	Large  Size = "lg"
)

// InputType is the type of an Input. The zero value is InputText.
type InputType string

// Input types. Pair them with Autocomplete and Inputmode so phones show the
// right keyboard and browsers can fill the field.
const (
	InputText          InputType = ""
	InputEmail         InputType = "email"
	InputTel           InputType = "tel"
	InputNumber        InputType = "number"
	InputPassword      InputType = "password"
	InputSearch        InputType = "search"
	InputDate          InputType = "date"
	InputDateTimeLocal InputType = "datetime-local"
	InputTime          InputType = "time"
	InputURL           InputType = "url"
)

// ButtonType is the type of a button element. The zero value is
// ButtonDefault: a plain button that never submits a form by accident.
type ButtonType string

// Button types.
const (
	ButtonDefault ButtonType = ""
	ButtonSubmit  ButtonType = "submit"
	ButtonReset   ButtonType = "reset"
)

func (t ButtonType) attr() string { return string(or(t, "button")) }

func cls(base string, mods ...string) string {
	var b strings.Builder
	b.WriteString(base)
	for _, m := range mods {
		if m != "" {
			b.WriteByte(' ')
			b.WriteString(m)
		}
	}
	return b.String()
}

func mod(prefix string, v string) string {
	if v == "" {
		return ""
	}
	return prefix + v
}

func when(cond bool, c string) string {
	if cond {
		return c
	}
	return ""
}

func or[T ~string](v, fallback T) T {
	if v == "" {
		return fallback
	}
	return v
}

// ErrMissingProp is returned when a component renders without a property it
// cannot be accessible without.
type ErrMissingProp struct {
	Component string
	Prop      string
	Reason    string
}

func (e ErrMissingProp) Error() string {
	return fmt.Sprintf("ruta.%s: %s is required: %s", e.Component, e.Prop, e.Reason)
}

func missing(component, prop, reason string) templ.Component {
	return templ.ComponentFunc(func(context.Context, io.Writer) error {
		return ErrMissingProp{Component: component, Prop: prop, Reason: reason}
	})
}

func hasSlot(c templ.Component) bool { return c != nil }

// child is a group entry: the group's indent marks it, so it carries no icon.
func (n NavItem) child() NavItem {
	n.Icon = ""
	return n
}

func anyActive(items []NavItem) bool {
	for _, it := range items {
		if it.Active {
			return true
		}
	}
	return false
}

func headingLevel(l int) int {
	if l < 1 || l > 4 {
		return 2
	}
	return l
}

func stepNum(i int) string { return strconv.Itoa(i + 1) }

func rows(n int) string {
	if n <= 0 {
		n = 4
	}
	return strconv.Itoa(n)
}

func gap(n int) string {
	if n < 1 || n > 8 {
		return ""
	}
	return strconv.Itoa(n)
}

func pageRange(loc Locale, page, total, size int) string {
	from := (page-1)*size + 1
	to := min(page*size, total)
	return loc.PageRange(from, to, total)
}

func merge(sets ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, s := range sets {
		for k, v := range s {
			out[k] = v
		}
	}
	return out
}

func dialogAttrs(p DialogProps) templ.Attributes {
	a := templ.Attributes{}
	if p.Signal != "" {
		a = DialogSync(p.Signal)
	}
	if p.CloseHref != "" {
		a["data-ruta-autoshow"] = true
		a["data-ruta-close-href"] = p.CloseHref
	}
	return merge(a, p.Attrs)
}

func confirmTone(v Variant) string {
	if v == Destructive || v == DangerQuiet {
		return "danger"
	}
	return ""
}
