---
title: App controls
category: Layout
covers: Hint, Stat, StatGroup, NotificationsMenu, NotificationCount, NotificationList, CommandPalette, CommandTrigger, SectionLayout
summary: Small building blocks for the application frame: dismissible hints, KPI figures, the notifications popover, the command palette and section navigation.
---
## Use

- `Hint` is an explanation worth reading once: how a page works, what a term means. It starts open; "Got it, hide" collapses it and remembers that in `localStorage`, while the title stays so it can be opened again. Use `Dismissed` when the application tracks dismissal on the server. Not for current state or errors: use `Callout`.
- `Stat` shows one key figure with its label; `StatGroup` lays several out in one bordered row, two columns on phones. The label says what the number is; use `Hint` for context ("35 accounts", "for December") and `Tone` only for a state (Danger for debt). `Href` makes the whole figure a link to the details behind it.
- `NotificationsMenu` is the bell in the top bar with an unread count and a popover panel of recent notifications. `NotificationCount` and `NotificationList` render the two parts a server patches live (SSE). `Actions` renders in the panel header (for example "Mark all as read"). Patch the list with `NotificationList` and the same props as the menu. With `OpenAction`, opening a notification POSTs its `id` and `href` to that URL, so the server marks it read and redirects; without it, items are plain links.
- `CommandPalette` is a search dialog over pages and actions, opened with Ctrl+K or ⌘K anywhere, or with `CommandTrigger` in the top bar. Typing filters, arrow keys move, Enter runs. A command with `Href` navigates; without it, `Attrs` (such as `data-on:click`) run the action. Before navigating, the palette dispatches the cancelable `ruta:navigate` event (`detail.url`): an app that swaps pages itself calls `preventDefault()` and loads the page its own way. `CommandTrigger` shows ⌘K on Apple devices and Ctrl K elsewhere.
- `SectionLayout` splits a section with several subpages (settings, a profile) into a side navigation and the content. On narrow screens the navigation becomes a scrolling row above the content.

## Do

- Give `Hint` a stable `Key` and a short `Title`; keep the body to a few lines.
- Use `StatGroup` for a row of figures, keep labels short and put context in `Hint`.
- Put `NotificationsMenu` in the top bar and patch the count and list over SSE; add an action for "Mark all as read" when the panel can grow.
- Keep command groups small, add keywords for synonyms, and give commands that change state a clear label.

## Don't

- Don't use `Hint` for errors or current state; use `Callout` or `Stat`.
- Don't put a command-palette action that changes global state without a confirmation or a clear result.
- Don't render `NotificationList` with ids that do not match the `NotificationsMenu` panel; the ids must agree.

## Accessibility

- `Hint` uses `details`/`summary`, so it is keyboard-operable and announces expansion; the hide control is a real button.
- `Stat` is text, not a colour-only signal: the label and hint carry the meaning, `Tone` adds a semantic tone.
- `NotificationsMenu` uses a button whose `aria-label` includes the unread count and a popover list; `NotificationList` items are links when they have `Href`, or submit buttons with `OpenAction`.
- `CommandPalette` is a native `dialog` with a combobox input, `role="listbox"`/`option`, arrow keys and Esc; `CommandTrigger` has a visible label and a keyboard hint.
- `SectionLayout` uses a `nav` with an accessible label and `aria-current="page"` for the active item.

## Example

```templ
@ruta.Hint(ruta.HintProps{Key: "invoices-definitions", Title: "How invoices are calculated"}) {
	<p>Invoices use the readings approved for the period, not the ones still pending.</p>
}

@ruta.StatGroup() {
	@ruta.Stat(ruta.StatProps{Label: "Accounts", Value: "128", Hint: "active"})
	@ruta.Stat(ruta.StatProps{Label: "Debt", Value: "1 200", Hint: "UAH", Tone: ruta.Danger, Href: "/finance/debt"})
}

@ruta.NotificationsMenu(ruta.NotificationsMenuProps{Unread: 2, Items: []ruta.Notification{
	{Title: "Reading approved", Message: "October readings for Building A", Time: "5 min ago", Href: "/meters/10", Unread: true},
}}) {
	// Actions slot, e.g. a "Mark all as read" button.
}

@ruta.CommandPalette(ruta.CommandPaletteProps{Groups: []ruta.CommandGroup{
	{Title: "Pages", Items: []ruta.Command{{Label: "Residents", Href: "/residents", Icon: ruta.IconUsers}}},
	{Title: "Actions", Items: []ruta.Command{{Label: "New tariff", Icon: ruta.IconPlus, Attrs: templ.Attributes{"data-on:click": "openTariffForm()"}}}},
}})

@ruta.SectionLayout(ruta.SectionLayoutProps{Label: "Settings sections", Items: []ruta.NavItem{
	{Label: "Profile", Href: "/settings/profile", Active: true},
	{Label: "Security", Href: "/settings/security"},
}}) {
	<!-- page content -->
}
```