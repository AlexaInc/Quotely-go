.PHONY: build run dev docker-build docker-run compose-up compose-down release clean test fmt vet tidy

GO=CGO_ENABLED=0 go
LDFLAGS=-ldflags="-s -w"

build:
	$(GO) build $(LDFLAGS) -o bin/quotlylite .
run: build
	./bin/quotlylite
dev:
	go run .

docker-build:
	docker build -t quotlylite-go:latest .
docker-run:
	docker run --rm -p 7860:7860 -e BOT_TOKEN=$(BOT_TOKEN) -e TG_API_ID=$(TG_API_ID) -e TG_API_HASH=$(TG_API_HASH) quotlylite-go:latest
compose-up:
	docker compose up --build -d
compose-down:
	docker compose down

release:
	GOOS=linux GOARCH=amd64   $(GO) build $(LDFLAGS) -o dist/quotlylite-linux-amd64       .
	GOOS=linux GOARCH=arm64   $(GO) build $(LDFLAGS) -o dist/quotlylite-linux-arm64       .
	GOOS=darwin GOARCH=amd64  $(GO) build $(LDFLAGS) -o dist/quotlylite-darwin-amd64      .
	GOOS=darwin GOARCH=arm64  $(GO) build $(LDFLAGS) -o dist/quotlylite-darwin-arm64      .
	GOOS=windows GOARCH=amd64 $(GO) build $(LDFLAGS) -o dist/quotlylite-windows-amd64.exe .
	GOOS=windows GOARCH=arm64 $(GO) build $(LDFLAGS) -o dist/quotlylite-windows-arm64.exe .
	cd dist && sha256sum * > SHA256SUMS

clean:
	rm -rf bin/ dist/
test:
	go test ./...
fmt:
	go fmt ./...
vet:
	go vet ./...
tidy:
	go mod tidy