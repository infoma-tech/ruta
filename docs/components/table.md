---
title: Table
category: Content
covers: Table
summary: Data table with a named scroll region and optional card layout on phones.
---
## Use

Lists of records that people scan and compare: accounts, tickets, readings. Children are a `<thead>` and a `<tbody>`. Mark numeric cells with `class="r-num"` and the actions cell with `class="r-cell-actions"`. `Stack` turns rows into labelled cards on narrow screens (labels come from the header).

## Do

- Use `<th scope="col">` in the header and `<th scope="row">` for the cell that names the row.
- Keep row actions to one or two `IconButton`s plus a `Menu`.
- Prefer one flat table with filters over accordions of cards: admins need overview and density.

## Don't

- Don't render a table with headers and no rows; use `EmptyState`.
- Don't nest a table in a card in a card.

## Accessibility

`Caption` is required: it names the table and its keyboard-focusable scroll region (`role="region"`). In `Stack` mode ruta.js restores table roles that `display: block` would remove.

## Example

```templ
@ruta.Table(ruta.TableProps{Caption: "Accounts", CaptionHidden: true, Stack: true}) {
	<thead><tr><th scope="col">Account</th><th scope="col">Resident</th><th scope="col" class="r-num">Debt</th><th scope="col"><span class="r-sr-only">Actions</span></th></tr></thead>
	<tbody>
		for _, a := range vm.Accounts {
			<tr>
				<th scope="row">{ a.Number }</th>
				<td>{ a.Resident }</td>
				<td class="r-num">@ruta.Money(ruta.MoneyProps{Value: a.Debt, Currency: "₴", Tone: a.DebtTone})</td>
				<td class="r-cell-actions">@ruta.IconButton(ruta.IconButtonProps{Icon: ruta.IconChevronRight, Label: "Open account " + a.Number, Href: a.URL})</td>
			</tr>
		}
	</tbody>
}
```
