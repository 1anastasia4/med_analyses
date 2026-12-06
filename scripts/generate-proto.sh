#!/bin/bash
set -e
export PATH="/usr/local/go/bin:/usr/local/bin:$PATH"
export GOPATH=$(go env GOPATH)
export PATH="$GOPATH/bin:$PATH"
cd "$(dirname "$0")/.."
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       api/proto/analytics/v1/analytics.proto
echo "Proto generated"
