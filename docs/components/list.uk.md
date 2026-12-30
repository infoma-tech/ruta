---
title: Список
category: Content
covers: List, ListRow
summary: Рядки, що відкривають запис, зі станами «непрочитане» й «відкрите» та прапорцями.
---
## Коли

- `List` із рядків `ListRow` — для записів, які відкривають по одному. Зазвичай це список у `SplitView`, але працює й сам у `Card` із `Flush`.
- Увесь рядок — одне посилання. `Title` каже, хто це чи про що, `Subtitle` і `Text` додають по рядку тексту, `Time` і `Marks` стоять у кінці.
- `Unread` позначає запис із новим, `Current` — відкритий.
- `Select` із `Name` ставить перед посиланням прапорець. Дії з позначеними рядками кладіть у `Selection` компонента `PaneHead`.

## Так

- `Time` пишіть для людей, коротко («14:05», «12 груд.»), а точний момент передавайте в `DateTime`.
- Замість списку без рядків рендеріть `EmptyState`.

## Ні

- Не беріть його для записів, які порівнюють за стовпцями; для цього є `Table`.
- Не кладіть кнопок у `Marks`: вони опиняться всередині посилання.

## Доступність

Рядок без `Href` або `Title` не рендериться. Про непрочитане скрінрідер каже мовою локалі, відкритий рядок має `aria-current`. Іконки в `Marks` беззвучні: зміст додайте в `.r-sr-only`. Підпис `Select` не видно на екрані, і він має називати запис («Вибрати рахунок за воду»).

## Приклад

```templ
@ruta.List(ruta.ListProps{Label: "Звернення"}) {
	for _, r := range vm.Requests {
		@ruta.ListRow(ruta.ListRowProps{
			Href: r.URL, Title: r.From, Subtitle: r.Subject, Text: r.Preview, Time: r.Time, DateTime: r.ISOTime,
			Unread: r.Unread, Current: r.ID == vm.OpenID,
			Select: ruta.CheckProps{Name: "request", ID: "pick-" + r.ID, Value: r.ID, Label: "Вибрати " + r.Subject},
		})
	}
}
```
