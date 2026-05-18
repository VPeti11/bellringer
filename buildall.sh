#!/bin/bash
rm -f bellringer
rm -f bellringer*.exe
go build
GOOS=windows GOARCH=386 go build
mv bellringer.exe bellringer_32.exe
GOOS=windows GOARCH=amd64 go build