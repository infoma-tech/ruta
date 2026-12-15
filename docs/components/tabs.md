---
title: Tabs
category: Navigation
covers: Tabs, Pagination
summary: Link-based tabs and view switches, and server-side pagination.
---
## Use

- `Tabs` switches between views of one page with links (`?tab=history`), so the state is in the URL and Back works. `Segmented` is a compact switch for 2–3 views of the same data (Accruals / Balances). `Count` shows a number next to the label.
- `Pagination` goes under a table: a range summary ("1–50 of 120", localized) and previous/next links. It renders nothing when everything fits.

## Don't

- Don't build tabs by hand in each page.
- Don't hide content that must be compared side by side behind tabs.

## Accessibility

The active tab has `aria-current="page"`; both components are `nav` landmarks with a localized name.

## Example

```templ
@ruta.Tabs(ruta.TabsProps{Label: "Ticket views", Items: []ruta.TabItem{
	{Label: "Board", Href: "?view=board", Active: vm.View == "board"},
	{Label: "List", Href: "?view=list", Active: vm.View == "list", Count: vm.Total},
}})
@ruta.Pagination(ruta.PaginationProps{Page: vm.Page, PageSize: 50, Total: vm.Total, PrevHref: vm.Prev, NextHref: vm.Next})
```
