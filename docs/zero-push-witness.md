# Test-only AMX zero-push witness

The packaged-source census sees one staged stock pattern worth checking:
`zero.s slot; load.s.pri slot; push.pri` in the pinned AMXX DoD stats
plugin. There is no production rewrite. The synthetic witness isolates the register and stack effects; a later
test applies the rewrite to the exact pinned stock fixture and compares
four VM traces.

The [fixture](../internal/compat/testdata/vm_zero_push_probe.sma) uses
two manually emitted alternatives. They both keep the zero write to
the frame slot, then push the same cell. The next instruction reloads
PRI independently before its next use; the pop goes to ALT and is then
stored in a different local. A cold negative branch skips the whole pair.
The original-VM harness checks the result, native-call order, bytes,
by-reference input and mutation across modes -3, 0 and 7 for both variants.

| Alignment | Baseline padded AMX code | Manual immediate-push version |
| --- | ---: | ---: |
| `-A4` | 300 bytes | 296 bytes |
| `-A16` | 304 bytes | 304 bytes |

The [layout test](../internal/compat/optimizer_zero_push_witness_test.go)
checks each separately encoded noncompact `-d0` image and requires the
expected sequence exactly once. The replacement is one instruction in
place of two, but padding can absorb the smaller encoding. These are AMX
code lengths, not compressed package sizes, dynamic instruction counts or
timings. Use [the original VM suite](../scripts/check-vm.sh) to execute
both hand-written inputs. They intentionally contain raw emission; the
existing experimental optimizer must not treat one as a trusted rewrite
candidate.

## The corresponding stock bytecode

A [separate read-only test](../internal/engine/optimizer_stock_zero_push_test.go)
compiles the pinned [DoD stats plugin](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/plugins/dod/stats.sma#L524-L528)
without changing it. In plain noncompact builds, the public table resolves
`round_end`, its local setup reserves a 1,024-cell buffer and initializes
the following `len` cell at frame offset −4100, and the checked loop guard
either enters the candidate by fallthrough or branches to the loop exit.

The staged span has no intervening label or checkpoint. In the encoded
span, `PUSH.C` and `ADDR.ALT` do not read PRI, then `LOAD.S.PRI` overwrites
it before `IDXADDR` uses it. The original zero store remains necessary:
later argument setup reloads `len` for both the size and the indexed buffer
address. The encoded native operand resolves to `format`, not a code
address. The [pinned interpreter](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/amxmodx/amx.cpp#L2825-L3058)
defines those register effects.

| Original build | Padded AMX code | Body / exit (code-relative) |
| --- | ---: | --- |
| `-d0 -C- -A4` | 36,632 bytes | `0x39a4` / `0x3d98` |
| `-d0 -C- -A16` | 36,640 bytes | `0x39a4` / `0x3d98` |

Both native-bearing images remain byte-identical with the existing
post-return jump pass requested. This pins the local candidate and the
guard, but does not by itself prove every stack path.

The test also walks the original CODE section on instruction boundaries,
using the [pinned assembler's operand encodings](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/compiler/libpc300/sc6.c).
Both builds have 22 public code entries and no main entry. CODE contains
40 direct calls, 435 branches, 1 switch and 4 case-table destinations
(including the default). The 294 native call operands are native table
ordinals, and table names are file offsets, not code references. None
of those explicit code targets enters the three-instruction span;
the local loop guard falls through to it. The unpadded CODE matches
byte for byte at both alignments, with 0 and 8 bytes of NOP padding
respectively. Unsupported opcodes (including indirect transfers) fail
the test rather than yielding a partial census.

This does not execute DoD, model the engine natives, relocate the program,
or measure stock savings. The paired original-VM witness above remains a
separate test.


## Stock DoD original VM baseline

The compatibility script also runs the unmodified pinned `dod/stats.sma`
with stock and Go compiler output at `-d0 -C-`, for `-A4` and `-A16`.
The original 32-bit AMX interpreter runs `round_end` on a fresh image for
each of four cases: paused, disabled, no players, and one fake player.
Unmodeled native calls fail the test if executed.

The fake-player case checks the full argument order and values of the
three `format` calls, including by-reference variadics. The mock returns
1, 2 and 3 and writes short markers. The real Pawn code makes the calls
at offsets 0, 1 and 3 cells with capacities 1023, 1022 and 1020, and
passes the concatenated markers to the HUD native. This is a baseline
for control flow and buffer assembly. It neither validates actual AMXX
formatting or DoD behavior nor applies or measures an optimization.

## Stock DoD address projection

The [test-only projection](../internal/engine/optimizer_stock_relocation_test.go)
keeps the existing `zero.s` and models replacing the next three cells
at CODE offsets `[0x39ac, 0x39b8)` with two cells for `push.c 0`.
It records both the location of each encoded CODE reference and its target.
The projection changes 333 of 480 operand locations, 328 of 480 target
values, and 10 of 22 public target values. Public table slots stay at their
file offsets; native ordinals and the unset entry-point sentinel are not
CODE addresses. The case table's default and three row targets have
separate operand locations.

The projected logical CODE is four bytes shorter. With `-A4`, the padded
CODE would change from 36,632 to 36,628 bytes. With `-A16`, it would stay
at 36,640 bytes, with four more padding bytes. This test changes no image
bytes: it does not rebuild the AMX envelope, execute a rewritten image,
or measure a package size or runtime improvement.


## Encoded stock rewrite and VM check

The [fixture-only encoder](../internal/engine/optimizer_stock_rewrite_test.go)
applies the address projection to the exact pinned noncompact `-d0` image.
It keeps `ZERO.S`, replaces `LOAD.S.PRI; PUSH.PRI` with `PUSH.C 0`
and relocates CODE references. A fresh decode checks instruction boundaries,
targets, public entries, unchanged native ordinals, and unchanged DATA.
The test does not accept arbitrary AMX files.

| Alignment | Logical CODE before → after | Padded CODE before → after | Packaged AMXX before → after |
| --- | ---: | ---: | ---: |
| `-A4` | 36,632 → 36,628 bytes | 36,632 → 36,628 bytes | 11,655 → 11,654 bytes |
| `-A16` | 36,632 → 36,628 bytes | 36,640 → 36,640 bytes | 11,658 → 11,658 bytes |

When the original VM checker is available, both versions run the same
paused, disabled, no-player, and fake-player cases as the baseline. The
test fails on a trace difference. The compatibility job uses the native
Go fixture driver even when its separate compiler baseline exercises
WASI; this is not a WASI optimizer test.

The [liveness test](../internal/engine/optimizer_zero_push_plan_test.go)
requires the same aligned negative frame slot, no explicit entry into the
replacement, and a bounded instruction span that overwrites PRI before
a read. Unsupported instructions and ambiguous entries are rejected.
This is not general alias or native-effects analysis. The stock census
found one match. The complete compressed plugin was one byte smaller at
`-A4` and unchanged at `-A16`, measured using the same AMXX writer as
the VM checker. These are fixture sizes, not release artifact sizes or
execution-time measurements.
