# Run from the core directory.
# Needs Go 1.27 or newer; the browser build also needs TinyGo (https://tinygo.org).

.PHONY: test wasm smoke cli

# Run the tests with the regular Go compiler.
test:
	go test ./...

# Build the validator for browsers and Node: dist/tessera.wasm and its loader.
wasm:
	mkdir -p dist
	tinygo build -no-debug -o dist/tessera.wasm -target wasm ./cmd/wasm
	cp "$$(tinygo env TINYGOROOT)/targets/wasm_exec.js" dist/wasm_exec.js

# Build, then check from Node that the build gives the expected answers.
smoke: wasm
	node cmd/wasm/smoke.mjs

# Build the command line validator for servers: dist/tessera.
cli:
	mkdir -p dist
	go build -trimpath -ldflags="-s -w" -o dist/tessera ./cmd/tessera
