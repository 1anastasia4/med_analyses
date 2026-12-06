#!/bin/bash
set -e
export PATH="/usr/local/go/bin:/usr/local/bin:$PATH"
export GOPATH=$(go env GOPATH)
export PATH="$GOPATH/bin:$PATH"
cd "$(dirname "$0")/.."
swag init -g services/data-service/cmd/main.go -o api/docs --parseDependency --parseInternal
echo "Swagger generated in api/docs"
