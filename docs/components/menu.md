---
title: Menu
category: Overlays
covers: Menu, MenuItem, MenuSeparator
summary: Dropdown of actions on the native popover, anchored to its trigger.
---
## Use

Secondary actions of a row or a page, especially destructive ones: "⋯" next to a table row holds Edit, Duplicate and, after a separator, Delete. Items are links (`Href`) or buttons (forms via `Attrs` such as `form`/`formaction`, or Datastar `data-on:click`). Clicking an item closes the menu.

Top bar menus use it too: `Trigger` puts your own content in the button (an avatar and a name), `Head` adds a line above the items, and `MenuItem.Current` marks the active choice (organization, language).

## Do

- Give the trigger a `Label` with the object: "Actions for tariff Water". Required, like `ID`.
- Put destructive items last, after a `MenuSeparator`, with `Tone: Danger`.

## Don't

- Don't open dropdowns with Datastar signals and `data-show`: popover gives light dismiss, Esc and top-layer stacking for free.

## Accessibility

- `Label` is the whole accessible name of the trigger. With `Text` or `Trigger`, include the visible text in it ("Language: EN"), so that voice control users can say what they see.
- Opening the menu moves focus to the first item. ArrowDown and ArrowUp move between items and wrap around; Home and End go to the first and the last. Tab still moves through the items one by one.
- Esc or a click outside closes the menu and returns focus to the trigger.
- In Windows high-contrast mode the focused and hovered item uses the system highlight colors.

## Example

```templ
@ruta.Menu(ruta.MenuProps{ID: "row-" + t.ID, Label: "Actions for tariff " + t.Name}) {
	@ruta.MenuItem(ruta.MenuItemProps{Href: t.EditURL, Icon: ruta.IconPencil}) { Edit }
	@ruta.MenuSeparator()
	@ruta.MenuItem(ruta.MenuItemProps{Icon: ruta.IconTrash, Tone: ruta.Danger, Type: ruta.ButtonSubmit,
		Attrs: templ.Attributes{"form": "delete-" + t.ID}}) { Delete }
}
```
