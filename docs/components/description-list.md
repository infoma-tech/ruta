---
title: DescriptionList
category: Content
covers: DescriptionList
summary: Label–value pairs for the details of an object.
---
## Use

Details of one object: a ticket, an account, a device. `Inline` puts labels beside values with row dividers, for dense details; the default stacks label above value.

## Do

- Use `Content` for a value that is markup (a badge, a link).
- Leave `Value` empty when there is nothing: it renders an em dash.

## Don't

- Don't build label–value rows by hand with flex and inline styles.

## Example

```templ
@ruta.DescriptionList(ruta.DescriptionListProps{Inline: true, Items: []ruta.DescItem{
	{Label: "Account", Value: "PA-100001"},
	{Label: "Status", Content: ruta.Badge(ruta.BadgeProps{Tone: ruta.Success})},
}})
```
