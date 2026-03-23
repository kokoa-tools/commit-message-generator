BIN := cmg
PREFIX ?= /usr/local/bin

.PHONY: build install clean

build:
	go build -o $(BIN) .

install: build
	sudo install -m 755 $(BIN) $(PREFIX)/$(BIN)
	@echo "Installed $(BIN) to $(PREFIX)/$(BIN)"

clean:
	rm -f $(BIN)
