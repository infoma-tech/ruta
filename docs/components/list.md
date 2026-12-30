---
title: List
category: Content
covers: List, ListRow
summary: Rows that open a record, with unread and current states and checkboxes.
---
## Use

- `List` of `ListRow`s for records people open one by one. Usually it is the list of a `SplitView`; it also works alone in a flush `Card`.
- The whole row is one link. `Title` says who or what it is about, `Subtitle` and `Text` add a line each, `Time` and `Marks` go to the end.
- `Unread` marks a record with news, `Current` the one that is open.
- `Select` with a `Name` puts a checkbox before the link. Actions for the ticked rows go in `Selection` of `PaneHead`.

## Do

- Format `Time` for people, short ("14:05", "Dec 12"), and pass the exact moment in `DateTime`.
- Render an `EmptyState` in place of a list without rows.

## Don't

- Don't use it for records people compare by columns; use `Table`.
- Don't put buttons in `Marks`: they would sit inside the link.

## Accessibility

A row without `Href` or `Title` does not render. Unread rows say so to screen readers in the language of the locale, and the open one has `aria-current`. Icons in `Marks` are silent: add the meaning in `.r-sr-only`. The label of `Select` is hidden from view and has to name the record ("Select Water bill").

## Example

```templ
@ruta.List(ruta.ListProps{Label: "Requests"}) {
	for _, r := range vm.Requests {
		@ruta.ListRow(ruta.ListRowProps{
			Href: r.URL, Title: r.From, Subtitle: r.Subject, Text: r.Preview, Time: r.Time, DateTime: r.ISOTime,
			Unread: r.Unread, Current: r.ID == vm.OpenID,
			Select: ruta.CheckProps{Name: "request", ID: "pick-" + r.ID, Value: r.ID, Label: "Select " + r.Subject},
		})
	}
}
```
