---
title: Keyboard keys
category: Content
covers: Kbd, ShortcutList
summary: Keys to press, in text and as a list of shortcuts.
---
## Use

- `Kbd` shows a key or a combination in running text or next to an action.
- `ShortcutList` explains the shortcuts of an application, usually in a `Dialog`. `Keys` holds the combinations that do the same thing, or a pair described in the same order (`j`, `k`: next, previous).

## Do

- Write a combination as one key: "Ctrl+Enter".
- Offer a button for the list too: people who do not know the shortcuts will not press `?`.

## Don't

- Don't use `Kbd` for code or commands. It is only for keys.

ruta only shows the keys; the application listens to them.

## Example

```templ
@ruta.Dialog(ruta.DialogProps{ID: "keys", Title: "Keyboard shortcuts", Size: ruta.Small}) {
	@ruta.ShortcutList(ruta.ShortcutListProps{Items: []ruta.Shortcut{
		{Keys: []string{"j", "k"}, Label: "Next, previous request"},
		{Keys: []string{"Ctrl+Enter"}, Label: "Send"},
	}})
}
```
