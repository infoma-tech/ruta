---
title: Tree
category: Navigation
covers: Tree
summary: Links inside links, such as folders, with collapsed rows, actions and dragging.
---
## Use

- `Tree` shows things that contain things of the same kind: mail folders, categories, buildings with their entrances. Each `TreeItem` is a link; `Items` are the rows inside it.
- `Badge` is a counter, `Current` marks the open page. The rows around the current one start open.
- `Actions` are `IconButton`s about one row: add inside, delete. With a mouse they take the place of the counter on hover and focus; on touch screens they always show.
- Give the tree and its rows an `ID`, and the browser remembers which rows are collapsed.

## Dragging

`Movable` rows can be dragged onto rows with `Accepts`, and to a place for the top level that appears below. A row never lands in itself or where it already is. The tree only says what happened; your application moves the row and renders the tree again:

```js
document.addEventListener('ruta:tree-move', (e) => {
  const { id, into } = e.detail; // into is '' for the top level
});
```

To drop something else on a row, such as a message, make it draggable yourself. While it is over a row, `ruta:tree-drag` asks whether it can be dropped there: say yes with `preventDefault()`. Then `ruta:tree-drop` tells that it was. Both have `detail.into` and start on the link of the row, so `e.target` has your own `Attrs`.

To forbid dragging for a while, call `preventDefault()` on `dragstart` in a capturing listener.

## Do

- Offer another way to do what dragging does, such as a dialog with a `Select`: dragging needs a pointer.
- Name the row in the labels of its actions ("Delete Work").

## Don't

- Don't use it for the main navigation of an application; `AppShell` has groups for that.
- Don't use it for records with several values; use `Table`.

## Accessibility

It is a nested list of links, not an ARIA `tree`, so screen readers use their usual list and link commands, and Tab reaches every link and button. The up and down arrow keys move between visible rows, right opens a row, left closes it or goes to the row around it. A row without `Label` or `Href` does not render.

## Example

```templ
@ruta.Tree(ruta.TreeProps{ID: "folders", Label: "Folders", Items: []ruta.TreeItem{
	{ID: "inbox", Label: "Inbox", Href: "/inbox", Icon: ruta.IconInbox, Badge: "3", Current: true, Accepts: true},
	{ID: "work", Label: "Work", Href: "/work", Icon: ruta.IconFileText, Movable: true, Accepts: true, Actions: folderActions("Work"),
		Items: []ruta.TreeItem{{ID: "bills", Label: "Bills", Href: "/work/bills", Icon: ruta.IconFileText, Movable: true, Accepts: true}}},
}})
```
