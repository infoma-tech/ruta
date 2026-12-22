---
title: Панель фільтрів
category: Forms
covers: FilterBar
summary: Пошук і фільтри над списком; стан зберігається в URL.
---
## Коли

Над кожним списком, де можна шукати чи фільтрувати, поза його карткою. Це GET-форма: ruta.js відправляє її, поки користувач друкує (із затримкою) або змінює поле, і після перезавантаження повертає фокус у поле. Тож фільтри живуть в URL: перезавантаження, «Назад» і надіслані посилання їх зберігають, а без скриптів працює Enter.

Children — поля: `Input` з `Type: ruta.InputSearch` і `LabelHidden`, `Select`, `Combobox`, `Checkbox`. Порожні поля в URL не потрапляють, а набір тексту в `Combobox` лише фільтрує його варіанти: панель відправляється, коли значення обрано. `Summary` показує короткий рядок результату («41 рахунок · 35 з боргом»); `ResetHref` показує посилання скидання, поки якийсь фільтр активний. `Label` і `ResetLabel` типово беруться з локалі: «Фільтри» і «Скинути».

Прапорцю-фільтру, увімкненому за замовчуванням, потрібен `UncheckedValue` (наприклад, `"0"`): без нього сервер не відрізнить «зняли» від «не задавали».

## Ні

- Не фільтруйте запитами Datastar, яких не видно в URL.
- Не показуйте підсумки великими плитками KPI над списком; досить одного рядка тексту.

## Приклад

```templ
@ruta.FilterBar(ruta.FilterBarProps{Action: "/tickets", Label: "Фільтр звернень",
	ResetHref: vm.ResetHref, ResetLabel: "Скинути", Summary: vm.Summary}) {
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "q", Label: "Пошук", LabelHidden: true},
		Type: ruta.InputSearch, Value: vm.Q, Placeholder: "Назва чи адреса"})
	@ruta.Select(ruta.SelectProps{FieldProps: ruta.FieldProps{Name: "status", Label: "Стан", LabelHidden: true},
		Placeholder: "Будь-який стан", Options: vm.Statuses, Value: vm.Status})
}
```
