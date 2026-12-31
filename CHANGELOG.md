# Changelog

Until v1.0.0, a minor version can contain breaking changes. They are listed first.

## v0.8.0 (2026-12-31)

A tree. No breaking changes.

### New components

- `Tree` shows links inside links: folders, categories, buildings with their entrances. Rows have an icon, a counter, a current state and actions, and can be collapsed; with an `ID` the browser remembers that. Arrow keys move between rows.
- Rows with `Movable` can be dragged onto rows with `Accepts` and out to the top level, which sends `ruta:tree-move`. `ruta:tree-drag` and `ruta:tree-drop` let the application drop anything else on a row, such as ticked messages on a folder.

### Additions

- `Locale` has `TreeItems` and `TreeTop`. Fill them in your own locales.
- A new stylesheet module, `tree` (`CSSTree`), and a runtime module, `tree.js`.

## v0.7.0 (2026-12-30)

Components for working through a list of records: a split view, list rows with selection, files and keyboard shortcuts. No breaking changes.

### New components

- `SplitView` shows a list and the open record side by side, each with its own scrolling, and one of them where both do not fit. `PaneHead` is the bar at the top of a pane, with actions for ticked rows.
- `List` and `ListRow`: rows that open a record, with title, two lines of text, time, marks, unread and current states and an optional checkbox.
- `FileList` shows stored files with icon, size, link and an optional remove button.
- `Kbd` and `ShortcutList` show keys to press.
- `CenteredPage` is a page without the application frame, for signing in.

### Additions

- `AppShell` has a `Search` slot: a search form that takes the free width of the top bar.
- `Button` has `Compact`: only the icon on phones.
- Icons `IconStar` and `IconStarFilled`.
- `Locale` has `Unread`, `SelectedItems` and `Files`. Fill them in your own locales.
- A new stylesheet module, `list` (`CSSList`). Pages that load single modules need it for `SplitView`, `List` and `FileList`.

## v0.6.2 (2026-12-23)

Accessibility fixes found by new automated checks: contrast, visible focus, a button without a name. No API changes.

### Fixes

- `CommandTrigger` keeps its accessible name on narrow screens. Its text was removed with `display: none`, which left a button with only an icon and no name.
- `ruta:toasts-clear` also removes toasts shown just before it in the same script. Before, they came back.
- Pressed buttons keep readable labels: `Destructive` buttons darken instead of lightening in the dark theme, and toned buttons use a lighter pressed tint with a solid border. A pressed `Destructive` button now looks pressed with a pointer too.
- The currency sign in `Money` is less faded, so it has enough contrast in every tone.
- Placeholders have enough contrast in the light theme (4.5:1 or more; before, 3.95:1).
- The focus ring of tabs, linked stats and, on narrow screens, section navigation is drawn inside the item. Before, the container cut it off.
- The command palette shows that its search field has focus.
- Docs: the `Label` of a `Menu` with `Text` or `Trigger` must include the visible text.

### Tooling

- Browser tests run axe-core against the showcase in both themes, on wide and narrow screens, with overlays open, in Ukrainian and with hover, focus and pressed states forced. They check that focus is visible and compute the contrast that axe cannot, and cover every module of the runtime script.
- Visual regression tests: `make visual-test` compares the showcase with golden screenshots in a pinned container, and CI runs it on every pull request.

## v0.6.1 (2026-12-23)

The sidebar sticks again. No API changes.

### Fixes

- The sidebar stays in place while a long page scrolls. Before, `inset: auto` reset its `top: 0`, so it scrolled away and left an empty strip.

## v0.6.0 (2026-12-23)

Fixes from a design and accessibility review: Windows high-contrast mode, scroll lock under dialogs, keyboard in menus, phones. Dialogs and menus animate in and out. No API changes; a few components look different.

### Changes

- `Switch` sits before its label, like `Checkbox`, so the controls of a form line up in one column. Before, it was pushed to the far end of the row.
- `Callout` drops its colored border; the tint carries the tone.
- The current sidebar item is marked by its fill only, without the extra bar at the window edge.
- Dialogs, their backdrop and menus fade in and out; with motion allowed they also slide a little. The close transition keeps them in the top layer until it ends.

### Fixes

- Windows high-contrast mode: `Switch` is visible, and the chosen segment, tab, tile, sidebar and tab bar item, pressed toggle button, highlighted option and menu item use the system highlight colors. A link-styled button no longer shows a stray border.
- The page under a modal dialog or the phone navigation drawer no longer scrolls.
- `Menu` moves focus to the first item when it opens and supports ArrowDown, ArrowUp, Home and End.
- A `Card` with `Flush` and no head no longer leaves a strip above its table.
- The top bar never widens the page on a phone: the breadcrumbs shrink first, and controls that still do not fit move to a second row.

### Tooling

- `make browser-test` checks the showcase in headless Chrome (chromedp, its own module in `tools/browsertest`): forced colors, scroll lock under dialogs, menu keys, narrow screens. CI runs it on every push and pull request.

## v0.5.0 (2026-12-23)

Components keep a `class` passed in `Attrs`, a stray attribute is gone from `Input`, and a new guide shows how to fit ruta to an app. No breaking changes.

### Fixes

- A `class` in `Attrs` (and `TriggerAttrs`, `IconAttrs`, item `Attrs`) joins the component's own classes. Before, the element got two `class` attributes and browsers kept only ruta's.
- `Input` no longer renders a stray `else` attribute; a search field with its own `Autocomplete` sets it once.

### Docs

- Customizing guide: component tokens, cascade layers and their pitfalls, select, form spacing, a checklist.

## v0.4.0 (2026-12-23)

New form fields, script events for toasts, dialogs and themes, and typed constants in place of strings. Most of it comes from moving a real application onto ruta.

### Breaking changes

- Fixed sets of values are named string types with constants: `IconName`, `InputType`, `ButtonType`, `Autocomplete`, `Inputmode`, `Align`, `Justify`, `CSSModule`, and `Event` and `Modifier` in `ds`. String literals still compile. Convert string variables (`ruta.IconName(name)`) or, better, use the constants.
- `ds.On` takes `Event` and `Modifier`: `ds.On(ds.Click, …, ds.Prevent)`, `ds.Debounce(300*time.Millisecond)`.
- `NotificationList` takes `NotificationsMenuProps`, the same props as the menu, instead of a panel ID and items.
- `Locale` has new fields. A custom locale must fill them; start from a shipped one.

### New components

- `PhoneInput`: country prefix, digit grouping and a length check. `PhoneFormat.Normalize` does the same on the server.
- `RadioGroup` as a list, a segmented control or tiles, and `CheckboxGroup`.
- `EmojiInput`, `FileInput` and `CopyField`.
- `FieldRow` keeps short related fields on one line, also in a dialog.
- `MapPin`, a map marker for lists and previews.
- `ThemeToggle`, the theme switch as one icon button.
- `Confirm` asks before a form submits or a switch turns off.

### Improvements

- `Menu` takes a custom `Trigger`, a `Head` and `TriggerAttrs`; `MenuItem.Current` marks the active choice.
- `Button.Tone` tints a set of equal answers, such as votes.
- `Input` supports `InputSearch` with an icon, `InputMonth` and `InputColor`.
- `Checkbox` and `Switch` have `LabelHidden` and `UncheckedValue`.
- `TagsInput` splits on lines only with `TagSplitLines`, for phrases that contain commas.
- `TabItem.Icon` marks a tab's state after its label.
- `FilterBar` leaves empty fields out of the URL and takes its labels from the locale.
- A `Combobox` with `Bind` follows its signal when it changes from outside.
- Notifications can open through a POST form (`OpenAction`), so the server can mark them read.
- The side navigation scrolls the current page into view.
- Script events: `ruta:toast`, `ruta:toasts-clear`, `ruta:confirm`, `ruta:theme` and `ruta:theme-change`. `ruta:navigate` lets a client router take over navigation from the command palette and from dialogs with `CloseHref`.
- `ruta lint --baseline` fails only on new findings, so an application with raw markup can adopt it step by step.

### Fixes

- `Combobox`: a second click on the field or the chevron closes the list.
- `Dialog`: only the body scrolls. Focus starts on the first field and stays put if you are already typing.
- `Toast`: the timer keeps the time left after a pause, and closing a toast returns focus.
- `Table`: stacked labels follow `colspan`, and empty cells are hidden.
- `DateRange` has room for a full date in a filter bar.
- The `hidden` attribute hides every component.
- Large icon buttons are square.

## v0.3.0 (2026-12-21)

Found while moving a real application onto ruta.

- AppShell renders the sidebar once; on phones it opens as a popover drawer (Esc, click outside). No duplicated navigation, ids or landmarks.
- AppShell: `Attrs` on the root; `TabBar` replaces the drawer on phones; tab labels truncate instead of running together.
- `<main>` and its plain wrappers (Datastar scopes, unstyled divs) own the vertical rhythm; page head and section margins reset there.
- `button.r-nav-item` for actions such as sign-out in the sidebar foot.
- Fix: `--r-shadow-layer` never applied (light-dark() around a whole shadow). New `--r-scrim` token.
- Fix: crumb separator on phones, menu button aligned with the page edge, skip-link shadow.
- Guide: how to layer an existing stylesheet's element resets under ruta components.

## v0.2.0 (2026-12-21)

AppShell: collapsible navigation groups (`NavItem.Children`), breadcrumbs (`Crumbs`) and a bottom tab bar on phones (`TabBar`, `TabBarLabel`). New locale field `Breadcrumbs`.

## v0.1.0 (2026-12-21)

First release: templ components for Datastar apps (actions, forms, pickers, overlays, navigation, content, app shell and app controls), CSS in cascade layers with tokens and light/dark themes, a small typed runtime, the `ruta` CLI (`docs`, `lint`, `icons`) and docs in English and Ukrainian.
