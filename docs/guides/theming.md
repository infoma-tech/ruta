---
title: Theming
category: Guide
summary: Tokens, light and dark, brand schemes and overriding styles.
---
## Tokens

All styling reads CSS custom properties named `--r-*`: neutrals (`--r-bg`, `--r-surface`, `--r-fg`…), brand (`--r-brand`, `--r-on-brand`, `--r-brand-soft`, `--r-brand-text`), status (`--r-danger-text`, `--r-danger-soft`…), type scale, spacing, radius, control heights. Colors are written with `light-dark()`, so the light and dark value of a token sit on one line and cannot drift apart.

## Light and dark

`Head` sets `data-theme` before first paint from the saved choice or the system preference. `ThemeSwitch` changes and stores it.

## Brand schemes

A brand scheme is a block of token overrides under a `data-brand` attribute. ruta ships `smereka` (deep spruce green). Write your own the same way:

```css
[data-brand=acme] {
	--r-brand: light-dark(#7a2e8f, #d9a6e6);
	--r-on-brand: light-dark(#fff, #1d0c22);
	--r-brand-soft: light-dark(#f4e9f7, #3a1f42);
	--r-brand-text: light-dark(#6a2380, #e3bdec);
}
```

Check text contrast (4.5:1) and control boundaries (3:1) in both themes.

## Fonts

The default is the system font stack. To use your own, add `@font-face` rules and set `--r-font`. Ship a real medium (500) weight: without it, labels and buttons collapse into regular or bold and the hierarchy flattens.

## Overriding

ruta's CSS lives in `@layer ruta.*`. Any unlayered CSS of yours wins without `!important` or extra specificity. Prefer changing tokens over overriding component rules. [Customizing](customizing.md) covers component tokens, common pitfalls and a checklist.

That cuts both ways: an unlayered reset such as `* { padding: 0 }` or `a { color: inherit }` also beats every ruta component and strips their spacing and colors. Put element-wide defaults of an existing stylesheet into ruta's base layer, so they sit under the components:

```css
@layer ruta.base {
	* { box-sizing: border-box; margin: 0; padding: 0; }
	a { color: inherit; text-decoration: none; }
}
```
