---
title: Badge
category: Content
covers: Badge
summary: Short status of an object, colored by role.
---
## Use

Statuses: New, Paid, Overdue, Disabled. `Tone` gives the role: `Info`, `Success`, `Warning`, `Danger`, `Brand`, or neutral by default. `Dot` is a quieter variant for dense tables.

## Do

- Map each status to one tone and keep the mapping the same across the product.
- Give two badges that sit side by side (status and priority) different tones, or show one of them as plain text.

## Don't

- Don't badge units, counts or categories ("kWh", "3 items"). They are text.
- Don't use `Danger` for anything that is not a problem: if red is everywhere, real debt stops standing out.

## Example

```templ
@ruta.Badge(ruta.BadgeProps{Tone: ruta.Success}) { Paid }
@ruta.Badge(ruta.BadgeProps{Tone: ruta.Warning, Dot: true}) { Awaiting approval }
```
