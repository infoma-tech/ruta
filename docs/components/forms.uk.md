---
title: Поля форми
category: Forms
covers: Input, TextArea, Select, Checkbox, Switch
summary: Поля з підписом, підказкою й помилкою, підготовані для доступності.
---
## Коли

- `Input` — один рядок: текст, email, телефон, число, пароль (`Reveal` додає кнопку «Показати пароль»), пошук (з іконкою пошуку, без автозаповнення), дата й час.
- `TextArea` — кілька рядків; поле росте разом із текстом.
- `Select` — вибір одного з кількох відомих варіантів. З `Placeholder` і `Required` форму не відправити без вибору.
- `Checkbox` — так/ні, що зберігається з формою; `Switch` — увімкнення налаштувань. `UncheckedValue` надсилає значення й тоді, коли прапорець знято.

Усі поля мають `Name`, `Label`, `Hint`, `Error`, `Required`, `Disabled` (`FieldProps`). `ID` типово дорівнює `Name`. `Bind` звʼязує значення із сигналом Datastar замість `Value`.

## Так

- Задавайте `Autocomplete` і `Inputmode` для телефону, email, одноразових кодів і адрес: телефон покаже потрібну клавіатуру, а браузер зможе заповнити поле.
- Правила формату — в `Hint`, а не в placeholder: placeholder зникає, щойно людина почала вводити.
- Помилки валідації із сервера — в `Error`.

## Ні

- Не пишіть на сторінках сирі `<input>`, `<textarea>` чи `<select>`.
- Не робіть placeholder підписом. Для поля пошуку без видимого підпису — `LabelHidden`.
- Не ставте `Switch` у форму, якщо зміна застосовується одразу, і про це не сказано в описі.

## Доступність

- Поля не рендеряться без `Label`.
- `Hint` і `Error` звʼязані з полем через `aria-describedby`; `Error` ставить `aria-invalid`.
- `Select` нативний: у браузерах з `appearance: base-select` має стилізований список, деінде — системний. Клавіатура й скрінрідер працюють всюди.
- На сенсорних пристроях текст у полях не менший за 16px, тож iOS не збільшує сторінку.

## Приклад

```templ
@ruta.FormGrid() {
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "phone", Label: "Телефон", Required: true,
		Hint: "Для входу в кабінет."}, Type: ruta.InputTel, Autocomplete: ruta.AutocompleteTel, Inputmode: ruta.InputmodeTel})
	@ruta.Select(ruta.SelectProps{FieldProps: ruta.FieldProps{Name: "unit", Label: "Одиниця"},
		Placeholder: "Оберіть…", Options: units, Value: t.Unit})
	@ruta.Switch(ruta.CheckProps{Name: "active", Label: "Активний", Description: "Використовується в нових рахунках.", Checked: t.Active})
}
```
