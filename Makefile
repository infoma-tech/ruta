.PHONY: generate vet test js-check check showcase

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

showcase:
	go run ./cmd/showcase
