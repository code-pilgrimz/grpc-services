proto:
	buf generate

run:
	go run ./cmd/server

test:
	go test ./...
