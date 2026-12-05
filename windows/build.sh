#!/bin/sh
# Baut die portable Windows-Version (Schul-Physiklabor.exe) aus ../index.html.
# Voraussetzung: Go ab 1.24. Optional llvm-windres zum Neuerzeugen des Programmsymbols.
set -e
cd "$(dirname "$0")"
cp ../index.html labor.html
# Symbol und Versionsinfo neu einbinden (nur nötig, wenn labor.ico oder res.rc geändert wurden):
# llvm-windres --target=pe-x86-64 res.rc -o rsrc_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H windowsgui" -o Schul-Physiklabor.exe .
echo "Fertig: windows/Schul-Physiklabor.exe"
