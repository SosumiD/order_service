#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
export PATH="$(go env GOPATH)/bin:$PATH"
protoc -I . --go_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. proto/status.proto
