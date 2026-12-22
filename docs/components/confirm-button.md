---
title: ConfirmButton
category: Actions
covers: ConfirmButton, ConfirmHost
summary: Submits its form only after the user confirms in a dialog.
---
## Use

Destructive or hard-to-undo actions: delete, revoke, disable. It is a submit button; ruta.js intercepts the click, asks in the shared `ConfirmHost` dialog (rendered by `AppShell`), and submits the form if the user agrees.

A whole form can ask too, whichever button or key submits it: spread `ruta.Confirm{...}.FormAttrs()` on the `<form>`. A `Switch` or `Checkbox` that turns something off can ask first with `Confirm.OffAttrs()` in its `Attrs`; on Cancel it stays on.

A script asks the same way with an event; `answer` gets `true` or `false`:

```js
document.dispatchEvent(new CustomEvent('ruta:confirm', { detail: {
  question: 'Leave without saving?', label: 'Leave', tone: 'danger',
  answer: (ok) => { if (ok) location.assign(next); },
} }));
```

## Do

- Ask a question that names the action and the object: "Revoke token CI deploy?".
- Make `ConfirmLabel` repeat the verb: "Revoke". The component refuses to render without it.

## Don't

- Don't label the confirm button "Delete" when the action is "Disable" or "Unlink".
- Don't use `window.confirm`.

## Accessibility

Focus starts on Cancel, so Enter does not confirm by accident.

## Example

```templ
<form method="post" action={ templ.SafeURL("/tokens/" + t.ID + "/revoke") }>
	@ruta.ConfirmButton(ruta.ConfirmButtonProps{
		ButtonProps:  ruta.ButtonProps{Variant: ruta.DangerQuiet, Size: ruta.Small},
		Question:     "Revoke token " + t.Name + "?",
		ConfirmLabel: "Revoke",
	}) {
		Revoke
	}
</form>
```

A form and a switch:

```templ
<form method="post" action="/users/delete" { ruta.Confirm{Question: "Delete user " + u.Name + "?", ConfirmLabel: "Delete", Tone: ruta.Danger}.FormAttrs()... }>
	…
</form>

@ruta.Switch(ruta.CheckProps{
	Name: "active", Label: "Active", Checked: true,
	Attrs: ruta.Confirm{Question: "Deactivate this user?", ConfirmLabel: "Deactivate", Tone: ruta.Danger}.OffAttrs(),
})
```
