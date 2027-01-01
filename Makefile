GOROOT := $(shell go env GOROOT)
WASM_EXEC := $(firstword $(wildcard $(GOROOT)/lib/wasm/wasm_exec.js $(GOROOT)/misc/wasm/wasm_exec.js))
PORT ?= 8080

.PHONY: build test wasm-test bench serve clean

build: web/wisp.wasm web/wasm_exec.js

web/wisp.wasm: $(shell find cmd internal -name '*.go')
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o $@ ./cmd/wisp

web/wasm_exec.js:
	cp "$(WASM_EXEC)" $@

test:
	go vet ./...
	go test -race ./...

# Runs the compiled wasm in Node and drives the same API the page uses.
wasm-test: build
	node tests/wasm-api.cjs

bench:
	go test -run '^$$' -bench . -benchmem ./...

serve: build
	@echo "→ http://localhost:$(PORT)"
	python3 -m http.server $(PORT) --directory web

clean:
	rm -f web/wisp.wasm web/wasm_exec.js
