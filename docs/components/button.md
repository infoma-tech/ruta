---
title: Button
category: Actions
covers: Button, IconButton, ToggleButton
summary: Runs an action; with Href, navigates while looking like a button.
---
## Use

- `Button` for actions: save, send, create. The label is children.
- `Href` renders an `<a>`: use it when the button only takes the user to another page.
- `IconButton` when there is no room for text (table rows, toolbars).
- `ToggleButton` for an on/off state of one object (follow, pin, mute) where an icon says enough. Put it in the page header next to the object's other actions, not as a full-width button under its details.
- `Compact` leaves only the icon on phones, for the main action in a crowded top bar. The label stays the accessible name.
- For favorites use `IconStarFilled` with `IconOff: ruta.IconStar`: the star fills when pressed.

Variants, from strongest to quietest: `Primary`, `Secondary` (default), `Ghost`, `LinkStyle`. Destructive actions use `Destructive` (filled) or `DangerQuiet` (text only, for rows and menus).

`Tone` tints a default button with a role color, for a set of equal answers such as the votes For, Against and Abstain.

## Do

- Keep one `Primary` per screen. Everything else is `Secondary` or `Ghost`.
- Write the verb and, when useful, the object: "Issue invoices", "Add tariff".
- Set `Type: ruta.ButtonSubmit` on the button that sends a form. The default, `ButtonDefault`, renders `type="button"`, so other buttons never submit by accident.
- Use `Busy` with a Datastar indicator signal for actions that take time.

## Don't

- Don't use a button styled as a link and a link styled as a button for the same job on one page.
- Don't put a destructive action right next to Edit in a table row; move it into a `Menu`.
- Don't make a delete irreversible without `ConfirmButton`.
- Don't mark a delete with `Tone: ruta.Danger`; use `Destructive` or `DangerQuiet`.

## Accessibility

- `IconButton` will not render without `Label`. Name the object too: "Delete tariff Water", not "Delete": a screen reader lists all buttons of a page by name.
- Focus is a 2px ring in the brand color (danger buttons: danger color) on every variant.
- `ToggleButton` keeps one `Label` in both states; `aria-pressed` carries the state. `Hint` says what the current state gives and what a click does.

## Example

```templ
@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Type: ruta.ButtonSubmit, Icon: ruta.IconCheck}) {
	Save changes
}
@ruta.Button(ruta.ButtonProps{Href: "/tariffs/new", Icon: ruta.IconPlus}) {
	Add tariff
}
@ruta.IconButton(ruta.IconButtonProps{Icon: ruta.IconPencil, Label: "Edit tariff " + t.Name, Href: t.EditURL})
@ruta.Button(ruta.ButtonProps{Variant: ruta.Primary, Busy: "saving",
	Attrs: ds.Merge(ds.Indicator("saving"), ds.On(ds.Click, ds.Post("/save")))}) {
	Save
}
@ruta.ToggleButton(ruta.ToggleButtonProps{Label: "Follow ticket", Pressed: t.Following,
	Icon: ruta.IconEye, IconOff: ruta.IconEyeOff, Type: ruta.ButtonSubmit, Name: "following", Value: strconv.FormatBool(!t.Following),
	Hint: "Get notified about comments and status changes"})
```
