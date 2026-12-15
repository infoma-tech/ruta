---
title: Callout
category: Feedback
covers: Callout
summary: Message in the flow of the page: explanation, warning or error about a section.
---
## Use

When the page needs to say something that stays true while the user is there: "Meter readings close on the 25th", "Payment provider is not connected". `Tone` defaults to `Info`; `Actions` holds a button that fixes the situation.

For the result of something the user just did, use `Toast`.

## Do

- Say what happens and what to do next in one or two sentences.
- Add the fixing action when there is one ("Connect provider").

## Don't

- Don't stack several callouts. Merge them or fix the cause.
- Don't invent one-off info boxes: one component, five tones.

## Accessibility

`Tone: Danger` adds `role="alert"`, so screen readers announce it on render. Use it only for real errors.

## Example

```templ
@ruta.Callout(ruta.CalloutProps{Tone: ruta.Warning, Title: "Payment provider is not connected",
	Actions: ruta.Button(ruta.ButtonProps{Href: "/settings/payments", Size: ruta.Small})}) {
	Residents cannot pay online until you connect one.
}
```
