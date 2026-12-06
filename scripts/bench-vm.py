#!/usr/bin/env python3
"""Measure known Pawn fixtures with the pinned original AMX interpreter."""

import argparse
import hashlib
import json
import os
import pathlib
import platform
import shlex
import shutil
import statistics
import subprocess
import tempfile

PIN = "edfa842d75d261bce362d40642a8c9731f75529e"
FIXTURES = pathlib.Path(__file__).resolve().parents[1] / "internal/compat/testdata/benchmark"
WORKLOADS = (
    ("loop_mix", 512, 2017),
    ("array_switch", 256, 7680),
    ("call_stack", 48, 1176),
)
MODES = ("-d0", "-d1", "-d2", "-d3", "-d0 -C+")
NEXT = b"#define NEXT(cip)       goto *(const void *)*cip++"
COUNTED_NEXT = (
    b'extern "C" void amxx_bench_step(int, int);\n'
    b"#define NEXT(cip)       do { amxx_bench_step(amx->stp, stk); goto *(const void *)*cip++; } while (0)"
)


def run(args, cwd=None, env=None):
    done = subprocess.run(args, cwd=cwd, env=env, stdout=subprocess.PIPE,
                          stderr=subprocess.STDOUT, text=True, timeout=120)
    if done.returncode:
        raise RuntimeError(f"{shlex.join(map(str, args))} (exit {done.returncode})\n{done.stdout}")
    return done.stdout


def measure(sdk, compiler, modes, samples, calls):
    sdk, compiler = sdk.resolve(), compiler.resolve()
    vm = sdk / "compiler/amxxpc"
    if run(["git", "-C", sdk, "rev-parse", "HEAD"]).strip() != PIN:
        raise ValueError(f"AMX Mod X must be checked out at {PIN}")
    run(["git", "-C", sdk, "diff", "--quiet", PIN, "--", "compiler/amxxpc"])
    runner = shlex.split(os.environ.get("AMXX_VM_RUNNER", ""))
    cxx = shlex.split(os.environ.get("CXX", "c++"))
    flags = ["-m32", "-O2", "-std=gnu++11", "-DAMX_ANSIONLY", "-DAMX_NODYNALOAD", "-DHAVE_STDINT_H", "-I", vm]
    source = (vm / "amx.cpp").read_bytes()
    if source.count(NEXT) != 1:
        raise ValueError("the expected original dispatch macro is missing or ambiguous")
    rows = []
    with tempfile.TemporaryDirectory(prefix="pawn-vm-bench-") as directory:
        wd = pathlib.Path(directory)
        (wd / "instrumented.cpp").write_bytes(source.replace(NEXT, COUNTED_NEXT))
        shutil.copyfile(FIXTURES / "workloads.sma", wd / "workloads.sma")
        run([*cxx, *flags, vm / "amx.cpp", FIXTURES / "runner.cpp", "-lz", "-o", wd / "timer"])
        run([*cxx, *flags, "-DAMXX_BENCH_COUNT", wd / "instrumented.cpp",
             FIXTURES / "runner.cpp", "-lz", "-o", wd / "counter"])
        env = os.environ.copy()
        env["LC_ALL"] = "C"
        env["LD_LIBRARY_PATH"] = str(compiler.parent) + (
            ":" + env["LD_LIBRARY_PATH"] if env.get("LD_LIBRARY_PATH") else ""
        )
        for mode in modes:
            artifact = wd / "workloads.amxx"
            artifact.unlink(missing_ok=True)
            run([compiler, "workloads.sma", *mode.split(), "-oworkloads"], cwd=wd, env=env)
            if not artifact.is_file():
                raise RuntimeError("compiler did not produce an AMXX file")
            for public, value, expected in WORKLOADS:
                args = [artifact, public, str(value), str(expected)]
                counts = json.loads(run([*runner, wd / "counter", *args, "1"]))
                if counts["instructions"] <= 0 or counts["peak_stack_bytes"] <= 0:
                    raise RuntimeError("interpreter instrumentation did not observe the workload")
                timing = [int(run([*runner, wd / "timer", *args, str(calls)])) for _ in range(samples)]
                rows.append(dict(mode=mode, workload=public, input=value, result=expected, **counts,
                                 median_ns_per_call=round(statistics.median(timing) / calls, 1),
                                 min_ns_per_call=round(min(timing) / calls, 1),
                                 max_ns_per_call=round(max(timing) / calls, 1)))
    return dict(schema=1, amxmodx_revision=PIN, machine=platform.machine(),
                system=platform.system(), vm_executor=runner or ["native"], cxx=cxx,
                cxx_version=run([*cxx, "--version"]).splitlines()[0],
                compiler_executable=compiler.name, compiler_sha256=hashlib.sha256(compiler.read_bytes()).hexdigest(),
                calls_per_sample=calls, samples=samples, rows=rows)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sdk", type=pathlib.Path, help="pinned AMX Mod X checkout")
    parser.add_argument("compiler", type=pathlib.Path, help="amxxpc executable or wrapper")
    parser.add_argument("--mode", action="append", choices=MODES, help="select one or more modes (default: all)")
    parser.add_argument("--samples", type=int, default=5)
    parser.add_argument("--calls", type=int, default=2000)
    args = parser.parse_args()
    if not (1 <= args.samples <= 25 and 1 <= args.calls <= 1000000):
        parser.error("samples must be from 1 to 25 and calls from 1 to 1000000")
    try:
        report = measure(args.sdk, args.compiler, args.mode or MODES, args.samples, args.calls)
    except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as error:
        parser.exit(1, f"benchmark: {error}\n")
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()
