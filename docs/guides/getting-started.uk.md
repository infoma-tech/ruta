---
title: Початок роботи
category: Guide
summary: Встановити ruta, роздавати її файли й відрендерити першу сторінку.
---
## Встановлення

```sh
go get github.com/infoma-tech/ruta
```

ruta потребує templ v0.3 і містить Datastar v1 (вимкніть його через `HeadProps.NoDatastar`, якщо підключаєте свій).

## Статичні файли

```go
mux.Handle(ruta.AssetPrefix, http.StripPrefix(ruta.AssetPrefix, ruta.Assets()))
```

`ruta.AssetURL` додає хеш вмісту: файли кешуються назавжди, а зміна вмісту дає новий URL.

## Локаль

Компоненти самі виводять кілька слів (Закрити, Скасувати, діапазон сторінок). Покладіть локаль у контекст запиту один раз, у middleware:

```go
ctx := ruta.WithLocale(r.Context(), ruta.Ukrainian)
```

## Перша сторінка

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

## Документація в терміналі

```sh
go run github.com/infoma-tech/ruta/cmd/ruta docs                 # список сторінок
go run github.com/infoma-tech/ruta/cmd/ruta docs button --lang uk
go doc github.com/infoma-tech/ruta.ButtonProps                   # властивості
```

## Тримати сторінки в системі

`ruta lint ./views` падає на ручній розмітці, що обходить компоненти (інлайн `style=`, `<dialog>`, `<select>`, `<input>`, `<textarea>`). Запускайте в CI поруч із `templ generate`. Якщо в застосунку вже є ручна розмітка, зафіксуйте її один раз через `ruta lint --baseline .ruta-lint --write-baseline ./views` і запускайте в CI `ruta lint --baseline .ruta-lint ./views`: падають лише нові порушення, а перенесення коду їх не створює (baseline рахує порушення за файлом і правилом). Перезаписуйте baseline, коли сторінки переходять на компоненти, щоб він лише зменшувався.
