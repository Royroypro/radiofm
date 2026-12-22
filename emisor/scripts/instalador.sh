#!/usr/bin/env bash
# Arma el instalador de Windows de Club25 Emisor desde Linux (NSIS dentro de Docker):
#   build/dist/Club25Emisor-Instalador-<versión>.exe
#
# Uso (desde cualquier carpeta):
#   emisor/scripts/instalador.sh VERSION club25-emisor.exe ffmpeg.exe
#
# Puente Jazler (componente opcional) se compila aquí mismo con el Go de este equipo
# (~/.local/go; sin CGO) y queda también en build/bin/puente-jazler.exe.
#
# - club25-emisor.exe: el compilado en Windows (wails build; ver README) o el de una versión ya
#   publicada (data/emisor/<id>/club25-emisor.exe en el servidor).
# - ffmpeg.exe: el build fijado en scripts/get-ffmpeg.ps1 (BtbN n8.1.3, el de Club25 Estudio; RTSP,
#   SRT, NVENC/QSV/AMF). BtbN borra sus autobuilds viejos: si ya no se descarga, use la copia
#   verificada que el servidor publica para Estudio (data/uploads/estudio/tools/ffmpeg-<versión>/,
#   SHA-256 en data/uploads/estudio/manifest.json).
#
# En Windows, con NSIS instalado, sirve el mismo .nsi (ver el encabezado de instalador.nsi).
# El resultado se publica en Superadmin → Club25 Emisor → «Instalador».
set -euo pipefail
if [ $# -ne 3 ]; then
  sed -n '2,17p' "$0"; exit 2
fi
version=${1#v}
exe=$(realpath "$2")
ffmpeg=$(realpath "$3")
here=$(cd "$(dirname "$0")" && pwd)
root=$(dirname "$here")
goroot=${GOROOT_HOST:-$HOME/.local/go}
mkdir -p "$root/build/bin"
(cd "$root" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$goroot/bin/go" build -trimpath \
  -ldflags "-s -w -H windowsgui -X main.Version=$version" -o build/bin/puente-jazler.exe ./cmd/puente-jazler)
puente="$root/build/bin/puente-jazler.exe"
for f in "$exe" "$ffmpeg"; do
  [ "$(head -c2 "$f")" = "MZ" ] || { echo "no es un ejecutable de Windows: $f" >&2; exit 1; }
done
[[ ${version} =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "versión inválida: $version (use 1.6.0)" >&2; exit 1; }

out="Club25Emisor-Instalador-$version.exe"
mkdir -p "$root/build/dist"
# Imagen con NSIS (se construye una vez y queda en caché).
if ! docker image inspect club25-nsis >/dev/null 2>&1; then
  printf 'FROM debian:bookworm-slim\nRUN apt-get update && apt-get install -y --no-install-recommends nsis && rm -rf /var/lib/apt/lists/*\n' |
    docker build -t club25-nsis -
fi
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$root:/src:ro" -v "$root/build/dist:/out" \
  -v "$exe:/in/club25-emisor.exe:ro" -v "$ffmpeg:/in/ffmpeg.exe:ro" -v "$puente:/in/puente-jazler.exe:ro" \
  -w /src/scripts club25-nsis \
  makensis -V2 -DVERSION="$version" -DEXE=/in/club25-emisor.exe -DFFMPEG=/in/ffmpeg.exe -DPUENTE=/in/puente-jazler.exe \
    -DOUT="/out/$out" -DICON=/src/build/windows/icon.ico instalador.nsi
ls -lh "$root/build/dist/$out"
sha256sum "$root/build/dist/$out"
