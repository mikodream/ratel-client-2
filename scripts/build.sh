#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FRONTEND_DIR="$ROOT_DIR/vue-client"
OUTPUT_DIR="$ROOT_DIR/build"
GOCACHE_DIR="$ROOT_DIR/.gocache"
ZIG_CACHE_DIR="$ROOT_DIR/.zig-cache"
ZIG_BIN="${ZIG_BIN:-$(command -v zig || true)}"

TARGETS=("$@")
if [ "${#TARGETS[@]}" -eq 0 ]; then
  TARGETS=("$(go env GOOS)/$(go env GOARCH)")
fi

mkdir -p "$OUTPUT_DIR"
mkdir -p "$GOCACHE_DIR"
mkdir -p "$ZIG_CACHE_DIR"

pushd "$FRONTEND_DIR" >/dev/null
npm run build
popd >/dev/null

build_target() {
  local goos="$1"
  local goarch="$2"
  local out_name="ratel-workbench"
  local cc=""
  local cxx=""
  local -a build_cmd=(go build -o "$OUTPUT_DIR/$out_name" .)

  case "$goos/$goarch" in
    darwin/arm64)
      out_name="ratel-workbench-darwin-arm64"
      ;;
    darwin/amd64)
      out_name="ratel-workbench-darwin-amd64"
      ;;
    windows/amd64)
      out_name="ratel-workbench-windows-amd64.exe"
      build_cmd=(go build -buildmode=exe -ldflags "-H=windowsgui -extldflags=-Wl,--subsystem,windows" -o "$OUTPUT_DIR/$out_name" .)
      if [ -n "$ZIG_BIN" ]; then
        cc="$ZIG_BIN cc -target x86_64-windows-gnu"
        cxx="$ZIG_BIN c++ -target x86_64-windows-gnu"
      fi
      ;;
    linux/amd64)
      out_name="ratel-workbench-linux-amd64"
      if [ -n "$ZIG_BIN" ]; then
        cc="$ZIG_BIN cc -target x86_64-linux-gnu"
        cxx="$ZIG_BIN c++ -target x86_64-linux-gnu"
      fi
      ;;
    *)
      echo "unsupported target: $goos/$goarch" >&2
      return 1
      ;;
  esac

  echo "building $goos/$goarch -> $out_name"
  env \
    CGO_ENABLED=1 \
    GOCACHE="$GOCACHE_DIR" \
    ZIG_GLOBAL_CACHE_DIR="$ZIG_CACHE_DIR" \
    ZIG_LOCAL_CACHE_DIR="$ZIG_CACHE_DIR" \
    GOOS="$goos" \
    GOARCH="$goarch" \
    CC="$cc" \
    CXX="$cxx" \
    "${build_cmd[@]}"
}

for target in "${TARGETS[@]}"; do
  goos="${target%/*}"
  goarch="${target#*/}"
  build_target "$goos" "$goarch"
done
