.PHONY: wasm build serve clean

# Build WASM binary
wasm:
	GOOS=js GOARCH=wasm go build -o web/main.wasm ./cmd/wasm

# Copy wasm_exec.js runtime from Go installation
runtime:
	cp "$$(go env GOROOT)/misc/wasm/wasm_exec.js" web/

# Build everything
build: runtime wasm
	@echo "Build complete. Files are in web/"
	@ls -lh web/

# Serve locally for testing
serve: build
	@echo "Starting local server at http://localhost:8080"
	cd web && python3 -m http.server 8080

# Build original server binary
server:
	go build -o bin/server ./cmd/server

# Clean build artifacts
clean:
	rm -f web/main.wasm
	rm -f web/wasm_exec.js
	rm -f bin/server

# Development: build and serve in one command
dev: build serve
