# ruta

[![Tests](https://img.shields.io/github/actions/workflow/status/infoma-tech/ruta/ci.yml?branch=main&label=tests&logo=github)](https://github.com/infoma-tech/ruta/actions/workflows/ci.yml?query=branch%3Amain)
[![Go Reference](https://pkg.go.dev/badge/github.com/infoma-tech/ruta.svg)](https://pkg.go.dev/github.com/infoma-tech/ruta)
[![Release](https://img.shields.io/github/v/release/infoma-tech/ruta?sort=semver)](https://github.com/infoma-tech/ruta/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/infoma-tech/ruta)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

**Accessible UI components for server-rendered Go apps, built with [templ](https://templ.guide) and [Datastar](https://data-star.dev). No Node, no build step: `go get` and render.**

ruta gives each interface pattern one component, with accessibility enforced in code, tokens for every visual decision, and a small runtime that leans on the platform: native `<dialog>`, `popover`, invoker commands, `light-dark()`.

**[Live demo](https://ruta.infoma.tech)** · [Getting started](docs/guides/getting-started.md) · [Components](#components) · [Screenshots](#screenshots) · [API reference](https://pkg.go.dev/github.com/infoma-tech/ruta) · [Releases](https://github.com/infoma-tech/ruta/releases)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/overview-dark.png">
  <img src="docs/images/overview-light.png" alt="The ruta showcase: app shell with side navigation, page heading, buttons and callouts">
</picture>

```templ
@ruta.PageHead(ruta.PageHeadProps{Title: "Tariffs", Actions: addTariff()})
@ruta.Card(ruta.CardProps{Flush: true}) {
	@ruta.Table(ruta.TableProps{Caption: "Tariffs", CaptionHidden: true, Stack: true}) {
		…
	}
}
```

## Why ruta

- **You write Go, not a frontend toolchain.** CSS and JS ship inside the module and are served by `ruta.Assets()`. There is no Tailwind, bundler or `node_modules` in your project.
- **Mistakes fail in tests, not in production.** A dialog without a title or an icon button without a label returns an error instead of rendering inaccessible markup, and `ruta lint` flags raw `<dialog>`, `<select>` or `<table>` that should be a component.
- **Interactive without a SPA.** Dialogs, comboboxes, toasts and filters work with plain HTML forms and get richer with Datastar signals and server-sent events.
- **Your styles win.** Everything sits in cascade layers, so one unlayered rule in your stylesheet overrides ruta without `!important`.
- **Ready for agents.** `ruta docs` gives coding agents the same short usage pages people read, and `AGENTS.md` lists the conventions.

## Features

- **50+ components**: app shell, forms and pickers, dialogs, menus, toasts, tables, filter bar, command palette and layout primitives; [the full list is below](#components).
- **Accessible by construction.** Components refuse to render without the props accessibility depends on (icon button label, dialog title, table caption, confirmation verb) and return `ruta.ErrMissingProp`.
- **Typed, no magic strings.** Every fixed set of values is a constant: `ruta.InputSearch`, `ruta.ButtonSubmit`, `ruta.IconPlus`, `ruta.AutocompleteTel`, `ds.Click`, `ds.Debounce(300*time.Millisecond)`. Typos fail to compile.
- **Datastar-native.** Every component takes `Attrs`; package `ds` builds Datastar v1 attributes; dialogs bind to signals.
- **Localized.** Text the components render comes from a `ruta.Locale` in the request context. English and Ukrainian ship with the library.
- **Themeable.** Tokens are CSS custom properties written with `light-dark()`. Light and dark themes, two brand schemes (blue, the default, and `smereka`), and your own as a block of overrides.
- **Modular, low-specificity CSS.** One file per component group, each in a `@layer ruta.*` cascade layer and using `@scope` where it styles descendants. Your unlayered CSS always wins. Load the bundle or only the modules you need.
- **Small, safe runtime.** Typed ES modules (checked with `tsc --checkJs --strict`), no globals, no HTML sinks, same-origin navigation only, CSP-friendly. Version-pinned imports, cached as immutable.
- **Docs for people and agents.** `ruta docs` prints short usage pages in your language; `ruta lint` keeps raw markup out of your templates.

## Screenshots

Every screenshot comes from the showcase (`make screenshots`) and follows your GitHub theme. Try the components yourself in the [live demo](https://ruta.infoma.tech): switch theme, brand and language in the top bar.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/split-view-dark.png">
  <img src="docs/images/split-view-light.png" alt="Split view: a list of requests with an unread row, and the open request with its files">
</picture>

| Forms | Pickers |
| --- | --- |
| <picture>   <source media="(prefers-color-scheme: dark)" srcset="docs/images/forms-dark.png">   <img src="docs/images/forms-light.png" alt="Form fields with hint, error, password reveal, checkbox and switch"> </picture> | <picture>   <source media="(prefers-color-scheme: dark)" srcset="docs/images/pickers-dark.png">   <img src="docs/images/pickers-light.png" alt="Combobox open with filtered options, and a date range"> </picture> |
| **Dialog** | **Command palette** |
| <picture>   <source media="(prefers-color-scheme: dark)" srcset="docs/images/dialog-dark.png">   <img src="docs/images/dialog-light.png" alt="Modal dialog with a form"> </picture> | <picture>   <source media="(prefers-color-scheme: dark)" srcset="docs/images/command-palette-dark.png">   <img src="docs/images/command-palette-light.png" alt="Command palette filtering actions"> </picture> |
| **Tables** | **Feedback** |
| <picture>   <source media="(prefers-color-scheme: dark)" srcset="docs/images/tables-dark.png">   <img src="docs/images/tables-light.png" alt="Table with filter, statuses, amounts and pagination"> </picture> | <picture>   <source media="(prefers-color-scheme: dark)" srcset="docs/images/feedback-dark.png">   <img src="docs/images/feedback-light.png" alt="Callouts in four tones and an empty state"> </picture> |
| **Tree** | |
| <picture>   <source media="(prefers-color-scheme: dark)" srcset="docs/images/tree-dark.png">   <img src="docs/images/tree-light.png" alt="Tree of buildings and entrances with collapsed rows, counters and the current row"> </picture> | |

## Components

Every component has a usage page in English and Ukrainian (`ruta docs <page>`), and the showcase renders all of them live.

### Layout

| Component | What it does |
| --- | --- |
| [AppShell, CenteredPage, Head, SkipLink, ThemeSwitch, ThemeToggle](docs/components/app-shell.md) | Document head and the application frame: side navigation that keeps the current page in view, top bar with a search field, skip link, light/dark/system switch, full or as one icon button. `CenteredPage` for signing in. |
| [SplitView, PaneHead](docs/components/split-view.md) | A list and the open record side by side, each with its own scrolling; one pane at a time where both do not fit. The pane head shows actions for ticked rows. |
| [PageHead, Section](docs/components/page-head.md) | The page heading (h1) and section headings, with actions. |
| [Card](docs/components/card.md) | Bordered surface for one group of content, with optional title and actions. |
| [Stack, Cluster, Grid](docs/components/layout.md) | Vertical stack, wrapping row and responsive grid on the spacing scale. |
| [Hint, Stat, StatGroup, NotificationsMenu, CommandPalette, SectionLayout](docs/components/app-controls.md) | Dismissible hints that remember "Got it", key figures, the notification bell with live count and list, a Ctrl+K / ⌘K command palette, settings-style layout with a section menu. |

### Actions

| Component | What it does |
| --- | --- |
| [Button, IconButton, ToggleButton](docs/components/button.md) | Runs an action; with `Href`, navigates while looking like a button. Icon buttons require a label; toggle buttons expose `aria-pressed`; `Tone` tints a set of equal answers; `Compact` leaves only the icon on phones. |
| [ConfirmButton, ConfirmHost](docs/components/confirm-button.md) | Submits its form only after the user confirms in a dialog that names the action; `Confirm` does the same for a whole form or for turning a switch off. |

### Forms

| Component | What it does |
| --- | --- |
| [Input, PhoneInput, CopyField, FileInput, TextArea, Select, RadioGroup, Checkbox, CheckboxGroup, Switch](docs/components/forms.md) | Labelled fields with hint and error, wired for accessibility. Password fields can reveal their value; phone fields keep the country prefix, group digits as you type, check the length and send the full number; `CopyField` shows a token with a copy button; `FileInput` as a field or a paperclip button; radio groups as a list, a segmented control or tiles, with an amount at the end of an option or a result bar under it; `Select` is a native `<select>` styled with `appearance: base-select` where supported. |
| [Combobox, TagsInput, EmojiInput, DateRange](docs/components/picker.md) | Type-to-filter combobox (local options or server search, bindable to a signal), tag input with suggestions (tokens or comma-safe phrases), an emoji field with a picker, and a paired date range on native date fields. |
| [FormGrid, FieldRow, FormActions](docs/components/form-layout.md) | Field grid with a readable width, a row of short related fields, and one place for form actions. |
| [FilterBar](docs/components/filter-bar.md) | Search and filters above a list, with the state in the URL; applies as the user types, keeps focus after the reload and leaves empty fields out of the URL. |

### Content

| Component | What it does |
| --- | --- |
| [Table](docs/components/table.md) | Data table with a named scroll region and an optional card layout on phones. |
| [List, ListRow](docs/components/list.md) | Rows that open a record: title, two lines of text, time and marks, with unread and current states and checkboxes for bulk actions. |
| [FileList](docs/components/file-list.md) | Stored files with icon, size, link and an optional remove button. |
| [DescriptionList](docs/components/description-list.md) | Label–value pairs for the details of an object. |
| [Badge](docs/components/badge.md) | Short status of an object, colored by role. |
| [MapPin](docs/components/map-pin.md) | A map marker in a category color with an emoji (out-of-order ring, alarm pulse), with markup a map library can reuse so lists match the map. |
| [Money](docs/components/money.md) | An amount with tabular digits and a smaller currency symbol. |
| [Kbd, ShortcutList](docs/components/kbd.md) | Keys to press, in text and as a list of keyboard shortcuts. |
| [Icon](docs/components/icon.md) | Inline stroke icons by name, sized to the text. |

### Navigation

| Component | What it does |
| --- | --- |
| [Tabs, Pagination](docs/components/tabs.md) | Link-based tabs and view switches, and server-side pagination. |
| [Tree](docs/components/tree.md) | Links inside links (folders, categories, buildings): collapsed rows are remembered, each row can have a counter and actions, and rows, or anything else on the page, can be dragged onto them. |
| [Stepper](docs/components/stepper.md) | Progress through a multi-step form or process. |

### Overlays and feedback

| Component | What it does |
| --- | --- |
| [Dialog](docs/components/dialog.md) | Modal window on the native `<dialog>`, opened by a signal, a button or a route. |
| [Menu](docs/components/menu.md) | Dropdown of actions on the native popover, anchored to its trigger, with an optional custom trigger, a header and a marked current item. |
| [Toast, ToastRegion](docs/components/toast.md) | Short message about the result of an action, rendered by the server, pushed over SSE or shown from script (`ruta:toast`). |
| [Callout](docs/components/callout.md) | Message in the flow of the page: explanation, warning or error about a section. |
| [EmptyState](docs/components/empty-state.md) | What an empty list or section shows, and the first step out of it. |

## Tools

- **`ruta docs`** prints the usage pages above in your language, for people and coding agents.
- **`ruta lint`** finds raw markup in your templates that a ruta component replaces (`<dialog>`, `<select>`, `<input>`, `<table>`, `confirm()`) and inline styles. A baseline lets an existing app adopt it in CI at once and fail only on new findings.
- **`showcase`** ([live demo](https://ruta.infoma.tech)) serves every component with its variants, in both themes and both locales; `make screenshots` turns it into the images in this README.
- **Package `ds`** builds Datastar v1 attributes (`ds.On`, `ds.Bind`, `ds.Signals`, …) as typed `templ.Attributes`.

## Guides

- [Getting started](docs/guides/getting-started.md): install, serve assets, first page.
- [Principles](docs/guides/principles.md): the nine rules every component follows.
- [Theming](docs/guides/theming.md): tokens, light and dark, brand schemes, your own overrides.
- [Customizing](docs/guides/customizing.md): fit ruta to your app safely: component tokens, cascade layers, select, form spacing, a checklist.
- [Datastar](docs/guides/datastar.md): attributes from package `ds`, common patterns, when not to use signals.
- [Localization](docs/guides/localization.md): built-in English and Ukrainian, adding a language.

## Quick start

```sh
go get github.com/infoma-tech/ruta
```

```go
mux.Handle(ruta.AssetPrefix, http.StripPrefix(ruta.AssetPrefix, ruta.Assets()))
```

```templ
<html lang={ ruta.LocaleFrom(ctx).Lang }>
	<head>@ruta.Head(ruta.HeadProps{Title: title})</head>
	<body>
		@ruta.AppShell(ruta.AppShellProps{Nav: nav}) {
			{ children... }
		}
	</body>
</html>
```

Then read [Getting started](docs/guides/getting-started.md) and [Principles](docs/guides/principles.md).

## Documentation

```sh
go run github.com/infoma-tech/ruta/cmd/ruta docs              # list pages
go run github.com/infoma-tech/ruta/cmd/ruta docs dialog --lang uk
go doc github.com/infoma-tech/ruta.DialogProps                # properties
go run github.com/infoma-tech/ruta/cmd/showcase               # every component, live
```

Pages live in [docs/components](docs/components) and [docs/guides](docs/guides). English is canonical; translations sit next to the original as `<page>.<lang>.md`. See [Localization](docs/guides/localization.md).

## Browser support

ruta targets current evergreen browsers (Baseline 2025). It uses `@layer`, `@scope`, `light-dark()`, `:user-invalid`, popover, anchor positioning and `<dialog>`, and polyfills invoker commands and `closedby`. Customizable `<select>` and `field-sizing` enhance where supported and fall back to native behaviour elsewhere.

Datastar evaluates expressions with `Function`, so pages that use it need `'unsafe-eval'` in `script-src`. ruta's own runtime needs no eval; its one inline script is allowed with `ruta.ThemeInitCSPHash()`.

## Releases

See the [changelog](CHANGELOG.md). Until v1.0.0, a minor version can contain breaking changes.

## Contributing

Bug reports, ideas and pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) first; it explains how to run the checks and what every change includes.

## License

MIT. Datastar (`assets/datastar.js`) is MIT-licensed by its authors; the icons follow Lucide (ISC).

If ruta saves you time, a ⭐ helps other Go developers find it.
