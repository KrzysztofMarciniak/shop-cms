#!/bin/sh

cd /app

set -e

echo "Tidying up."
go mod tidy

echo "Generating Swagger docs..."

swag init -g src/cmd/main.go -o src/docs

cd /app

echo "Starting Air..."
exec air -c .air.toml
