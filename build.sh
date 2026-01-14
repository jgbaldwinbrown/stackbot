#!/bin/sh
set -e

GOOS=linux GOARCH=amd64 go build -o stackship-linux
GOOS=linux GOARCH=arm64 go build -o stackship-linux
GOOS=windows GOARCH=amd64 go build -o stackship-windows.exe
GOOS=darwin GOARCH=arm64 go build -o stackship-macos-arm64
GOOS=darwin GOARCH=amd64 go build -o stackship-macos-amd64
