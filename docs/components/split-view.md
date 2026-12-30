---
title: Split view
category: Layout
covers: SplitView, PaneHead
summary: A list and the open item side by side, one pane at a time on narrow screens.
---
## Use

- `SplitView` for work that moves through a list one record at a time: messages, requests, residents. The list is children; `Detail` is the open record. Each pane scrolls on its own.
- Where both do not fit, only one shows: the record when it is open, else the list. The width of the split view decides, not of the window.
- As the only child of `AppShell` it fills the space under the top bar. Anywhere else it is a bordered box; `--r-split-height` sets its height. `--r-split-list-width` sets the width of the list.
- `PaneHead` is the bar that stays at the top of a pane: a `Title`, actions as children and `Selection`, the actions for ticked rows of a `List`. They show while a row is ticked, so the head and the list go in one `<form>`.

## Do

- Give every record a URL and render the page with it open: links, Back and reload then work without script.
- Put a link back to the list first in the head of the detail pane. On a phone it is the only way back.
- Give each pane an id made of what it shows (`ListAttrs`, `DetailAttrs`). Datastar then keeps the scroll position of the list and opens the next record at its top.
- Fill `Empty` with an `EmptyState` that says nothing is open.

## Don't

- Don't use it when people compare records by columns; use `Table`.
- Don't nest split views.

## Accessibility

Both panes are named regions: `ListLabel` is required, and `DetailLabel` too when `Detail` is set. The detail pane takes focus, so the keyboard can scroll it. On a narrow screen the hidden pane also takes its headings away: check that the visible one has the `h1`.

## Example

```templ
@ruta.SplitView(ruta.SplitViewProps{
	ListLabel: "Requests", ListAttrs: templ.Attributes{"id": "requests"},
	Detail: request(vm.Open), DetailLabel: "Request", DetailAttrs: templ.Attributes{"id": "request-" + vm.Open.ID},
}) {
	<form method="post" action="/requests">
		@ruta.PaneHead(ruta.PaneHeadProps{Title: "Requests", Selection: archiveSelected()})
		@ruta.List(ruta.ListProps{}) {
			for _, r := range vm.Requests {
				@ruta.ListRow(row(r))
			}
		}
	</form>
}
```
