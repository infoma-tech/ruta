---
title: FilterBar
category: Forms
covers: FilterBar
summary: Search and filters above a list, with the state in the URL.
---
## Use

Above every list that can be searched or filtered, outside its card. It is a GET form: ruta.js submits it as the user types (debounced) or changes a control, and puts focus back in the field after the reload. Filters therefore live in the URL: reload, Back and shared links keep them, and without script Enter still works.

Children are fields: `Input` with `Type: "search"` and `LabelHidden`, `Select`, `Checkbox`. `Summary` shows a short result line ("41 accounts · 35 in debt"); `ResetHref` shows a reset link while a filter is active.

## Don't

- Don't filter with Datastar requests that the URL does not reflect.
- Don't show summary figures as big KPI tiles above a list; one line of text is enough.

## Example

```templ
@ruta.FilterBar(ruta.FilterBarProps{Action: "/tickets", Label: "Filter tickets",
	ResetHref: vm.ResetHref, ResetLabel: "Reset", Summary: vm.Summary}) {
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "q", Label: "Search", LabelHidden: true},
		Type: "search", Value: vm.Q, Placeholder: "Title or address"})
	@ruta.Select(ruta.SelectProps{FieldProps: ruta.FieldProps{Name: "status", Label: "Status", LabelHidden: true},
		Placeholder: "Any status", Options: vm.Statuses, Value: vm.Status})
}
```
