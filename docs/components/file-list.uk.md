---
title: Список файлів
category: Content
covers: FileList
summary: Збережені файли з іконкою, розміром, посиланням і необовʼязковою кнопкою «Прибрати».
---
## Коли

Файли, які сервер уже має: вкладення листа, документи звернення. Нові вибирає `FileInput`. Без `Items` не рендерить нічого.

- `Href` відкриває файл; `Attrs` потрапляють на це посилання (`target`, `download`).
- `Remove` додає кнопку й стає її атрибутами: дія Datastar або `name` і `value` разом із `RemoveType: ruta.ButtonSubmit`, щоб працювало без скрипта.
- `InputName` та `InputValue` додають до файлу приховане поле: форма надсилає ті файли, що лишилися в списку.

## Так

- `Size` пишіть для людей («2,4 МБ»).
- Якщо файл видаляється назавжди, спершу перепитайте: див. `Confirm`.

## Доступність

Список називається «Файли» мовою локалі або так, як у `Label`. Назва кнопки містить імʼя файлу («Прибрати акт.pdf»).

## Приклад

```templ
@ruta.FileList(ruta.FileListProps{Items: []ruta.FileItem{{
	Name: "акт.pdf", Size: "84 КБ", Href: "/files/17", InputName: "keep", InputValue: "17",
	Remove: ds.On(ds.Click, ds.Post("/files/17/remove")),
}}})
```
