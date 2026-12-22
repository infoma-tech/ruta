---
title: Примітиви розкладки
category: Layout
covers: Stack, Cluster, Grid
summary: Вертикальний стос, рядок із переносом і адаптивна сітка на шкалі відступів.
---
## Коли

Розташовуйте компоненти без вбудованих стилів:

- `Stack` — вертикально, з рівними проміжками.
- `Cluster` — рядок кнопок, бейджів чи фільтрів із переносом; `Justify: ruta.JustifyBetween` розсуває групи.
- `Grid` — стільки колонок ширини `Min` (`sm`, `md`, `lg`), скільки вміщається.

`Gap` — крок шкали відступів (1–8, по 4px).

## Ні

- Не пишіть `style="display:flex;gap:…"`. Якщо розкладка повторюється, їй місце в компоненті.

## Приклад

```templ
@ruta.Cluster(ruta.StackProps{Justify: ruta.JustifyBetween}) {
	@ruta.Badge(ruta.BadgeProps{Tone: ruta.Info}) { Нове }
	@ruta.Button(ruta.ButtonProps{Size: ruta.Small}) { Призначити }
}
```
