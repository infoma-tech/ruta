.PHONY: generate vet test js-check check browser-test showcase screenshots

generate:
	go tool templ generate

vet:
	go vet ./...

test:
	go test ./...

js-check:
	bunx -p typescript@5 tsc -p jsconfig.json

check: generate vet test js-check
	go run ./cmd/ruta lint --max-style 0 cmd/showcase
	git diff --exit-code -- '*_templ.go'

# Behaviour in a real browser (CSS states, keyboard, scrolling) against the
# showcase, in headless Chrome. Needs Chrome installed.
browser-test:
	cd tools/browsertest && go test -count=1 ./...

showcase:
	go run ./cmd/showcase

# README screenshots: starts the showcase, shoots light and dark into docs/images.
screenshots:
	cd tools/screenshots && bun install --silent
	go build -o /tmp/ruta-showcase ./cmd/showcase
	/tmp/ruta-showcase -addr localhost:7339 & pid=$$!; trap 'kill $$pid' EXIT; \
	for i in $$(seq 1 50); do curl -sf localhost:7339 >/dev/null && break; sleep 0.1; done; \
	SHOWCASE_URL=http://localhost:7339 bun tools/screenshots/shoot.mjs
	bun tools/screenshots/social.mjs
