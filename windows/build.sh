#!/bin/sh
# Builds CloudPainting.exe from ../index.html. Needs only Go, on Windows (Git Bash), macOS or Linux.
set -e
cd "$(dirname "$0")"
cp ../index.html index.html
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o CloudPainting.exe .
ls -l CloudPainting.exe
