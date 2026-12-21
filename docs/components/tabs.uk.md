---
title: Вкладки
category: Navigation
covers: Tabs, Pagination
summary: Вкладки й перемикачі вигляду на посиланнях і посторінкова навігація на сервері.
---
## Коли

- `Tabs` перемикає вигляди однієї сторінки посиланнями (`?tab=history`), тож стан лишається в URL і працює «Назад». `Segmented` — компактний перемикач для 2–3 виглядів тих самих даних («Нарахування» / «Сальдо»). `Count` показує число біля підпису.
- `Pagination` ставиться під таблицею: діапазон («1–50 з 120», локалізовано) і посилання «попередня» / «наступна». Якщо все вміщається, нічого не рендерить.

## Ні

- Не складайте вкладки вручну на кожній сторінці.
- Не ховайте за вкладками те, що треба порівнювати поруч.

## Доступність

Активна вкладка має `aria-current="page"`; обидва компоненти — орієнтири `nav` з локалізованою назвою.

## Приклад

```templ
@ruta.Tabs(ruta.TabsProps{Label: "Вигляд звернень", Items: []ruta.TabItem{
	{Label: "Дошка", Href: "?view=board", Active: vm.View == "board"},
	{Label: "Список", Href: "?view=list", Active: vm.View == "list", Count: vm.Total},
}})
@ruta.Pagination(ruta.PaginationProps{Page: vm.Page, PageSize: 50, Total: vm.Total, PrevHref: vm.Prev, NextHref: vm.Next})
```
