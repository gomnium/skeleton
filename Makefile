.DEFAULT_GOAL := verify
.PHONY: verify fmt-check vet test test-race integration build generated-check coverage
verify:
	@bash internal/scripts/check.sh all
fmt-check:
	@bash internal/scripts/check.sh fmt
vet:
	@bash internal/scripts/check.sh vet
test:
	@bash internal/scripts/check.sh test
test-race:
	@bash internal/scripts/check.sh race
integration:
	@bash internal/scripts/check.sh integration
build:
	@bash internal/scripts/check.sh build
generated-check:
	@bash internal/scripts/check.sh generated
coverage:
	@bash internal/scripts/check.sh coverage

.PHONY: test-tools
test-tools:
	@go test ./internal/tooling/testreport ./internal/tooling/healthcheck -count=1
	@bash internal/scripts/pin-dependencies-test.sh

.PHONY: frontend
frontend: locale-publish
	cd ../vue && npm install && npm run build:lib
	cd frontend && npm install --install-links=false && npm run build
	test -s frontend/dist/assets/app/main.js
	test -s frontend/dist/assets/app/style.css

.PHONY: deps pin-dependencies dev-api dev-ui
deps:
	@bash internal/scripts/checkout-dependencies.sh

pin-dependencies:
	@bash internal/scripts/pin-dependencies.sh

tmp/bin/air:
	@mkdir -p tmp/bin
	GOBIN="$(CURDIR)/tmp/bin" go install github.com/air-verse/air@v1.67.4

dev-api: tmp/bin/air
	GOMNIUM_ORIGIN=http://127.0.0.1:5173 ./tmp/bin/air -c .air.toml

dev-ui:
	cd frontend && npm run dev

.PHONY: locale-publish
locale-publish:
	go run ./internal/tooling/publishlocale
