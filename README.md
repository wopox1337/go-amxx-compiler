# AMX Mod X Pawn compiler for Go

This repository tracks a Go port of the AMX Mod X Pawn compiler. The comparison
baseline is AMX Mod X 1.10.0 at
[alliedmodders/amxmodx@edfa842](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e).
The source compiler lives in `compiler/libpc300` and the command-line driver
lives in `compiler/amxxpc`.

The port is under development. The reference build script builds the upstream
compiler for local comparisons on macOS and Linux.

```sh
git clone https://github.com/alliedmodders/amxmodx.git ../amxx-upstream
git -C ../amxx-upstream checkout edfa842d75d261bce362d40642a8c9731f75529e
scripts/build-reference.sh ../amxx-upstream bin/reference
```

See [LICENSE](LICENSE) and [NOTICE](NOTICE) for licensing and upstream attribution.
