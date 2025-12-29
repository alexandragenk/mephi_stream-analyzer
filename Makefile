.PHONY: fmt test build run docker-build compose-up compose-down clean

fmt:
	gofmt -w .

test:
	go test ./...

build:
	mkdir -p bin
	go build -o bin/service ./cmd/service

run:
	go run ./cmd/service

docker-build:
	docker build -t stream-analyzer .

compose-up:
	docker compose up --build

compose-down:
	docker compose down -v

clean:
	rm -rf bin
