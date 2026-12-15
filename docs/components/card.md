---
title: Card
category: Layout
covers: Card
summary: Bordered surface for one group of content, with optional title and actions.
---
## Use

Group content that belongs together: a summary, a form section, a table (`Flush` lets the table span the card). The card has a border and no shadow; shadows are only for layers above the page.

## Do

- One surface per job. A list page is usually one card with one table.
- Use `Actions` for actions about the card's content only.

## Don't

- Don't nest cards. Inside a card use `Section`, `DescriptionList` or a table.
- Don't turn every number into its own card. A row of figures reads better as text or one card.

## Example

```templ
@ruta.Card(ruta.CardProps{Title: "Accruals", Flush: true}) {
	@ruta.Table(ruta.TableProps{Caption: "Accruals for December", CaptionHidden: true}) {
		…
	}
}
```
