---
title: Form fields
category: Forms
covers: Input, PhoneInput, CopyField, FileInput, TextArea, Select, RadioGroup, Checkbox, CheckboxGroup, Switch
summary: Labelled fields with hint and error, wired for accessibility.
---
## Use

- `Input` for one line: text, email, tel, number, password (`Reveal` adds a show-password toggle), search (with a search icon, no autocomplete), date and time, and color (`InputColor`: the native picker shown as a swatch).
- `PhoneInput` for a phone number: the country prefix (`Format: ruta.PhoneUkraine`) is fixed before the field, and typing groups the digits ("50 123 45 67"). Pasted or autofilled numbers in any form ("+380 50…", "050-…") are reduced to the national digits; an incomplete number shows an error after the person leaves the field and blocks the submit. The form sends the full number ("+380501234567"). Without script it sends the digits as typed, so normalise on the server with `Format.Normalize`. `Bind` ties it to a Datastar signal; a number the signal sets is grouped too. For a login, set `Autocomplete: ruta.AutocompleteUsername` so password managers pair it with the password.
- `TextArea` for several lines; it grows with its content.
- `Select` to pick one of a few known options. With `Placeholder` and `Required` the form cannot be sent without a choice.
- `RadioGroup` picks one of a few options that are all worth seeing at once. `RadioList` (default) stacks them with optional descriptions; `RadioSegmented` joins two to four short options into one control (theme: system, light, dark); `RadioTiles` lays them out as equal tiles, two per row on a phone. `Leading` puts a swatch or an icon before an option's label. `Bind` ties the choice to a Datastar signal.
- `CheckboxGroup` names a set of related checkboxes (events to send, permissions) with one legend; put `Checkbox` components inside.
- `Checkbox` for yes/no that is saved with the form; `Switch` for on/off settings. `UncheckedValue` submits a value while unchecked too.

Every field takes `Name`, `Label`, `Hint`, `Error`, `Required`, `Disabled` (`FieldProps`). `ID` defaults to `Name`. `Bind` ties the value to a Datastar signal instead of `Value`.

## Do

- Set `Autocomplete` and `Inputmode` for phone, email, one-time codes and addresses, so phones show the right keyboard and browsers can fill the field.
- Put format rules in `Hint`, not in the placeholder: a placeholder disappears as soon as the user types.
- Return server validation messages in `Error`.
- Show a token, URL or secret the user must take away in a `CopyField`: one button copies it, and it falls back to selecting the text.
- Pick files with `FileInput`; in a message composer use `Variant: ruta.FileButton`, a quiet button with a paperclip.
- In a table row whose column header says what a `Switch` toggles, set `LabelHidden`: the label stays for screen readers.

## Don't

- Don't write raw `<input>`, `<textarea>` or `<select>` in pages.
- Don't use a placeholder as the label. For a search box with no visible label, set `LabelHidden`.
- Don't put a `Switch` in a form if the change applies immediately without saying so in its description.

## Accessibility

- Fields refuse to render without `Label`.
- `RadioGroup` is a `fieldset` named by its `legend`; options are native radios, so arrow keys move the choice. Segmented and tile options keep the radio in place, invisible, and show its focus ring on the option.
- `PhoneInput` reads the prefix to screen readers through `aria-describedby`, and its format error is tied to the field and marked `aria-invalid`.
- `Hint` and `Error` are linked with `aria-describedby`; `Error` sets `aria-invalid`.
- `Select` is a native select: on browsers with `appearance: base-select` it gets a styled picker, elsewhere the platform list. Keyboard and screen readers work everywhere.
- Inputs use at least 16px text on touch devices, so iOS does not zoom.

## Example

```templ
@ruta.FormGrid() {
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "phone", Label: "Phone", Required: true,
		Hint: "Used to sign in."}, Type: ruta.InputTel, Autocomplete: ruta.AutocompleteTel, Inputmode: ruta.InputmodeTel})
	@ruta.Select(ruta.SelectProps{FieldProps: ruta.FieldProps{Name: "unit", Label: "Unit"},
		Placeholder: "Choose…", Options: units, Value: t.Unit})
	@ruta.Switch(ruta.CheckProps{Name: "active", Label: "Active", Description: "Used for new invoices.", Checked: t.Active})
}
```
