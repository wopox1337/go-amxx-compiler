# Test-only AMX zero-push witness

The packaged-source census sees one staged stock pattern worth checking:
`zero.s slot; load.s.pri slot; push.pri` in the pinned AMXX DoD stats
plugin. There is no production rewrite. Neither the staged pattern nor
this small witness establishes liveness, frame access, relocation or
runtime equivalence for that plugin.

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
guard, not every incoming target or every stack path. It does not execute
DoD, model the engine natives, relocate the program, or measure stock
savings. The paired original-VM witness above remains a separate test.
