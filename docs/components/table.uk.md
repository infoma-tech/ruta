---
title: Таблиця
category: Content
covers: Table
summary: Таблиця даних з названою областю прокручування й необовʼязковим виглядом карток на телефоні.
---
## Коли

Списки записів, які переглядають і порівнюють: рахунки, звернення, показники. Children — `<thead>` і `<tbody>`. Числові клітинки позначайте `class="r-num"`, клітинку дій — `class="r-cell-actions"`. `Stack` на вузьких екранах перетворює рядки на картки з підписами (підписи беруться із заголовка).

## Так

- У заголовку — `<th scope="col">`, а клітинка, що називає рядок, — `<th scope="row">`.
- Дії рядка — одна-дві `IconButton` і `Menu`.
- Віддавайте перевагу одній пласкій таблиці з фільтрами над акордеонами карток: адміністраторам потрібні огляд і щільність.

## Ні

- Не рендеріть таблицю із заголовками й без рядків; беріть `EmptyState`.
- Не вкладайте таблицю в картку в картці.

## Доступність

`Caption` обовʼязковий: він називає таблицю та її область прокручування, доступну з клавіатури (`role="region"`). У режимі `Stack` ruta.js повертає ролі таблиці, які забирає `display: block`.

## Приклад

```templ
@ruta.Table(ruta.TableProps{Caption: "Особові рахунки", CaptionHidden: true, Stack: true}) {
	<thead><tr><th scope="col">Рахунок</th><th scope="col">Мешканець</th><th scope="col" class="r-num">Борг</th><th scope="col"><span class="r-sr-only">Дії</span></th></tr></thead>
	<tbody>
		for _, a := range vm.Accounts {
			<tr>
				<th scope="row">{ a.Number }</th>
				<td>{ a.Resident }</td>
				<td class="r-num">@ruta.Money(ruta.MoneyProps{Value: a.Debt, Currency: "₴", Tone: a.DebtTone})</td>
				<td class="r-cell-actions">@ruta.IconButton(ruta.IconButtonProps{Icon: ruta.IconChevronRight, Label: "Відкрити рахунок " + a.Number, Href: a.URL})</td>
			</tr>
		}
	</tbody>
}
```
