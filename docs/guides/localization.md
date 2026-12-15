---
title: Localization
category: Guide
summary: Localize the words components render, and translate these docs.
---
## Component text

Components render a few strings of their own: Close, Cancel, Back, Next, the page range, the skip link, theme names. They come from a `ruta.Locale` in the request context:

```go
ctx = ruta.WithLocale(ctx, ruta.Ukrainian)
```

ruta ships `ruta.English` (the default) and `ruta.Ukrainian`. A locale is a plain struct, so adding a language is copying `ruta.English` and translating its fields:

```go
var Polish = func() ruta.Locale {
	l := ruta.English
	l.Lang = "pl"
	l.Close = "Zamknij"
	// …
	return l
}()
```

`Locale.FormatMinor` formats amounts with the locale's separators. Everything else on the page (labels, questions, empty states) is your text and is passed in as props.

To contribute a locale to ruta, add it to `locale.go`; the test suite checks that no field is empty.

## Documentation

Each page in `docs/components` and `docs/guides` is a markdown file. English is canonical (`button.md`); translations sit next to it (`button.uk.md`). The CLI and the showcase fall back to English when a page has no translation.

To translate a page:

1. Copy `<slug>.md` to `<slug>.<lang>.md`.
2. Translate `title`, `summary` and the body. Keep `category` and `covers` as they are. In code examples translate only user-facing strings.
3. Run `go test ./docs/...`: it checks front matter and that every translation has an English original.
