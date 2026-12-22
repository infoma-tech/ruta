---
title: Dialog
category: Overlays
covers: Dialog
summary: Modal window on the native dialog element, opened by signal, button or route.
---
## Use

A focused task that should not leave the page: a short form, details over a list, a confirmation. It opens in one of three ways:

- **Button** — `ruta.OpenDialog(id)` on any button (invoker commands, no script of yours).
- **Datastar signal** — `Signal: "editOpen"`; `$editOpen=true` opens it, closing resets the signal. Use it when the page fills the dialog from signals first.
- **Route** — `CloseHref` for URLs that show a dialog (`/tickets/{id}`, `?new=1`). It is open on render; closing goes to `CloseHref`. Links to details work, and Back closes them.

`Dismiss` sets light dismiss: `DismissAny` (Esc or click outside, default) for viewing, `DismissRequest` (Esc only) for forms, so a stray click does not lose input. Close buttons use `ruta.CloseDialog(id)`.

Closing a route dialog navigates to `CloseHref` through the cancelable `ruta:navigate` event, so an app that swaps pages itself can load it its own way.

## Don't

- Don't build modals from a `div` with `data-show`: you lose focus containment, inert background and Esc.
- Don't put several independent forms with their own save buttons in one dialog.

## Accessibility

- Requires `Title`, which becomes the accessible name; `Description` is linked too.
- Native `showModal()`: focus moves inside, the page behind is inert, focus returns to the opener on close.
- Focus starts on the first field of the body (an input, a select, a combobox or a button with `aria-haspopup`), not on the close button. `autofocus` on an element overrides it.
- On phones medium and large dialogs become bottom sheets.

## Example

```templ
@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Icon: ruta.IconPlus, Attrs: ruta.OpenDialog("new-tariff")}) { Add tariff }
@ruta.Dialog(ruta.DialogProps{ID: "new-tariff", Title: "New tariff", Dismiss: ruta.DismissRequest,
	Footer: tariffActions("new-tariff")}) {
	<form id="tariff-form" method="post" action="/tariffs">…</form>
}

// Route dialog rendered on /tickets/{id}:
@ruta.Dialog(ruta.DialogProps{Title: t.Title, Size: ruta.Large, CloseHref: "/tickets"}) { … }
```
