---
title: Рамка застосунку
category: Layout
covers: AppShell, Head, SkipLink, ThemeSwitch
summary: Заголовок документа й рамка застосунку з навігацією та верхньою панеллю.
---
## Коли

- `Head` — всередині `<head>`: метатеги, скрипт теми, що виконується до першого малювання, ruta.css, datastar.js (вимикається `NoDatastar`) і ruta.js. Змонтуйте `ruta.Assets()` на `ruta.AssetPrefix`.
- `AppShell` — всередині `<body>`: посилання «перейти до вмісту», бічна навігація з розділами, закріплений унизу `SidebarFoot`, верхня панель (слот `Topbar`), `<main id="main">` для сторінки, а також `ToastRegion` і `ConfirmHost`. На телефоні навігація стає модальною шухлядою за кнопкою меню.
- `NavItem.Children` робить пункт згортною групою; група відкрита, коли активний один із її пунктів.
- `Crumbs` ставить хлібні крихти на початку верхньої панелі; на телефоні видно лише поточну сторінку.
- `TabBar` ставить на телефоні три–пʼять головних розділів у нижню панель замість шухляди: один із них зробіть сторінкою з рештою розділів. Потрібен `TabBarLabel`.
- `<main>` складає дочірні блоки в стовпчик з рівним проміжком, тож розділам сторінки не потрібні власні відступи.
- `ThemeSwitch` дає вибрати тему: системна, світла чи темна.

## Так

- Позначайте поточну сторінку через `NavItem.Active`: вона отримує `aria-current="page"`.
- Групуйте навігацію за задачами користувача, короткими розділами. Групи — лише одного рівня.
- Дозвольте вбудований скрипт теми в CSP через `ruta.ThemeInitCSPHash()`.

## Приклад

```templ
<html lang={ ruta.LocaleFrom(ctx).Lang }>
	<head>
		@ruta.Head(ruta.HeadProps{Title: title})
	</head>
	<body>
		@ruta.AppShell(ruta.AppShellProps{Brand: brand(), Nav: nav, SidebarFoot: userMenu(), Topbar: ruta.ThemeSwitch()}) {
			{ children... }
		}
	</body>
</html>
```
