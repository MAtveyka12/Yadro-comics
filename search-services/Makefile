lint: protolint golint

protobuf:
	protoc --go_out=. --go_opt=paths=source_relative \
               --go-grpc_out=. --go-grpc_opt=paths=source_relative \
               proto/words/words.proto
	protoc --go_out=. --go_opt=paths=source_relative \
               --go-grpc_out=. --go-grpc_opt=paths=source_relative \
               proto/update/update.proto
	protoc --go_out=. --go_opt=paths=source_relative \
               --go-grpc_out=. --go-grpc_opt=paths=source_relative \
               proto/search/search.proto

protolint:
	protolint .

golint:
	golangci-lint run -E gocritic -v ./...

.PHONY: unit test

UNIT_TEST_PACKAGES=$(shell go list ./... | grep -v 'yadro.com/course/proto')

unit:
	@echo "Running unit tests..."
	@go test -v -coverprofile cover.out $(UNIT_TEST_PACKAGES)
	@go tool cover -html cover.out -o cover.html
	@echo "Coverage report generated: cover.html"

test: unit

.PHONY: mocks

mocks:
	@echo "Generating mocks..."
	mockgen -source=words/internal/service/words_service.go -destination=words/internal/service/mock/words_service.go -package=mock
	mockgen -source=api/core/ports.go -destination=api/core/mock/ports.go -package=mock
	mockgen -source=search/core/ports.go -destination=search/core/mock/ports.go -package=mock
	mockgen -source=update/core/ports.go -destination=update/core/mock/ports.go -package=mock
	mockgen -source=api/adapters/rest/api.go -destination=api/adapters/rest/mock/api.go -package=mock
	@echo "Mocks generated successfully"