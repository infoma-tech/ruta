---
title: AppShell
category: Layout
covers: AppShell, CenteredPage, Head, SkipLink, ThemeSwitch, ThemeToggle
summary: Document head and the application frame with navigation and top bar.
---
## Use

- `Head` inside `<head>`: meta tags, the theme script that runs before first paint, ruta.css, datastar.js (skip with `NoDatastar`) and ruta.js. Mount `ruta.Assets()` at `ruta.AssetPrefix`.
- `AppShell` inside `<body>`: skip link, side navigation with sections, a pinned `SidebarFoot`, a top bar (`Topbar` slot), `<main id="main">` for the page, plus `ToastRegion` and `ConfirmHost`. On phones the same sidebar opens as a drawer (a popover: Esc and a click outside close it) behind a menu button; the navigation is rendered once.
- `NavItem.Children` turns an item into a collapsible group; it starts open when a child is active.
- `Crumbs` puts a breadcrumb trail at the start of the top bar; on phones only the current page shows.
- `Search` is a search form in the top bar. It takes the free width and shrinks first, so on a phone the bar stays on one line; give the buttons next to it `Compact`.
- `CenteredPage` is a page without the frame, for signing in or an expired link: a logo and a narrow column, usually one `Card`, in the middle of the window. `--r-centered-width` sets the width.
- `TabBar` puts three to five main destinations in a bottom bar on phones, in place of the drawer: make one of them a page that lists the rest. It needs `TabBarLabel`.
- `<main>` stacks its children with an even gap, so page sections need no margins of their own.
- `ThemeSwitch` lets the user choose system, light or dark. `ThemeToggle` does it in one icon button for a crowded top bar: each click moves on to the next. From script, dispatch `ruta:theme` on `document` (`detail.pref`, or none for the next one) and listen to `ruta:theme-change`.

## Do

- Mark the current page with `NavItem.Active`; it renders `aria-current="page"`.
- Group navigation by the user's tasks, with short sections. Keep groups one level deep.
- Allow the inline theme script in your CSP with `ruta.ThemeInitCSPHash()`.

## Example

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
