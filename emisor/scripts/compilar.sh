#!/usr/bin/env bash
# Compila Club25 Emisor para Windows desde Linux (con CGO, para «Audio de la PC»):
#   build/bin/club25-emisor.exe
#
# Uso: emisor/scripts/compilar.sh VERSION      (por ejemplo 1.6.1)
#
# Usa Docker con el compilador de Windows (mingw-w64; la imagen club25-mingw se construye sola), el Go
# de este equipo (~/.local/go) y Wails CLI v2.17.1 (se instala en ~/go/bin si falta). No necesita Node.
# El .exe solo depende de KERNEL32 y msvcrt (vienen en Windows). Después: scripts/instalador.sh.
set -euo pipefail
[ $# -eq 1 ] || { sed -n '2,9p' "$0"; exit 2; }
version=${1#v}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "versión inválida: $version" >&2; exit 1; }
root=$(cd "$(dirname "$0")/.." && pwd)
goroot=${GOROOT_HOST:-$HOME/.local/go}
export PATH=$goroot/bin:$PATH
wails=$(command -v wails || echo "$HOME/go/bin/wails")
[ -x "$wails" ] || GOBIN=$HOME/go/bin go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
if ! docker image inspect club25-mingw >/dev/null 2>&1; then
  printf 'FROM debian:bookworm-slim\nRUN apt-get update && apt-get install -y --no-install-recommends gcc-mingw-w64-x86-64 g++-mingw-w64-x86-64 ca-certificates git && rm -rf /var/lib/apt/lists/*\n' |
    docker build -t club25-mingw -
fi
# La versión sale de wails.json (recursos del .exe) y de -ldflags (la que muestra y compara el programa).
sed -i -E "s/(\"productVersion\": *\")[0-9.]+/\1$version/" "$root/wails.json"
docker run --rm --user "$(id -u):$(id -g)" -e HOME=/tmp -e GOMODCACHE=/gomod -e GOCACHE=/tmp/gocache \
  -e GOTOOLCHAIN=local -e CGO_ENABLED=1 -e CC=x86_64-w64-mingw32-gcc -e CXX=x86_64-w64-mingw32-g++ \
  -v "$goroot":/usr/local/go:ro -v "$(go env GOMODCACHE)":/gomod -v "$wails":/usr/local/bin/wails:ro \
  -v "$root":/src -w /src club25-mingw sh -c "export PATH=/usr/local/go/bin:\$PATH &&
    wails build -clean -trimpath -skipbindings -platform windows/amd64 -ldflags '-X radioclub25/emisor/internal/ui.Version=$version'"
ls -l "$root/build/bin/club25-emisor.exe"
sha256sum "$root/build/bin/club25-emisor.exe"
