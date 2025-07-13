#!/bin/bash

echo "[*] Running go fmt..."
go fmt ./...

echo "[*] Running go vet..."
go vet ./...

echo "[*] Building..."
go build ./src/cmd/main.go || exit 1

echo "[✓] All checks passed."
