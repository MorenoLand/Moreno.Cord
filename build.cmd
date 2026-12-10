@echo off
set CGO_ENABLED=1
if not exist build\deps\librnnoise.a (
	for /f "delims=" %%i in ('where gcc') do (
		mkdir build\deps 2>nul
		copy /y "%%~dpi..\..\ucrt64\include\rnnoise.h" build\deps >nul
		copy /y "%%~dpi..\..\ucrt64\lib\librnnoise.a" build\deps >nul
	)
)
go build -tags nolibopusfile -ldflags "-s -w -H=windowsgui -extldflags=-static" -o bin\Moreno.Cord.exe .
