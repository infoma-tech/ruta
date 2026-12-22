---
title: Getting started
category: Guide
summary: Install ruta, serve its assets and render the first page.
---
## Install

```sh
go get github.com/infoma-tech/ruta
```

ruta needs templ v0.3 and ships Datastar v1 (skip it with `HeadProps.NoDatastar` if you bring your own).

## Serve the assets

```go
mux.Handle(ruta.AssetPrefix, http.StripPrefix(ruta.AssetPrefix, ruta.Assets()))
```

`ruta.AssetURL` adds a content hash, so the files are cached as immutable and change URL when they change.

## Set the locale

Components add a few words of their own (Close, Cancel, page ranges). Put a locale in the request context once, in middleware:

```go
ctx := ruta.WithLocale(r.Context(), ruta.Ukrainian)
```

## Render a page

```templ
templ Page(title string) {
	<!DOCTYPE html>
	<html lang={ ruta.LocaleFrom(ctx).Lang }>
		<head>
			@ruta.Head(ruta.HeadProps{Title: title})
		</head>
		<body>
			@ruta.AppShell(ruta.AppShellProps{Nav: nav(ctx)}) {
				@ruta.PageHead(ruta.PageHeadProps{Title: title})
				{ children... }
			}
		</body>
	</html>
}
```

## Read the docs from the terminal

```sh
go run github.com/infoma-tech/ruta/cmd/ruta docs            # list pages
go run github.com/infoma-tech/ruta/cmd/ruta docs button     # one page
go run github.com/infoma-tech/ruta/cmd/ruta docs button --lang uk
go doc github.com/infoma-tech/ruta.ButtonProps              # properties
```

## Keep pages on the system

`ruta lint ./views` fails on raw markup that bypasses components (inline `style=`, `<dialog>`, `<select>`, `<input>`, `<textarea>`). Run it in CI next to `templ generate`. In an app that already has raw markup, record it once with `ruta lint --baseline .ruta-lint --write-baseline ./views` and run `ruta lint --baseline .ruta-lint ./views` in CI: only new findings fail, and moving code around does not (the baseline counts findings per file and rule). Rewrite the baseline as pages move to components, so it only shrinks.
