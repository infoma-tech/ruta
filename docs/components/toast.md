---
title: Toast
category: Feedback
covers: Toast, ToastRegion
summary: Short message about the result of an action.
---
## Use

After a POST + redirect ("Tariff saved") or from an SSE fragment. Render the `Toast` anywhere; ruta.js moves it into the `ToastRegion` (rendered by `AppShell`) and runs the timer: 5 s for success and info, 8 s for warnings, errors stay until closed. The timer pauses on hover and focus and resumes with the time that was left. While a modal is open, the region moves into it so toasts stay visible and announced.

## Do

- Say what happened, in past tense: "Invoices issued: 41".
- Use `Tone: Danger` for failures; it is announced at once (`role="alert"`).

## From script

When the result comes from client code (an upload failed in the browser), dispatch the `ruta:toast` event; `ToastRegion` holds a template for each tone, so the toast looks and behaves like a server one:

```js
document.dispatchEvent(new CustomEvent('ruta:toast', { detail: { tone: 'danger', message: 'The file is empty' } }));
```

`tone` is `success`, `info`, `warning` or `danger`. An app that swaps pages without a reload clears old toasts with `document.dispatchEvent(new Event('ruta:toasts-clear'))`.

Closing a focused toast moves focus to the next toast, or back to where it was before.

## Don't

- Don't add your own toast containers or timers.
- Don't use a toast for something the user must act on later; use `Callout`.

## Example

```templ
if vm.Flash != nil {
	@ruta.Toast(ruta.ToastProps{Tone: vm.Flash.Tone, Message: vm.Flash.Message})
}
```
