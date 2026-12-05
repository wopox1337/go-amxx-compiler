#!/usr/bin/env python3
"""Adapt MinGW preprocessor line endings to ccgo's Windows target probe."""

import os
import subprocess
import sys

compiler = os.environ["AMXX_MINGW_CC"]
result = subprocess.run(
    [compiler, *sys.argv[1:]], stdout=subprocess.PIPE, stderr=subprocess.STDOUT
)
sys.stdout.buffer.write(result.stdout.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n"))
raise SystemExit(result.returncode)
