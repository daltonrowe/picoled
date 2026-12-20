TINYGO ?= tinygo
TARGET ?= pico
PORT   ?= /dev/ttyACM0
OUT    ?= build/picoled.uf2

.PHONY: build flash monitor test vet sim lsp clean client-test

build:
	mkdir -p build
	$(TINYGO) build -target=$(TARGET) -o $(OUT) .

flash:
	$(TINYGO) flash -target=$(TARGET) .

monitor:
	$(TINYGO) monitor -port $(PORT)

# Host-side tests for the hardware independent packages.
test:
	go test ./...

vet:
	go vet ./...

# Run the terminal simulator (no board needed).
sim:
	go run .

# Regenerate .vscode/settings.json so gopls understands the tinygo target.
lsp:
	@mkdir -p .vscode
	@$(TINYGO) info -json -target $(TARGET) | go run ./tools/lsp > .vscode/settings.json
	@echo wrote .vscode/settings.json

clean:
	rm -rf build

# Node client tests (runs the simulator end to end).
client-test:
	cd client/node && npm test
