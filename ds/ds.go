// Package ds provides typed helpers for Datastar v1 attributes in templ.
//
// Each function returns templ.Attributes that you can spread on an element
// ({ ds.On(ds.Click, "$open=true")... }) or pass in the Attrs of a ruta
// component. Merge combines several sets.
package ds

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

// Merge combines attribute sets; later sets override earlier ones.
func Merge(sets ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, s := range sets {
		for k, v := range s {
			out[k] = v
		}
	}
	return out
}

// Signals declares signals with initial values (data-signals as JSON).
func Signals(values map[string]any) templ.Attributes {
	b, err := json.Marshal(values)
	if err != nil {
		panic("ds.Signals: " + err.Error())
	}
	return templ.Attributes{"data-signals": string(b)}
}

// Signal declares one signal whose initial value is an expression.
func Signal(name, expr string) templ.Attributes {
	return templ.Attributes{"data-signals:" + name: expr}
}

// Event is a DOM event name for On. Use the constants, or convert a custom
// event name: ds.Event("my-event").
type Event string

// Common DOM events.
const (
	Click   Event = "click"
	Input   Event = "input"
	Change  Event = "change"
	Submit  Event = "submit"
	Keydown Event = "keydown"
	Focus   Event = "focus"
	Blur    Event = "blur"
)

// Modifier changes how On listens; see the Datastar data-on reference.
type Modifier string

// Modifiers without arguments.
const (
	Prevent Modifier = "prevent"
	Stop    Modifier = "stop"
	Once    Modifier = "once"
	Passive Modifier = "passive"
	Capture Modifier = "capture"
	Outside Modifier = "outside"
	Window  Modifier = "window"
)

// Debounce waits until events stop for d before running.
func Debounce(d time.Duration) Modifier { return Modifier("debounce." + ms(d)) }

// Throttle runs at most once per d.
func Throttle(d time.Duration) Modifier { return Modifier("throttle." + ms(d)) }

// Delay runs d after the event.
func Delay(d time.Duration) Modifier { return Modifier("delay." + ms(d)) }

func ms(d time.Duration) string { return strconv.FormatInt(d.Milliseconds(), 10) + "ms" }

// On runs expr on event.
func On(event Event, expr string, modifiers ...Modifier) templ.Attributes {
	key := "data-on:" + string(event)
	for _, m := range modifiers {
		key += "__" + string(m)
	}
	return templ.Attributes{key: expr}
}

// Bind two-way binds a form control's value to a signal.
func Bind(signal string) templ.Attributes {
	return templ.Attributes{"data-bind:" + signal: true}
}

// Show displays the element while expr is truthy.
func Show(expr string) templ.Attributes { return templ.Attributes{"data-show": expr} }

// Text sets the element's text from expr.
func Text(expr string) templ.Attributes { return templ.Attributes{"data-text": expr} }

// Class adds class name while expr is truthy.
func Class(name, expr string) templ.Attributes {
	return templ.Attributes{"data-class:" + name: expr}
}

// Attr sets attribute name to the value of expr.
func Attr(name, expr string) templ.Attributes {
	return templ.Attributes{"data-attr:" + name: expr}
}

// Effect reruns expr whenever a signal it reads changes.
func Effect(expr string) templ.Attributes { return templ.Attributes{"data-effect": expr} }

// Indicator sets signal to true while a request from this element runs.
func Indicator(signal string) templ.Attributes {
	return templ.Attributes{"data-indicator:" + signal: true}
}

// Init runs expr when the element enters the page.
func Init(expr string) templ.Attributes { return templ.Attributes{"data-init": expr} }

// Get returns an @get action expression for url.
func Get(url string) string { return "@get(" + quote(url) + ")" }

// Post returns an @post action expression for url.
func Post(url string) string { return "@post(" + quote(url) + ")" }

// Set returns an assignment expression: Set("open", "true") is "$open=true".
func Set(signal, expr string) string { return "$" + signal + "=" + expr }

// Toggle returns an expression that flips a boolean signal.
func Toggle(signal string) string { return "$" + signal + "=!$" + signal }

func quote(s string) string {
	q := strconv.Quote(s)
	return "'" + strings.ReplaceAll(q[1:len(q)-1], "'", `\'`) + "'"
}
