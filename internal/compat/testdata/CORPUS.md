# Compatibility corpus

`TestUpstreamCorpus` continues to compile the entire pinned AMX Mod X 1.10.0 SDK
with both compilers. `TestHistoricalSDKCorpus` adds older real plugins, paired
with the includes shipped in the same snapshots:

| SDK | AlliedModders commit |
| --- | --- |
| AMX Mod X 1.8.2 | [3db7187](https://github.com/alliedmodders/amxmodx/tree/3db718799fe42796475e90a7a95df6a3100c53d5) |
| AMX Mod X 1.9.0.5303 | [b88b763](https://github.com/alliedmodders/amxmodx/tree/b88b763a63bc7165f48e326c226eb05f9db0e54a) |

The inputs are the upstream GPL-licensed `admincmd.sma`, `adminvote.sma`,
`mapchooser.sma`, and `timeleft.sma`, covering command handling, voting, map
selection, and scheduled work respectively. The tests fetch the original
source in CI and do not vendor or relicense it. The comparison uses the same
original **1.10.0** compiler as the rest of the compatibility suite. It does
not compare the Go port against the legacy compilers themselves.

Both compilers must produce an artifact for each plugin, SDK and option set.
Compare the status, diagnostics, decompressed AMX, debug records, and AMXX bytes
where both decompressed payloads are identical. Matrix: bounds checks, debug
records with non-default stack/tab settings, and compact encoding without debug.
CI runs the corpus against the native and WASI Go ports.

Run the additional matrix locally:

```sh
AMXX_REFERENCE=/path/to/original/amxxpc \
AMXX_UPSTREAM_182=/path/to/amxx-1.8.2 \
AMXX_UPSTREAM_190=/path/to/amxx-1.9.0.5303 \
go test -run '^TestHistoricalSDKCorpus$' -count=1 ./internal/compat
```

`scripts/check-vm.sh` executes both independently authored runnable fixtures
in the original 32-bit AMX VM for `-d0`, `-d1`, `-d2`, `-d3`, and `-C+`.
The inventory probe exercises nonzero and zero bit masks, enum-sized storage,
stock calls, and cell-string copies. Both fixtures are checked against fixed expected results for the Go build.
When `AMXX_VM_REFERENCE` is set, the runner also compares the portable inventory
probe against the reference build. The older `vm_probe.sma` includes the
documented constant-shadowing fix and remains a Go-only regression test. These fixtures drive a VM without
GoldSrc or AMXX natives. The stock server plugins above are compile-tested, not
runtime-tested in this standalone VM.
