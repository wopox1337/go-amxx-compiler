#!/bin/sh
# Translated C code round-trips pointers through uintptr. Leave race
# instrumentation on, but disable checkptr at those C ABI boundaries.
set -eu
module=github.com/wopox1337/go-amxx-compiler
export CGO_ENABLED=1

exec go test -race \
    "-gcflags=$module/internal/engine=-d=checkptr=0" \
    "-gcflags=$module/internal/deflate=-d=checkptr=0" \
    "-gcflags=$module/internal/ccruntime=-d=checkptr=0" \
    "-gcflags=modernc.org/libc=-d=checkptr=0" \
    "-gcflags=modernc.org/memory=-d=checkptr=0" \
    "$@" ./compiler ./internal/ccruntime ./internal/amxx ./internal/engine ./internal/driver
