---
title: Розкладка форми
category: Forms
covers: FormGrid, FieldRow, FormActions
summary: Сітка полів зручної для читання ширини, рядок коротких повʼязаних полів і одне місце для дій форми.
---
## Коли

- `FormGrid` розкладає поля у дві колонки, коли є місце, і в одну на вузькому екрані; ширину обмежує `--r-form-width` (42rem). Текстові області, прапорці й дії займають увесь рядок.
- `FieldRow` тримає в одному рядку два-три короткі повʼязані поля: «з» і «до», кількість і одиницю. Вміщається в діалог, де `FormGrid` переходить в одну колонку. Поля стають одне під одним, коли кожне було б вужчим за `--r-field-row-min` (11rem).
- `FormActions` — рядок дій: головна дія остання, з кінцевого боку. Сторінки й діалоги мають однакову розкладку. `Start` містить небезпечну дію, відсунуту від «Зберегти».

## Ні

- Не розтягуйте форми на всю ширину вмісту: поле імені завширшки 1000px важко охопити поглядом.
- Не ставте «Зберегти» на одній сторінці ліворуч, а на іншій праворуч.
- Не ставте в один `FieldRow` неповʼязані поля: одну колонку заповнювати швидше.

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

```templ
@ruta.FieldRow() {
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "from", Label: "Діє з"}, Type: ruta.InputDate})
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "to", Label: "Діє до"}, Type: ruta.InputDate})
}
```
