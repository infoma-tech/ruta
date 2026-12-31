.PHONY: generate vet test js-check check browser-test visual-image visual-test visual-update showcase screenshots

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
	cd tools/browsertest && go test -count=1 -timeout 20m ./...

# Screenshots of the showcase compared with tools/browsertest/testdata/visual.
# Chrome and fonts decide the pixels, so both targets run in the container of
# tools/browsertest/Dockerfile. VISUAL_PLATFORM=linux/amd64 runs it as CI does.
VISUAL_PLATFORM ?=
VISUAL_IMAGE = ruta-visual:local$(if $(VISUAL_PLATFORM),-$(notdir $(VISUAL_PLATFORM)))
VISUAL_CACHE = ruta-visual-cache$(if $(VISUAL_PLATFORM),-$(notdir $(VISUAL_PLATFORM)))
VISUAL_RUN = docker run --rm --init --shm-size=1g \
	$(if $(VISUAL_PLATFORM),--platform $(VISUAL_PLATFORM)) \
	--user "$$(id -u):$$(id -g)" \
	-v "$(CURDIR):/src" -v $(VISUAL_CACHE):/cache \
	$(VISUAL_IMAGE) go test -count=1 -run '^TestVisual$$' .

visual-image:
	docker build --load $(if $(VISUAL_PLATFORM),--platform $(VISUAL_PLATFORM)) -t $(VISUAL_IMAGE) - < tools/browsertest/Dockerfile

visual-test: visual-image
	rm -rf tools/browsertest/visual-output
	$(VISUAL_RUN)

visual-update: visual-image
	rm -rf tools/browsertest/visual-output tools/browsertest/testdata/visual
	$(VISUAL_RUN) -args -visual.update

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
