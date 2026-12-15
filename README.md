# ruta

A design system for server-rendered Go applications built with [templ](https://templ.guide) and [Datastar](https://data-star.dev).

ruta gives each interface pattern one component, with accessibility enforced in code, tokens for every visual decision, and a small runtime that leans on the platform: native `<dialog>`, `popover`, invoker commands, `light-dark()`. No build step and no Node in your application: `go get` and render.

```templ
@ruta.PageHead(ruta.PageHeadProps{Title: "Tariffs", Actions: addTariff()})
@ruta.Card(ruta.CardProps{Flush: true}) {
	@ruta.Table(ruta.TableProps{Caption: "Tariffs", CaptionHidden: true, Stack: true}) {
		…
	}
}
```

## Features

- **35+ components**: buttons, fields, dialogs, menus, toasts, tables, tabs, filter bar, app shell and layout primitives.
- **Accessible by construction.** Components refuse to render without the props accessibility depends on (icon button label, dialog title, table caption, confirmation verb) and return `ruta.ErrMissingProp`.
- **Datastar-native.** Every component takes `Attrs`; package `ds` builds Datastar v1 attributes; dialogs bind to signals.
- **Localized.** Text the components render comes from a `ruta.Locale` in the request context. English and Ukrainian ship with the library.
- **Themeable.** Tokens are CSS custom properties written with `light-dark()`. Light and dark themes, two brand schemes (blue, the default, and `smereka`), and your own as a block of overrides.
- **Modular, low-specificity CSS.** One file per component group, each in a `@layer ruta.*` cascade layer and using `@scope` where it styles descendants. Your unlayered CSS always wins. Load the bundle or only the modules you need.
- **Small, safe runtime.** Typed ES modules (checked with `tsc --checkJs --strict`), no globals, no HTML sinks, same-origin navigation only, CSP-friendly. Version-pinned imports, cached as immutable.
- **Docs for people and agents.** `ruta docs` prints short usage pages in your language; `ruta lint` keeps raw markup out of your templates.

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

## Contributing

```sh
make check   # templ generate, vet, tests, JS type check, lint
```

See [AGENTS.md](AGENTS.md) for the conventions every change follows.

## License

MIT. Datastar (`assets/datastar.js`) is MIT-licensed by its authors; the icons follow Lucide (ISC).
