---
title: Розкладка форми
category: Forms
covers: FormGrid, FormActions
summary: Сітка полів зручної для читання ширини й одне місце для дій форми.
---
## Коли

- `FormGrid` розкладає поля у дві колонки, коли є місце, і в одну на вузькому екрані; ширину обмежує `--r-form-width` (42rem). Текстові області, прапорці й дії займають увесь рядок.
- `FormActions` — рядок дій: головна дія остання, з кінцевого боку. Сторінки й діалоги мають однакову розкладку. `Start` містить небезпечну дію, відсунуту від «Зберегти».

## Ні

- Не розтягуйте форми на всю ширину вмісту: поле імені завширшки 1000px важко охопити поглядом.
- Не ставте «Зберегти» на одній сторінці ліворуч, а на іншій праворуч.

## Приклад

```templ
<form method="post" action="/tariffs">
	@ruta.FormGrid() {
		…поля…
		@ruta.FormActions(ruta.FormActionsProps{}) {
			@ruta.Button(ruta.ButtonProps{Href: "/tariffs"}) { Скасувати }
			@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Type: ruta.ButtonSubmit}) { Зберегти }
		}
	}
</form>
```
