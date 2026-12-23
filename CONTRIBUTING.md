# Contributing to ruta

Thanks for helping. Bug reports, component requests and pull requests are all welcome.

## Report a bug or ask for a component

Open an [issue](https://github.com/infoma-tech/ruta/issues/new/choose). For a bug, include the component, the props you passed, the browser and what you expected to see. For a new component, describe the interface pattern and where you would use it.

## Set up

You need Go (the version in `go.mod`) and [Bun](https://bun.sh) for the JavaScript type check.

```sh
git clone https://github.com/infoma-tech/ruta
cd ruta
make showcase   # every component on one page, at http://localhost:7331
```

## Make a change

[AGENTS.md](AGENTS.md) holds the conventions every change follows: component props, CSS layers, the JavaScript rules and the docs format. In short, a change includes:

- the component or fix, with a test in `ruta_test.go` when its markup changes, and in `tools/browsertest` when the behavior lives in CSS or the runtime script (states, keyboard, scrolling, narrow screens);
- the usage page in `docs/components`, in English and Ukrainian;
- the README row, when the change adds a component, a capability or a tool;
- fresh screenshots (`make screenshots`) when a component looks different.

Before you push, run:

```sh
make check          # templ generate, vet, tests, JS type check, lint
make browser-test   # the showcase in headless Chrome (needs Chrome)
make visual-test    # screenshots compared with the goldens (needs Docker)
```

CI runs all three on every pull request.

### Visual tests

`make visual-test` compares screenshots of the showcase with the images in `tools/browsertest/testdata/visual`. Both it and `make visual-update` run in a container with a pinned Chrome and pinned fonts, so your installed browser doesn't matter. When the test fails, open the diff images in `tools/browsertest/visual-output` (in CI, the `visual-output` artifact): pixels that changed are red.

Update the goldens when you meant to change how something looks, when you add or change something on the showcase page, or when you change the Dockerfile:

```sh
make visual-update
```

Look at every image that changed before you commit it: the command accepts whatever the page shows, bugs included.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org): `feat(dialog): …`, `fix(select): …`, `docs: …`. Mark breaking changes with `!`, as in `feat!: …`.
