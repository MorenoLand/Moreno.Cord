@echo off
set CGO_ENABLED=1
set CGO_LDFLAGS=-static-libstdc++
gogio -target android -arch arm64,amd64 -minsdk 26 -appid land.moreno.cord -name Moreno.Cord -icon ui\assets\icon.png -tags nolibopusfile -o bin\Moreno.Cord.apk .
