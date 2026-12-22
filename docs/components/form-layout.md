---
title: Form layout
category: Forms
covers: FormGrid, FormActions
summary: Field grid with a readable width, and one place for form actions.
---
## Use

- `FormGrid` lays fields out in two columns when there is room and one when narrow, capped at `--r-form-width` (42rem). Text areas, checkboxes and actions span the full row.
- `FormActions` is the action row: the primary action last, on the trailing side. Pages and dialogs use the same layout. `Start` holds a destructive action kept away from Save.

## Don't

- Don't stretch forms to the full content width: a 1000px-wide name field is hard to scan.
- Don't put Save on the left on one page and on the right on another.

## Example

```templ
<form method="post" action="/tariffs">
	@ruta.FormGrid() {
		…fields…
		@ruta.FormActions(ruta.FormActionsProps{}) {
			@ruta.Button(ruta.ButtonProps{Href: "/tariffs"}) { Cancel }
			@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Type: ruta.ButtonSubmit}) { Save }
		}
	}
</form>
```
