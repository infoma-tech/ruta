---
title: Кнопка
category: Actions
covers: Button, IconButton, ToggleButton
summary: Виконує дію; з Href — переходить на іншу сторінку, маючи вигляд кнопки.
---
## Коли

- `Button` — для дій: зберегти, надіслати, створити. Підпис — children.
- `Href` рендерить `<a>`: коли кнопка лише веде на іншу сторінку.
- `IconButton` — коли для тексту немає місця (рядки таблиці, панелі інструментів).
- `ToggleButton` — увімкнений чи вимкнений стан одного обʼєкта (стежити, закріпити, вимкнути звук), коли іконки досить. Ставте в заголовок сторінки поруч з іншими діями над обʼєктом, а не широкою кнопкою під його даними.
- `Compact` лишає на телефоні тільки іконку — для головної дії в тісній верхній панелі. Підпис залишається доступною назвою.
- Для вибраного беріть `IconStarFilled` з `IconOff: ruta.IconStar`: натиснута зірка зафарбована.

Варіанти від найсильнішого до найтихішого: `Primary`, `Secondary` (типовий), `Ghost`, `LinkStyle`. Небезпечні дії — `Destructive` (із заливкою) або `DangerQuiet` (лише текст, для рядків і меню).

`Tone` легко забарвлює звичайну кнопку в колір ролі — для кількох рівнозначних відповідей, як-от голоси «За», «Проти», «Утримуюсь».

## Так

- Одна `Primary` на екран, решта — `Secondary` або `Ghost`.
- Пишіть дієслово і, де треба, обʼєкт: «Виставити рахунки», «Додати тариф».
- `Type: ruta.ButtonSubmit` — лише на кнопці, що відправляє форму. Типово `ButtonDefault` (`type="button"`), тож інші кнопки форму випадково не відправлять.
- `Busy` із сигналом-індикатором Datastar — для дій, що тривають.

## Ні

- Не змішуйте на одній сторінці кнопку-посилання й посилання-кнопку для однієї ролі.
- Не ставте небезпечну дію поруч із «Редагувати» в рядку таблиці: перенесіть її в `Menu`.
- Не робіть незворотне видалення без `ConfirmButton`.
- Не позначайте видалення через `Tone: ruta.Danger`: для цього є `Destructive` і `DangerQuiet`.

## Доступність

- `IconButton` не рендериться без `Label`. Називайте й обʼєкт: «Видалити тариф „Вода“», а не «Видалити»: скрінрідер перелічує кнопки сторінки за назвами.
- Фокус — кільце 2px кольору бренду (у небезпечних кнопок — кольору небезпеки) на всіх варіантах.
- `ToggleButton` має одну `Label` в обох станах; стан передає `aria-pressed`. `Hint` пояснює, що дає поточний стан і що зробить натискання.

## Приклад

```templ
@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Type: ruta.ButtonSubmit, Icon: ruta.IconCheck}) {
	Зберегти зміни
}
@ruta.Button(ruta.ButtonProps{Href: "/tariffs/new", Icon: ruta.IconPlus}) {
	Додати тариф
}
@ruta.IconButton(ruta.IconButtonProps{Icon: ruta.IconPencil, Label: "Редагувати тариф " + t.Name, Href: t.EditURL})
@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Busy: "saving",
	Attrs: ds.Merge(ds.Indicator("saving"), ds.On(ds.Click, ds.Post("/save")))}) {
	Зберегти
}
@ruta.ToggleButton(ruta.ToggleButtonProps{Label: "Стежити за зверненням", Pressed: t.Following,
	Icon: ruta.IconEye, IconOff: ruta.IconEyeOff, Type: ruta.ButtonSubmit, Name: "following", Value: strconv.FormatBool(!t.Following),
	Hint: "Сповіщення про коментарі й зміну стану"})
```
