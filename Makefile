.PHONY: build install clean

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -mod=vendor -o bin/hotspotz ./cmd/hotspotz

install:
	@echo "run: sudo install -m755 bin/hotspotz /usr/local/bin/"

clean:
	rm -rf bin/
