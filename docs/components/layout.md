---
title: Layout primitives
category: Layout
covers: Stack, Cluster, Grid
summary: Vertical stack, wrapping row and responsive grid on the spacing scale.
---
## Use

Arrange components without inline styles:

- `Stack` — vertical, even gaps.
- `Cluster` — a wrapping row of buttons, badges or filters; `Justify: ruta.JustifyBetween` pushes groups apart.
- `Grid` — as many columns as fit at width `Min` (`sm`, `md`, `lg`).

`Gap` is a step of the spacing scale (1–8, 4px steps).

## Don't

- Don't write `style="display:flex;gap:…"`. If a layout repeats, it belongs in a component.

## Example

```templ
@ruta.Cluster(ruta.StackProps{Justify: ruta.JustifyBetween}) {
	@ruta.Badge(ruta.BadgeProps{Tone: ruta.Info}) { New }
	@ruta.Button(ruta.ButtonProps{Size: ruta.Small}) { Assign }
}
```
