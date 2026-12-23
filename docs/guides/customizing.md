---
title: Customizing
category: Guide
summary: Fit ruta to your app without breaking components: tokens, layers, select, form spacing.
---
Change as little as you can, and change it as high up as you can. The levels below go from safe to risky; reach for the next one only when the previous one cannot do the job.

## 1. Global tokens

Every component reads `--r-*` custom properties (see [Theming](theming.md)). Overriding a token changes every component that uses it, in both themes, and survives ruta upgrades.

```css
:root {
	--r-font: "Inter", system-ui, sans-serif;
	--r-radius-md: .375rem;
	--r-control-h: 2.5rem;
}
```

Write colors with `light-dark()`, so each token keeps a light and a dark value on one line:

```css
:root {
	--r-bg: light-dark(hsl(40 20% 97%), hsl(30 8% 9%));
	--r-border-strong: light-dark(hsl(30 8% 55%), hsl(30 6% 46%));
}
```

`light-dark()` only takes colors. For anything else that differs between themes, such as a whole shadow, use the theme attribute:

```css
[data-theme=dark] { --r-shadow-layer: 0 16px 40px -12px rgb(0 0 0 / .8); }
```

## 2. Component tokens

Some components read a token of their own and fall back to a global one. Set it on the component, on a container, or on `:root`:

| Token | Default | Used by |
|---|---|---|
| `--r-input-bg` | `--r-surface` | inputs, select, textarea, combobox |
| `--r-input-radius` | `--r-radius-md` | inputs, select, textarea, combobox |
| `--r-button-radius` | `--r-radius-md` | buttons |
| `--r-card-bg` | `--r-surface` | `Card` |
| `--r-card-radius` | `--r-radius-lg` | `Card` |
| `--r-dialog-width` | `32rem` | `Dialog` |
| `--r-field-row-min` | `11rem` | `FieldRow` columns |

```css
.settings { --r-input-bg: var(--r-bg); }
```

## 3. Your own classes next to ruta

For layout around components, write your own classes on your own elements. Do not restyle ruta's internals from outside.

## 4. Overriding `r-*` classes

Possible, not recommended: class names and inner markup may change between minor releases, and an override also bypasses the token that the next release may add for exactly your case. If you need it, open an issue asking for a component token.

## Cascade layers

ruta's CSS lives in `@layer ruta.reset, ruta.tokens, ruta.base, ruta.components, ruta.utilities`. Any CSS outside a layer beats every layer, whatever its specificity. That makes overrides easy and makes old app styles dangerous: a bare element rule in your stylesheet wins over every ruta component.

Rules that break ruta when left unlayered:

- `* { margin: 0; padding: 0 }` strips the padding of buttons, inputs and cards.
- `input[type=checkbox] { appearance: none; … }` breaks `Switch` and `Checkbox`.
- `select { appearance: none }` turns off the customizable select and brings back the system picker.
- `input, select { border: …; height: … }` overrides field borders and control heights.
- `a { color: inherit }` removes link and button colors.

Move such element defaults into ruta's base layer, so they sit under the components:

```css
@layer ruta.base {
	* { box-sizing: border-box; margin: 0; padding: 0; }
	a { color: inherit; text-decoration: none; }
	input[type=checkbox] { accent-color: var(--r-brand); }
}
```

If a rule must stay unlayered, exclude ruta's elements from it:

```css
input[type=checkbox]:not(.r-switch, .r-checkbox) { … }
```

Style ruta components through tokens or with your own classes, never with bare `select`, `input` or `button` selectors in unlayered CSS.

## Brands

A brand is a block of token overrides under `[data-brand=<name>]` (see [Theming](theming.md#brand-schemes)). To switch it:

- server side: render `data-brand="<name>"` on `<html>`;
- client side: set `document.documentElement.dataset.brand` and store the name in `localStorage` under `ruta-brand`. The `Head` script reapplies it before first paint on the next load.

## Select

`Select` renders a native `<select class="r-select">`. In browsers with `appearance: base-select`, ruta styles the button and the list (`::picker(select)`, `::picker-icon`, `option::checkmark`). Elsewhere you get the system list with ruta's field border and chevron: it works and looks native. To change the list, use tokens (`--r-surface`, `--r-border`, `--r-radius-md`); do not set `appearance` yourself.

## Form spacing

A ruta field (`Input`, `Select`, `TextArea`…) has no outer margin. Spacing between fields comes from the container: `FormGrid`, `FieldRow` or `Stack`. Put fields in one of them instead of adding margins:

```templ
@ruta.FormGrid() {
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "name", Label: "Name"}})
	@ruta.Input(ruta.InputProps{FieldProps: ruta.FieldProps{Name: "email", Label: "Email"}, Type: ruta.InputEmail})
}
```

While an app migrates, its old forms and ruta forms can live side by side: keep the old form's spacing rules scoped to the old form's class, so they never reach `.r-field`.

## Attrs and class

`Attrs` adds attributes to a component's main element (the root, or the `<input>` of a field). A `class` in `Attrs` is added to the component's own classes, so `Attrs: templ.Attributes{"class": "wide"}` renders `class="r-card wide"`. Use it to hook your layout and tests onto a component, not to restyle it: change appearance through tokens. ruta v0.4.0 and earlier dropped such a class.

## Before and after

Before, an app restyles fields by element and breaks ruta's select and switch:

```css
input, select { border: 1px solid #ccc; border-radius: 2px; appearance: none; }
```

After, the same look through tokens, with nothing overridden:

```css
:root {
	--r-border-strong: light-dark(hsl(0 0% 60%), hsl(0 0% 45%));
	--r-input-radius: 2px;
}
```

## Checklist

After a change, check in both themes and on a phone:

- Field and control borders reach 3:1 against the background; text reaches 4.5:1.
- The focus ring is visible on buttons, fields, links and menu items.
- `Select`, `Switch`, `Checkbox` and `Combobox` still look and work like in the [showcase](https://ruta.infoma.tech).
- Fields keep their spacing in `FormGrid` and dialogs.
- `ruta lint` reports nothing new.
