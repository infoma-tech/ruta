---
title: Pickers
category: Forms
covers: Combobox, ComboboxList, TagsInput, EmojiInput, DateRange
summary: Type-to-filter combobox, tag input, emoji field and a paired date range with native date fields.
---
## Use

- `Combobox` picks one value from a long list by typing to filter: accounts, people, tariffs. It follows the ARIA combobox pattern (arrow keys, Enter, Escape, `aria-activedescendant`); the list renders in the top layer, so a dialog or a scrolling table never clips it. The chosen value is submitted under `Name`; the visible text is not. For long lists set `SearchURL` and `SearchSignal` to search on the server: typing updates the signal and runs `@get(SearchURL)`, and the server patches the list with `ComboboxList`. With `Bind` the chosen value goes to a Datastar signal, and the field text follows the signal when it changes from outside (a dialog opened for another record).
- `ComboboxList` renders the options of a `Combobox`. A server-search endpoint patches it by id (`ID+"-list"`) with the matching options. It is usually used through `Combobox`; use it directly only when a server template supplies the list.
- `TagsInput` collects several short values: tags, e-mails, plate numbers. Enter, a comma or leaving the field adds the typed value; Backspace in the empty field removes the last one; pasting a comma-separated list adds them all. The server reads the values as `r.Form[Name]` (one hidden input per tag). For phrases that may contain commas (answer options), set `Split: TagSplitLines`: only Enter and new lines end a value.
- `EmojiInput` is a short field for one emoji (a category icon, a map marker) with a picker of `Choices` beside it. Choosing fills the field (a `Bind` signal follows) and returns focus to it; typing or pasting any emoji still works.
- `DateRange` is a pair of native date fields, "from" and "to", grouped under one label. Each bounds the other (the end cannot come before the start). Native date fields give every platform its own picker and full keyboard support; the displayed format follows the browser's locale.

## Do

- Give `Combobox` a real `Label` and a stable field id; use `Placeholder` for format hints, not as the label.
- For long lists prefer server search (`SearchURL` + `SearchSignal`) over shipping every option to the browser.
- Use `TagsInput` for a small, bounded set of values; for a large controlled vocabulary use a `Combobox`.
- Offer a short, relevant set in `EmojiInput.Choices` (one or two rows), not every emoji.
- Keep the two date fields' names distinct (`FromName`/`ToName`) and set `Min`/`Max` when the range has business limits.

## Don't

- Don't filter a `Combobox` with a Datastar request the URL does not reflect, unless the list is a view of the same filters.
- Don't put free-form text into `TagsInput` when the value must come from a fixed list; use a `Combobox` or a select.
- Don't use `DateRange` for a single date; a native `Input` with `Type: ruta.InputDate` is simpler.

## Accessibility

- `Combobox` is a single `combobox` with `aria-expanded`, `aria-controls` and `aria-activedescendant` managed by `ruta.js`; the list is a `listbox` of `option` elements, and the visible label is linked through the field shell.
- `EmojiInput`'s picker button has an accessible name and `aria-expanded`; the picker is a native popover (Esc and outside click close it), arrow keys, Home and End move between choices, and the current emoji is marked `aria-pressed`.
- `TagsInput` labels the list with the field label, gives each remove button an accessible name ("Remove {value}"), and keeps the typed input labelled by the field shell.
- `DateRange` uses a `fieldset`/`legend` so both dates share one accessible name; each date field is named "From"/"To" from the locale (read by screen readers, not shown) and carries `min`/`max` bounds that `ruta.js` keeps in step.

## Example

```templ
@ruta.Combobox(ruta.ComboboxProps{
	FieldProps: ruta.FieldProps{Name: "resident", Label: "Resident"},
	Options: []ruta.Option{{Value: "1", Label: "Maria Petrenko"}, {Value: "2", Label: "Vasyl Sydorenko"}},
	Value:  "1",
	Placeholder: "Type a name",
})

@ruta.TagsInput(ruta.TagsInputProps{
	FieldProps: ruta.FieldProps{Name: "tags", Label: "Tags"},
	Values:      []string{"billing", "urgent"},
	Placeholder: "Add a tag",
	Suggestions: []string{"billing", "urgent", "contract"},
})

@ruta.DateRange(ruta.DateRangeProps{
	Label:     "Period",
	FromName:  "from",
	ToName:    "to",
	FromValue: "2026-01-01",
	ToValue:   "2026-01-31",
	Min:       "2026-01-01",
	Max:       "2026-12-31",
	Hint:      "Both dates are inclusive.",
})
```