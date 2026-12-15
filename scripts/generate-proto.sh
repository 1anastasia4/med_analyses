#!/bin/bash
set -e
export PATH="/usr/local/go/bin:/usr/local/bin:$PATH"
export GOPATH=$(go env GOPATH)
export PATH="$GOPATH/bin:$PATH"

cd "$(dirname "$0")/.."

# Generate for data-service
mkdir -p services/data-service/internal/pb/analytics/v1
protoc --proto_path=api \
  --go_out=services/data-service/internal/pb \
  --go_opt=paths=source_relative \
  --go-grpc_out=services/data-service/internal/pb \
  --go-grpc_opt=paths=source_relative \
  api/analytics.proto

# Generate for analytics-service
mkdir -p services/analytics-service/internal/pb/analytics/v1
protoc --proto_path=api \
  --go_out=services/analytics-service/internal/pb \
  --go_opt=paths=source_relative \
  --go-grpc_out=services/analytics-service/internal/pb \
  --go-grpc_opt=paths=source_relative \
  api/analytics.proto

echo "Proto generated for both services"
