# ruta — repository guide

ruta is a public design-system library. Never commit internal links, hostnames, product names of private applications or other private context.

## Layout

- `*.templ` — components, one file per group (`button`, `content`, `form`, `picker`, `overlay`, `nav`, `filter`, `app`, `list`, `tree`, `document`, `icons`). `*_templ.go` is generated: run `make generate`, never edit it.
- `ruta.go`, `locale.go`, `assets.go` — shared types, locales, asset serving.
- `ds/` — Datastar attribute helpers.
- `assets/css/` — one stylesheet module per component group; the list and bundle order is `CSSModules` in `assets.go`.
- `assets/js/` — runtime ES modules; `ruta.js` is the entry. `assets/datastar.js` is vendored.
- `docs/` — usage pages (`components/`, `guides/`), English plus `<page>.<lang>.md` translations, embedded by package `docs`.
- `cmd/ruta` — CLI (`docs`, `lint`, `icons`). `cmd/showcase` — every component on one page.

## Component rules

- No magic strings: a prop or parameter with a fixed set of values is a named string type with exported constants (`Tone`, `InputType`, `IconName`, `ds.Event`), the zero value being the default. Free text, URLs and signal names stay `string`.
- One `Props` struct per component; the zero value renders the default. Content is children; extra slots are `templ.Component` fields; `Attrs templ.Attributes` lands on the root element.
- If accessibility depends on a prop, render `missing(...)` without it (returns `ErrMissingProp`) and test that in `TestRequiredPropsRefuseToRender`.
- Text a component renders itself comes from `LocaleFrom(ctx)`. Add the field to `Locale` and to every shipped locale; `TestLocalesAreComplete` checks it.
- Every exported component is listed in some docs page's `covers`; `TestEveryComponentIsDocumented` checks it.
- Color means a role (`Tone`); no decorative color.

## CSS rules

- Every rule sits in a `@layer ruta.*` layer: `tokens`, `reset`, `base`, `components`, `utilities`.
- Class names start with `r-`; private custom properties with `--_`; public ones with `--r-`. Component-level tuning tokens use `var(--r-<component>-<prop>, <default>)`.
- Use `@scope (.r-x) to (.r-x)` (or another lower bound) when a module styles descendant elements, so styles stop at nested content.
- Values come from tokens. No raw colors outside `tokens.css`.
- A new module must be added to `CSSModules`; `TestEveryCSSModuleIsListedAndLayered` checks it.

## JS rules

- Plain ES modules, `// @ts-check` with JSDoc, no build step. `make js-check` runs `tsc --strict` through Bun.
- Each module exports `init()`; `ruta.js` calls them. Use `onElement` from `dom.js` for elements that may arrive later.
- No `innerHTML`, `eval`, string timers or other sinks (`TestRuntimeAvoidsUnsafeSinks`). Text goes in with `textContent`. Navigation targets go through `sameOriginURL`.
- No globals on `window`.

## Docs rules

- English pages are canonical and short: Use, Do, Don't, Accessibility, Example. Properties stay in godoc.
- Translations keep `category` and `covers` and translate the rest.
- Comments and godoc are in English.
- The README is the front page on GitHub: every component, tool and guide is listed there. A new component, a new prop that adds a capability (server search, signal binding) or a new tool updates its row in the same change. A visible change to a component reruns `make screenshots` (images in `docs/images`, light and dark, plus `social-preview.png`, which is uploaded by hand in GitHub Settings → Social preview). Keep the badges at the top working and the CONTRIBUTING checklist in step with these rules.

## Releases

Write the section in `CHANGELOG.md` first, breaking changes on top, then tag `vX.Y.Z` and publish a GitHub release with the same text.

## Before you push

```sh
make check
make browser-test
make visual-test
```

`make check` regenerates templ, vets, runs the Go tests, type-checks the JS and lints the showcase. `make browser-test` runs `tools/browsertest` (its own Go module, chromedp) against the showcase in headless Chrome: forced colors, dialogs, menu keys, narrow screens, every module of the runtime script, and axe-core accessibility checks in both themes. Behavior that lives in CSS or `assets/js` gets a test there; markup gets one in `ruta_test.go`.

`make visual-test` compares screenshots of the showcase (every section, the open dialog, menu and command palette, the first desktop and phone screen, the full-page split view and sign-in; light and dark) with the goldens in `tools/browsertest/testdata/visual`. It needs Docker, because Chrome and fonts are pinned in `tools/browsertest/Dockerfile`; `make browser-test` skips it. A failure writes the actual and diff images to `tools/browsertest/visual-output`. When a change in appearance is intended, run `make visual-update`, look at every changed image, and commit the goldens with the change.
