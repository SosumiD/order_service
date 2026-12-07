.PHONY: run test cover vet build check up down proto
run:
	go run ./cmd/api
up:
	docker compose up --build --wait
down:
	docker compose down
proto:
	bash scripts/generate-proto.sh
test:
	go test ./...
cover:
	go test ./internal/service/... -cover
vet:
	go vet ./...
build:
	go build ./...
check: test cover vet build
