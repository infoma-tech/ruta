---
title: Datastar
category: Guide
summary: How ruta components work with Datastar signals and actions.
---
## Attributes

Every component has `Attrs templ.Attributes` that land on its root element (for fields: on the control). Package `ds` builds Datastar v1 attributes with the right names:

```go
ds.Signals(map[string]any{"editOpen": false, "name": ""})
ds.On(ds.Click, ds.Set("editOpen", "true"))
ds.On(ds.Input, ds.Get("/search"), ds.Debounce(300*time.Millisecond))
ds.Bind("name")      // or Bind: "name" on fields
ds.Show("$count > 0")
ds.Indicator("saving")
ds.Merge(a, b)       // combine sets
```

## Patterns

- **Open a dialog from a signal.** `Dialog{Signal: "editOpen"}`. The dialog reads the signal in a self-contained expression, so it works whatever order scripts load in, and closing it by Esc or outside click resets the signal.
- **Busy buttons.** `Button{Busy: "saving"}` with `ds.Indicator("saving")` on the element that starts the request.
- **Two-way binding.** `Bind` on `Input`, `TextArea`, `Select`, `Checkbox`, `Switch` replaces `Value`.
- **Server-sent fragments.** Toasts and route dialogs patched in by Datastar initialise themselves: ruta.js watches the DOM.

## When not to use signals

- Filters and tabs: use `FilterBar` and `Tabs`, so the state is in the URL.
- Dropdowns: `Menu` uses popover; no `data-show` with click-outside handlers.
- Saving data: POST a form and redirect with a toast. Use `@post` when the page must not reload.
