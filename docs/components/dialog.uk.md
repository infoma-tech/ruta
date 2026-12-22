---
title: Модалка
category: Overlays
covers: Dialog
summary: Модальне вікно на нативному dialog; відкривається сигналом, кнопкою або маршрутом.
---
## Коли

Зосереджена задача без виходу зі сторінки: коротка форма, деталі поверх списку, підтвердження. Відкривається одним із трьох способів:

- **Кнопка** — `ruta.OpenDialog(id)` на будь-якій кнопці (invoker commands, без вашого скрипта).
- **Сигнал Datastar** — `Signal: "editOpen"`; `$editOpen=true` відкриває, закриття скидає сигнал. Коли сторінка спершу заповнює модалку із сигналів.
- **Маршрут** — `CloseHref` для URL, що показують модалку (`/tickets/{id}`, `?new=1`). Відкрита одразу після рендеру; закриття веде на `CloseHref`. Посилання на деталі працюють, «Назад» закриває.

`Dismiss` задає закриття без кнопок: `DismissAny` (Esc або клік повз, типово) — для перегляду, `DismissRequest` (лише Esc) — для форм, щоб випадковий клік не загубив введене. Кнопки закриття — `ruta.CloseDialog(id)`.

Закриття діалогу-маршруту переходить на `CloseHref` через подію `ruta:navigate`, яку можна скасувати: застосунок, що сам міняє сторінки, завантажить її по-своєму.

## Ні

- Не будуйте модалки з `div` і `data-show`: зникнуть утримання фокусу, inert-фон і Esc.
- Не кладіть в одну модалку кілька незалежних форм із власними кнопками збереження.

## Доступність

- Потрібен `Title`, він стає доступною назвою; `Description` теж звʼязаний.
- Нативний `showModal()`: фокус переходить усередину, сторінка позаду inert, після закриття фокус повертається на кнопку відкриття.
- Фокус стає на перше поле тіла (input, select, combobox чи кнопку з `aria-haspopup`), а не на кнопку закриття. `autofocus` на елементі це перекриває.
- На телефоні середні й великі модалки стають нижньою панеллю.

## Приклад

```templ
@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Icon: ruta.IconPlus, Attrs: ruta.OpenDialog("new-tariff")}) { Додати тариф }
@ruta.Dialog(ruta.DialogProps{ID: "new-tariff", Title: "Новий тариф", Dismiss: ruta.DismissRequest,
	Footer: tariffActions("new-tariff")}) {
	<form id="tariff-form" method="post" action="/tariffs">…</form>
}

// Маршрутна модалка на /tickets/{id}:
@ruta.Dialog(ruta.DialogProps{Title: t.Title, Size: ruta.Large, CloseHref: "/tickets"}) { … }
```
