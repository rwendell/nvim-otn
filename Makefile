BINARY := otn
PKG := ./cmd/otn

.PHONY: build test install clean

build:
	go build -o $(BINARY) $(PKG)

test:
	go test ./...

install:
	go install $(PKG)

clean:
	rm -f $(BINARY)
