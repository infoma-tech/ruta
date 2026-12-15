---
title: Toast
category: Feedback
covers: Toast, ToastRegion
summary: Short message about the result of an action.
---
## Use

After a POST + redirect ("Tariff saved") or from an SSE fragment. Render the `Toast` anywhere; ruta.js moves it into the `ToastRegion` (rendered by `AppShell`) and runs the timer: 5 s for success and info, 8 s for warnings, errors stay until closed. The timer pauses on hover and focus. While a modal is open, the region moves into it so toasts stay visible and announced.

## Do

- Say what happened, in past tense: "Invoices issued: 41".
- Use `Tone: Danger` for failures; it is announced at once (`role="alert"`).

## Don't

- Don't add your own toast containers or timers.
- Don't use a toast for something the user must act on later; use `Callout`.

## Example

```templ
if vm.Flash != nil {
	@ruta.Toast(ruta.ToastProps{Tone: vm.Flash.Tone, Message: vm.Flash.Message})
}
```
