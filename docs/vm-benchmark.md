# Original AMX VM benchmark

The suite establishes a baseline for bytecode changes; it is not a claim that one compiler runs faster. Both compilers produce AMXX plugins executed by the **same pinned original 32-bit AMX interpreter**. The intentionally native-free workloads isolate integer loops, array reads/writes and a switch, and recursive call-frame pressure. Every invocation checks its known return value.

## Run locally

On Linux install Python 3, a GNU-compatible C++ compiler, the 32-bit C++ development libraries and 32-bit zlib development headers (for example `g++-multilib lib32z1-dev` on Ubuntu). Use the same exact upstream checkout as the [compatibility suite](../internal/compat/testdata/CORPUS.md):

```sh
git clone https://github.com/alliedmodders/amxmodx.git ../amxx-upstream
git -C ../amxx-upstream checkout edfa842d75d261bce362d40642a8c9731f75529e
go build -o bin/amxxpc ./cmd/amxxpc
python3 scripts/bench-vm.py ../amxx-upstream bin/amxxpc > go-vm.json

scripts/build-reference.sh ../amxx-upstream bin/reference
python3 scripts/bench-vm.py ../amxx-upstream bin/reference/amxxpc > reference-vm.json
```

The optional `CXX` and `AMXX_VM_RUNNER` environment variables accept argument lists, so a 32-bit executable can run under `qemu-i386` if needed. If the **compiler** executable itself needs emulation, pass a wrapper that runs it; `AMXX_VM_RUNNER` wraps only the measured VM. A smoke invocation can use `--mode=-d0 --calls 50 --samples 1`. The default covers `-d0`, `-d1`, `-d2`, `-d3`, and compact output with `-d0 -C+`, using five samples of 2,000 calls each.

## What the numbers mean

- **Instructions** count dynamic VM dispatches for a single call, including instrumented dispatch of `BREAK` or `HALT` when present. It is not a static instruction count, native CPU instruction count, or JIT metric.
- **Peak stack bytes** measure the maximum distance from the VM stack top at an opcode boundary, including the host-pushed argument and VM call frames. Heap growth is not counted. Instrumentation is applied only to a temporary copy of the exact interpreter source, leaving the SDK and compiler unchanged.
- **Timing** uses a second original interpreter built without instrumentation. Each process warms the workload once, then times the call loop with a steady clock, including host argument push and correctness checking but excluding file loading and process startup. Compare medians and ranges on the same host, runner and build flags. An emulated timing is **not** a native runtime measurement.
- **AMXX bytes** are the container size. **Image bytes** are its inflated payload, including any debug records and possible compact code representation. **Code bytes** are the logical AMX code range (`DAT - COD`), so compact encoding can shrink the image without changing code size or executed instructions.

For bytecode changes, save the previous and new JSON reports under the same compiler mode, input and environment, compare return values first, and then compare dispatches, peak stack and logical code size. Use multiple benchmark launches before interpreting small timing differences.

## Initial baseline

Measured with Go compiler source at [980be5a](https://github.com/wopox1337/go-amxx-compiler/commit/980be5a59ce5d202b58bd6ecb11cc019576d00aa), Go 1.26.11, C++ 14.2.0 and a 32-bit original VM under QEMU i386 7.2.22 on Linux x86-64 (Xeon Platinum 8573C). The original compiler built from the pinned AMX Mod X source matched all 15 expected returns, dispatch counts, stack peaks and logical code sizes. The container sizes below are for the Go compiler only.

| Mode | Loop dispatches | Array dispatches | Recursion dispatches | Peak stack: loop / array / recursion (bytes) | Code bytes | Image bytes | AMXX bytes |
| --- | ---: | ---: | ---: | --- | ---: | ---: | ---: |
| `-d0` | 9996 | 8358 | 733 | 24 / 104 / 992 | 972 | 1088 | 441 |
| `-d1` | 11535 | 10235 | 832 | 24 / 104 / 992 | 1116 | 1232 | 462 |
| `-d2` | 11536 | 10252 | 882 | 24 / 104 / 992 | 1136 | 1983 | 801 |
| `-d3` | 15640 | 14762 | 1174 | 28 / 104 / 996 | 1404 | 2251 | 834 |
| `-d0 -C+` | 9996 | 8358 | 733 | 24 / 104 / 992 | 972 | 429 | 359 |

In this run, the Go-generated `-d0` workload medians were about 66.1, 51.6 and 4.7 µs per call, respectively. Independent processes running bytecode from the original compiler measured 64.7, 51.9 and 4.4 µs. Those variations are not a speed difference attributable to either compiler: the code and dispatch counts match. Compact storage made the plugin smaller without changing VM work. Debug-mode container sizes can differ between compilers even when runtime measurements and logical code size match.
