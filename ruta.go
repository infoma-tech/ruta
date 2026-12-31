// Package ruta is a design system for server-rendered Go applications built
// with templ and Datastar.
//
// Every component takes a single Props struct whose zero value renders the
// default look. Content goes in as children; extra slots are fields of type
// templ.Component. Arbitrary attributes (Datastar data-*, id, aria-*) go in
// Attrs and land on the root element. A class in Attrs is added to the
// component's own classes.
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
	// InputMonth picks a year and month ("2026-12"): billing periods.
	InputMonth InputType = "month"
	// InputColor is a native color picker shown as a swatch; Value is a
	// hex color ("#2563eb").
	InputColor InputType = "color"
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

// Autocomplete is an autocomplete token for Input: it tells browsers and
// password managers what a field holds.
type Autocomplete string

// Autocomplete tokens.
const (
	AutocompleteDefault         Autocomplete = ""
	AutocompleteOff             Autocomplete = "off"
	AutocompleteOn              Autocomplete = "on"
	AutocompleteName            Autocomplete = "name"
	AutocompleteGivenName       Autocomplete = "given-name"
	AutocompleteFamilyName      Autocomplete = "family-name"
	AutocompleteEmail           Autocomplete = "email"
	AutocompleteUsername        Autocomplete = "username"
	AutocompleteCurrentPassword Autocomplete = "current-password"
	AutocompleteNewPassword     Autocomplete = "new-password"
	AutocompleteOneTimeCode     Autocomplete = "one-time-code"
	AutocompleteTel             Autocomplete = "tel"
	AutocompleteTelNational     Autocomplete = "tel-national"
	AutocompleteStreetAddress   Autocomplete = "street-address"
	AutocompletePostalCode      Autocomplete = "postal-code"
	AutocompleteCountryName     Autocomplete = "country-name"
	AutocompleteOrganization    Autocomplete = "organization"
	AutocompleteURL             Autocomplete = "url"
	AutocompleteBirthday        Autocomplete = "bday"
)

// Inputmode picks the on-screen keyboard for an Input.
type Inputmode string

// Input modes.
const (
	InputmodeDefault Inputmode = ""
	InputmodeNone    Inputmode = "none"
	InputmodeText    Inputmode = "text"
	InputmodeDecimal Inputmode = "decimal"
	InputmodeNumeric Inputmode = "numeric"
	InputmodeTel     Inputmode = "tel"
	InputmodeSearch  Inputmode = "search"
	InputmodeEmail   Inputmode = "email"
	InputmodeURL     Inputmode = "url"
)

// Align places items on the cross axis of Stack and Cluster. The zero
// value stretches them.
type Align string

// Cross-axis alignments.
const (
	AlignStretch  Align = ""
	AlignStart    Align = "start"
	AlignCenter   Align = "center"
	AlignEnd      Align = "end"
	AlignBaseline Align = "baseline"
)

// Justify places items on the main axis of Cluster. The zero value packs
// them at the start.
type Justify string

// Main-axis distributions.
const (
	JustifyStart   Justify = ""
	JustifyBetween Justify = "between"
	JustifyEnd     Justify = "end"
)

// CSSModule names a stylesheet module; see CSSModules and HeadProps.CSSModules.
type CSSModule string

// Stylesheet modules.
const (
	CSSTokens    CSSModule = "tokens"
	CSSReset     CSSModule = "reset"
	CSSBase      CSSModule = "base"
	CSSButton    CSSModule = "button"
	CSSBadge     CSSModule = "badge"
	CSSFeedback  CSSModule = "feedback"
	CSSSurface   CSSModule = "surface"
	CSSForm      CSSModule = "form"
	CSSPicker    CSSModule = "picker"
	CSSOverlay   CSSModule = "overlay"
	CSSNav       CSSModule = "nav"
	CSSTable     CSSModule = "table"
	CSSPanels    CSSModule = "panels"
	CSSList      CSSModule = "list"
	CSSTree      CSSModule = "tree"
	CSSShell     CSSModule = "shell"
	CSSLayout    CSSModule = "layout"
	CSSUtilities CSSModule = "utilities"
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

func attrClass(a templ.Attributes) string {
	c, _ := a["class"].(string)
	return c
}

func withoutClass(a templ.Attributes) templ.Attributes {
	if _, ok := a["class"].(string); !ok {
		return a
	}
	out := make(templ.Attributes, len(a)-1)
	for k, v := range a {
		if k != "class" {
			out[k] = v
		}
	}
	return out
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

// Confirm is a question asked in the shared confirmation dialog before an
// action: a form submit (FormAttrs) or turning a Switch or Checkbox off
// (OffAttrs). For a single button use ConfirmButton. The page needs a
// ConfirmHost; AppShell renders one.
type Confirm struct {
	// Question names the action and its object. Required.
	Question string
	// ConfirmLabel repeats the verb of the question ("Delete"). Required.
	ConfirmLabel string
	// CancelLabel defaults to the locale's Cancel.
	CancelLabel string
	// Tone Danger paints the confirm button as destructive.
	Tone Tone
}

// FormAttrs are spread on a <form>: it asks before it submits, whichever
// button or key sends it.
func (c Confirm) FormAttrs() templ.Attributes { return c.attrs("data-ruta-confirm") }

// OffAttrs go in the Attrs of a Switch or Checkbox: turning it off asks
// first; on Cancel it stays on.
func (c Confirm) OffAttrs() templ.Attributes { return c.attrs("data-ruta-confirm-off") }

func (c Confirm) attrs(key string) templ.Attributes {
	a := templ.Attributes{key: c.Question, key + "-label": c.ConfirmLabel}
	if c.CancelLabel != "" {
		a[key+"-cancel"] = c.CancelLabel
	}
	if c.Tone == Danger {
		a[key+"-tone"] = "danger"
	}
	return a
}
