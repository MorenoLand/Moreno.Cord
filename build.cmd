@echo off
set CGO_ENABLED=1
go build -tags nolibopusfile -ldflags "-s -w -H=windowsgui -extldflags=-static" -o bin\Moreno.Cord.exe .
