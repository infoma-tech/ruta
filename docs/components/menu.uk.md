---
title: Меню
category: Overlays
covers: Menu, MenuItem, MenuSeparator
summary: Випадний список дій на нативному popover, привʼязаний до кнопки.
---
## Коли

Другорядні дії рядка чи сторінки, особливо небезпечні: «⋯» біля рядка таблиці містить «Редагувати», «Дублювати» і, після роздільника, «Видалити». Пункти — посилання (`Href`) або кнопки (форми через `Attrs`, як-от `form`/`formaction`, або Datastar `data-on:click`). Натискання пункту закриває меню.

Меню шапки теж ним: `Trigger` ставить у кнопку власний вміст (аватар та імʼя), `Head` — рядок над пунктами, `MenuItem.Current` позначає поточний вибір (організацію, мову).

## Так

- Дайте кнопці меню `Label` з обʼєктом: «Дії з тарифом „Вода“». Він обовʼязковий, як і `ID`.
- Небезпечні пункти ставте останніми, після `MenuSeparator`, з `Tone: Danger`.

## Ні

- Не відкривайте випадні списки сигналами Datastar і `data-show`: popover безкоштовно дає закриття кліком поза меню, Esc і верхній шар.

## Доступність

- Відкрите меню переводить фокус на перший пункт. Стрілки вниз і вгору переходять між пунктами по колу; Home і End — на перший і останній. Tab так само проходить пункти по одному.
- Esc або клік повз закриває меню й повертає фокус на кнопку.
- У режимі високого контрасту Windows пункт у фокусі й під курсором отримує системні кольори виділення.

## Приклад

```templ
@ruta.Menu(ruta.MenuProps{ID: "row-" + t.ID, Label: "Дії з тарифом " + t.Name}) {
	@ruta.MenuItem(ruta.MenuItemProps{Href: t.EditURL, Icon: ruta.IconPencil}) { Редагувати }
	@ruta.MenuSeparator()
	@ruta.MenuItem(ruta.MenuItemProps{Icon: ruta.IconTrash, Tone: ruta.Danger, Type: ruta.ButtonSubmit,
		Attrs: templ.Attributes{"form": "delete-" + t.ID}}) { Видалити }
}
```
