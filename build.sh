#!/bin/sh
set -e
cd "$(dirname "$0")"
CGO_ENABLED=1 go build -tags nolibopusfile -ldflags "-s -w" -o bin/Moreno.Cord .
