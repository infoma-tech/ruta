---
title: Icon
category: Content
covers: Icon
summary: Inline stroke icons by name, sized to the text.
---
## Use

`@ruta.Icon(ruta.IconCalendar)` renders a 1em stroke icon in `currentColor`. Names are `ruta.IconName` constants (`ruta.IconNames` lists them all, `ruta icons` prints them); components with an `Icon` field take the same type.

## Do

- Pair icons with visible text. An icon alone needs an `IconButton` label.

## Don't

- Don't mix emoji and line icons in the same role.
- Don't color icons for decoration: color means a tone.

## Accessibility

Icons are `aria-hidden`; the accessible name comes from text or a label.
