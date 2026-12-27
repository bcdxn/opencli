# Generation Helpers
.PHONY: gen-docs
gen-docs:
	@go run cmd/ocli/main.go gen docs \
		--format markdown \
		--out ./docs \
		ocli.ocs.yaml
	@go run cmd/ocli/main.go gen docs \
		--format html-embed \
		--out ./web/public \
		ocli.ocs.yaml
	@go run cmd/ocli/main.go gen docs \
		--format man \
		--out ./docs \
		ocli.ocs.yaml
	mkdir -p build && mv docs/ocli.ocs.1 build/ocli.1

.PHONY: gen-examples
gen-examples:
	@go run cmd/ocli/main.go gen docs \
		--format markdown \
		--out ./examples/docs \
		./examples/petstore-cli.ocs.yaml
	@go run cmd/ocli/main.go gen docs \
		--format markdown \
		--out ./examples/docs \
		./examples/pleasantries-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework yargs \
		--out ./examples/code/yargs/pleasantries/src \
		./examples/pleasantries-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework yargs \
		--out ./examples/code/yargs/petstore/src \
		./examples/petstore-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework cobra \
		--out ./examples/code/cobra/pleasantries/internal \
		./examples/pleasantries-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework cobra \
		--out ./examples/code/cobra/petstore/internal \
		./examples/petstore-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework urfavecli \
		--out ./examples/code/urfavecli/pleasantries/internal \
		./examples/pleasantries-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework urfavecli \
		--out ./examples/code/urfavecli/petstore/internal \
		./examples/petstore-cli.ocs.yaml

# Generate all of the code in the repo; typically a good idea to run this right after go mod tidy
.PHONY: generate
generate:
	go generate ./...
	cp ./spec.schema.json ./validate/spec.schema.json
	cp ./spec.schema.json ./web/src/spec.schema.json
	$(MAKE) gen-docs
	$(MAKE) gen-examples

.PHONY: test-generated-examples
test-generated-examples:
	@cd ./examples/code/cobra/petstore && go mod tidy && GOWORK=off go test ./...
	@cd ./examples/code/urfavecli/petstore && go mod tidy && GOWORK=off go test ./...
	@cd ./examples/code/cobra/pleasantries && go mod tidy && GOWORK=off go test ./...
	@cd ./examples/code/urfavecli/pleasantries && go mod tidy && GOWORK=off go test ./...

# The yargs example is TypeScript, so it needs Node (and `make generate` first, like the Go examples).
.PHONY: test-generated-examples-yargs
test-generated-examples-yargs:
	@cd ./examples/code/yargs/petstore && npm install && npm test

version = $(shell git describe --tags HEAD)

.PHONY: update-schema-version
update-schema-version:
	go run ./internal/genschema \
		-schema ./spec.schema.json \
		-out ./spec/schema_version_gen.go \
		-update-documents \
		-document-root .
	$(MAKE) generate

.PHONY: test
test: gen-examples
	@echo Running tests...
	@go test ./...
	@$(MAKE) test-generated-examples
	@$(MAKE) test-generated-examples-yargs

# Generate the ocli CLI using latest ocli CLI code and OCS yaml file
.PHONY: gen-ocli
gen-ocli:
	@go run cmd/ocli/main.go gen cli \
		--framework cobra \
		--out ./internal/cli \
		./ocli.ocs.yaml

.PHONY: release
release: gen-docs gen-examples
	@echo "building OpenCLI version $(version)"
	@goreleaser release --clean --skip=publish

.PHONY: clean
clean:
	rm -rf dist

.PHONY: all
all: test release

.PHONY: copy-wasm-exec
copy-wasm-exec:
	cp -f "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/public/wasm_exec.js

.PHONY: build-wasm
build-wasm: copy-wasm-exec generate
	GOOS=js GOARCH=wasm go build -o web/public/opencli.wasm ./cmd/wasm/main.go

.PHONY: build-ui
build-ui: build-wasm gen-docs
	cp ./examples/petstore-cli.ocs.yaml ./web/public/petstore-cli.ocs.yaml
	cp ./spec.schema.json ./web/src/spec.schema.json
	cd web && npm ci && npm run build

# Warning: local/manual regression testing ahead
.PHONY: gen-scratch-clis
gen-scratch-clis:
	@go run cmd/ocli/main.go gen cli \
		--framework yargs \
		--out ./scratch/yargs/src \
		./examples/petstore-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework cobra \
		--out ./scratch/cobra/internal \
		./examples/petstore-cli.ocs.yaml
	@go run cmd/ocli/main.go gen cli \
		--framework urfavecli \
		--out ./scratch/urfavecli/internal \
		./examples/petstore-cli.ocs.yaml
