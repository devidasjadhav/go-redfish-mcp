APP=redfish-server

.PHONY: build test test-integration test-race lint coverage docker-build

build:
	go build -o $(APP) .

test:
	go test ./...

test-integration:
	go test -tags integration ./...

test-race:
	go test -race ./...

lint:
	go vet ./...

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

docker-build:
	docker build -t go-redfish-mcp:latest .
