---
title: EmptyState
category: Feedback
covers: EmptyState
summary: What an empty list or section shows, and the first step out of it.
---
## Use

- A section with no records yet: icon, title, a sentence on what will appear here, and the first action as children.
- A filter that matched nothing: `Compact: true` with a short line ("No tickets match the filter").

## Do

- Offer the next step: "Add the first tariff". This is where a new user learns what to do.

## Don't

- Don't render table headers above an empty table. Show the empty state instead of the table.

## Example

```templ
@ruta.EmptyState(ruta.EmptyStateProps{Icon: ruta.IconReceipt, Title: "No tariffs yet",
	Description: "Tariffs set the price of each service in invoices."}) {
	@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Href: "/tariffs/new", Icon: ruta.IconPlus}) {
		Add tariff
	}
}
```
