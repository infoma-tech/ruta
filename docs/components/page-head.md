---
title: PageHead
category: Layout
covers: PageHead, Section
summary: The page heading (h1) and the section heading, with actions.
---
## Use

- `PageHead` once per page: the `h1`, an optional subtitle, an optional back link (`BackHref`) on detail pages, and page actions.
- `Section` for named parts inside the page. It is the only section heading style; do not style headings by hand.

## Do

- Use the subtitle to explain an unfamiliar page in plain words, or leave it out.
- Keep at most one `Primary` among the page actions.
- Decide once whether a section heading sits above or inside its card, and keep it that way.

## Don't

- Don't repeat the page title in the subtitle or in the top bar.
- Don't use all caps for headings.

## Example

```templ
@ruta.PageHead(ruta.PageHeadProps{
	Title:    "Tariffs",
	Subtitle: "Prices used when invoices are issued.",
	Actions:  addTariffButton(),
})
@ruta.Section(ruta.SectionProps{Title: "Archived"}) {
	…
}
```
