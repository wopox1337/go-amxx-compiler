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
