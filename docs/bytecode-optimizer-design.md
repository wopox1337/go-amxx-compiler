# AMX bytecode optimization: legacy audit and typed IR

This is the design for [#38](https://github.com/wopox1337/go-amxx-compiler/issues/38), not a new optimization mode. The upstream reference is AMX Mod X 1.10.0.5490 at [edfa842](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e), pinned by [the engine generator](../scripts/generate-engine.sh). The default output and CLI are unchanged.

## What already optimizes

| Phase | Existing behavior and constraint |
| --- | --- |
| Source lowering | `compiler/libpc300/sc3.c` folds constant expressions in `calc`, resolves tag/operator overloads before folding and emits control flow for short-circuit evaluation. `sc1.c:reduce_referrers` performs usage pruning; public entry points are roots, even if not called inside Pawn. Neither operation is the staged peephole pass. |
| Instruction selection | `sc4.c` emits register/stack operations and source checkpoints. `sc7.c:stgout` handles marked reorder regions such as argument setup before matching staged text; preserve the observed evaluation order rather than inferring it from stack order or source syntax. |
| Text peepholes | In write mode, `sc7.c:stgopt` iterates the patterns in `sc7-in.scp` to convergence and debits their encoded savings from `code_idx`. The table already covers loads/push/pop, immediate arithmetic and default arguments, indexed cell/packed accesses, zeroing and increments, operand direction of comparisons, relational branch fusion and call setup. It sees a local staging window and text operands, not a whole-function CFG, effects or liveness. Don't add duplicate passes just because these optimizations aren't implemented in handwritten Go. |
| Layout and storage | `sc6.c:assemble` handles label/address resolution, symbol tables, section layout and optionally compact cell encoding; `append_dbginfo` generates file, line, symbol, tag, automaton and state records. AMXX wrapping compresses the image separately. Neither kind of compression implies fewer VM operations. |

`-d0` omits symbolic data and compiler-inserted runtime checks; `-d1` emits checks and statement checkpoints but no symbolic data; `-d2` also emits symbolic data; `-d3` additionally disables the **staged peepholes**, not front-end constant folding. Explicit test modes avoid assuming the CLI help and underlying compiler defaults are identical. In the regression fixture (see [test](../internal/compat/optimizer_contract_test.go)), `left + right + 7` selects `add.c 7` at `-d0/1/2` and uses `const.alt 7; add` at `-d3`; `40 + 2` folds in both cases. Multiplying a native result by zero still emits the native call. The [VM baseline](vm-benchmark.md) records 9,996 dispatches for the integer loop at `-d0` vs 15,640 at `-d3`, but changing modes changes instrumentation as well as peepholes. Those values aren't a measure of a proposed pass.

## Proposed typed boundary

For the first opt-in prototype, lift the existing **symbolic, staged compiler output**, after legacy rewrites and argument ordering, before code addresses and debug records are finalized. Keep legacy assembler/encoder and mode selection for the no-transform path. Prototype the adapter against a small set of procedures first; if a procedure can't be lifted and round-tripped without loss, copy it through. Never attempt to infer new semantic information from arbitrary `.amxx` images or from the editor CST. Do not edit the generated target cores by hand; if an instrumentation hook is required, route it through the regeneration inputs and verify all target builds.

- **Structure:** `Module → Procedure → Block → Instr`; use symbolic code labels/relocations and split at targets and terminators. Model explicit successor edges for branches, switch/default and fallthrough; start a new block at any entry that might be targeted. Treat case tables as data in the code section, not executable straight-line instructions. Preserve labels referenced by exports, state tables, opaque code and debug anchors.
- **Operands and types:** start with `Bits32`, `SignedCell`, `UnsignedCell`, `Bool01` (proven canonical only), `Addr(region)` and `FloatBits` (opaque). Signedness is attached to the operation, not a property guessed from a cell's tag. Maintain explicit global, frame, heap and indirect memory operands. Separate local stack/frame offsets from code labels, native IDs, byte offsets and cell counts. Keep raw instructions when a `#emit` region, unknown opcode/effect or unresolved relocation prevents sound lifting; fall back by procedure/module wherever boundaries can't be proved.
- **Machine state:** each instruction records uses/defs for PRI, ALT and any implicated stack/heap/frame state; operand-size/stack-delta units are explicit. Track liveness of **both** registers and check equal entry stack state on CFG joins; keep stack peak visible even when net change is zero. No SSA is needed for phase one. Unknown stack/control behavior blocks rewriting rather than being assumed neutral.
- **Effects:** encode memory read/write, native/Pawn call, debug checkpoint, may-fault/may-sleep and opaque barrier independently. Indirect reads may fault and alias writes. Calls retain actual argument evaluation order and push layout; an unknown native can mutate memory passed by reference (or other reachable state), raise VM errors, sleep, and call back. Preserve native ordering/indices, parameter-byte count, copy-outs and exception timing. No native is pure by default, including Float operators lowered to natives.
- **Origins and layout:** give statement/file anchors stable IDs and retain ordered origins on rewritten instructions. Lower to the same VM opcodes, assemble symbolic targets and write fresh public/case/relocation offsets. Translate every code-relative debug file/line record, function address and scope start/end by the final layout; do **not** translate frame/data-relative variable addresses as code. Preserve file switches, source line numbering, locals and dimensions, tag/state associations, and order of statement `BREAK` checkpoints. A first pass must not move effects across checkpoints. A fallback whose region exposes raw numeric code addresses must not be relocated blindly. Compare decoded records, not raw compressed container bytes.

## 32-bit cell semantics

- A cell is 32 bits on all host targets. Represent constants as `uint32` bits, never native Go `int`; signed operations use an explicit `int32` view. For arithmetic opcodes model add/sub/mul/negation as low 32 bits **where that behavior has been verified on supported runtimes**. Test boundary wrap against the original VM. Don't use C signed-overflow behavior as a portable proof: the interpreter and front-end folding paths contain signed C arithmetic. Disable affected transforms for unverified targets/paths.
- Preserve signed/unsigned comparisons and the distinction between `SHR` (logical) and `SSHR` (signed). Only fold shifts with counts in 0–31 until supported runtimes have a separately defined out-of-range contract. Don't substitute host shift masking or Go's large-count behavior.
- Pawn signed division rounds toward negative infinity in the ordinary representable domain, not toward zero. `SDIV` and `SDIV_ALT` produce quotient in PRI and remainder in ALT. Examples: `-7 / 3 == -3, -7 % 3 == 2`; `7 / -3 == -3, 7 % -3 == -2`. Preserve zero-divisor errors, and leave signed division/modulus unfurled in phase one: extreme operands can overflow intermediate expressions in the stock interpreter even if a mathematical result fits, and `cellmin / -1` is not a portable result. Don't replace signed division by a shift or remove it when the quotient is unused.
- A truth test accepts any nonzero cell; rewriting it to equality with 1 requires a `Bool01` proof. Float cells are raw bits at the VM boundary. Do not reassociate, fold or infer Float arithmetic, redefine tag-selected operators, or apply integer identities to address creation. Keep checked array access, alignment, packed-vs-cell layout, allocation, assertion faults and their ordering intact.

## First implementation and acceptance gates (#39)

Start with lossless lift/lower + verifier for a subset. Run no-op on a corpus before permitting one local rewrite. Candidate: remove an adjacent redundant copy to the same **proven** register value or eliminate a pure identical constant reload within a block, with no target/checkpoint in the removed span. Alternative: eliminate a redundant unconditional jump to the next block only when targets/origins remain identical, including fallthrough and case-table constraints. Prove a remaining opportunity against the legacy backend before shipping. Avoid call elimination, speculation/reordering, inlining, register allocation changes, bounds-check removal, whole-program dead stripping or advanced IR for this milestone.

| Gate | Required evidence before enabling a pass |
| --- | --- |
| Legacy parity | Keep default CLI, diagnostics, mode behavior and repeatable output. Compare default and IR-disabled artifacts across the pinned corpus (including documented divergences). Verify the no-op IR round-trip and fallback; run Go tests plus relevant CLI, native and WASI tests. |
| Opcode semantics | Parametrized tests for PRI/ALT liveness, signed/unsigned comparisons, zero/noncanonical booleans, `cellmin`/`cellmax` and shifts 0/31. Preserve ambiguous shift and division cases unchanged; assert floor quotient/remainder and division-by-zero status on the original VM. |
| State and effects | Add a controlled native callback to record order, passed argument bytes, reference/global mutations and status; compare final effects, not only return values. Exercise short-circuit, multiargument calls, nested/recursive calls, switch/default, state dispatch and conservative `#emit` fallback. Check bounds faults under `-d1/2/3` and never use `-d0` as the fault oracle. |
| Debug and relocation | Match source file/line and scopes while permitting changed byte offsets under `-d2`; verify program entry/public/jump/case targets and fail/sleep source sites. Compare known values under `-d3` with new optimization disabled; test `-C+/-` to check layout never mixes logical offsets with compact file positions. |
| Improvement | Re-run [#53's benchmark](vm-benchmark.md) in matched modes on the original interpreter; report logical code bytes, dynamic dispatches, peak stack, and image/container bytes separately. Keep deterministic metrics for every workload and demonstrate a measured benefit on at least one reproducible representative case. Investigate regressions; don't assert a speedup from timing noise or compression. Original interpreter parity doesn't establish JIT parity. |

Run the existing [original VM suite](../scripts/check-vm.sh) and the dedicated legacy optimizer probe:

```sh
go test ./internal/compat -run TestInheritedOptimizerContract -count=1
```

The probe checks compiler/assembler behavior, retained native call, bounds/checkpoint modes, and line mappings pointing to real `BREAK` opcodes. The original VM gate also runs `vm_optimizer_effects.sma` in five build modes with both the Go and pinned reference compilers. It asserts short-circuit evaluation, right-to-left argument evaluation, native argument-byte counts, local and global reference writes, and retention of an effectful call multiplied by zero. The test compares return values and an ordered trace, not just emitted instruction names.

This is a baseline fixture, not evidence that an optimization pass preserves behavior. The remaining effect cases and any opt-in pass still need differential runtime tests.

### Measured legacy starting point

The [staged probe](../internal/compat/staged_optimizer_opportunity_test.go)
finds four unlabelled direct jumps immediately after `RETN` in the benchmark's
`element_value` switch in all four debug modes. Its no-op lift preserves the
staged text exactly. In uncompact output in all four modes, it checks the actual case value,
return/jump opcodes and destination against the staged label addresses. It
also checks that the assembled `SWITCH` reaches the case table and that its
0, 1, 2 and default entries reach the correct case starts. In
`-d2`/`-d3` it also checks the public entry addresses on both sides of the
switch against the first staged checkpoint and actual `PROC; BREAK`. For
this trusted fixture, `-C+` is compared with `-C-` after expanding the
32-bit cells: public/name tables, logical code bytes, and debug records
match even though physical offsets within the packed image differ.
The four jump instructions occupy 32 logical code bytes in that fixture.
That is an opportunity, not a measured reduction in output size or VM dispatches.

Deleting the staged lines alone is not safe. The assembler scans labels
again, but its code/data boundary still comes from the compiler's
`code_idx`, and the public table uses addresses from the symbol table. Any
rewrite that changes width must also account for public and call targets,
code-relative debug records, and data alignment. This probe changes neither
the compiler nor the assembled image.

The [ordinary relocation probe](../internal/compat/staged_relocation_test.go)
reconstructs the logical instruction stream from staged instruction widths,
symbolic local labels, and unique procedure names. It checks every code cell,
including direct call and forward/backward jump operands, plus the main entry
and public addresses in the assembled image. It does not use any staged offset
comments as an address source. Two trusted fixtures exercise calls, short
circuiting, and a loop in all four debug modes. Unknown instruction forms,
duplicate procedure names, and branches without a proven local destination are
rejected. This is a test-only baseline for ordinary procedures, not permission
to relocate raw `#emit`, state dispatch, overloaded calls, or debug records.

For the effects fixture in `-d2` and `-d3`, the probe also decodes the
[typed debug records](../internal/compat/staged_debug_layout_test.go). It checks
the file and all line addresses against the first procedure and the staged
`BREAK` checkpoints, verifies the two function ranges and their scalar locals'
scope boundaries, and checks that global data and frame offsets remain
distinct from code addresses. Compact and uncompact images must both satisfy
these checks regardless of the physical position of the debug chunk. This is
still an unchanged-layout baseline, not a debug-metadata rewriter.

The [synthetic width-change dry run](../internal/compat/staged_width_dryrun_test.go)
models removal of one adjacent identical constant reload. The resulting logical
cells must match the separately laid-out symbolic program after recalculating
direct call and branch targets. The probe also projects independently supplied
entry and checkpoint references and exclusive scope endpoints, leaving data and
frame offsets unchanged. It refuses to delete an instruction with an incoming
reference and refuses unsupported instruction forms. It does not read or
rewrite AMX files, discover implicit anchors, or establish runtime parity.

The [source-origin fixture](../internal/compat/staged_source_origin_test.go)
gives the compiler the same ordinary return with and without a conditionally
opened include containing a literal `#emit` reload. In `-d0`, the include adds
an adjacent identical `CONST.PRI` pair to the staged code; the ordinary build
has no such pair. The two instructions in the pair have identical staged
opcode/operand text after whitespace is removed. From `-d1` through `-d3`,
a `BREAK` separates them. The original VM gate checks both inputs on both
branches with both compilers. This makes the pair a negative candidate:
an ordinary-looking assembler mnemonic does not prove that the frontend
generated it. A first pass must record raw-emission provenance at the active
preprocessor directive, including directives in opened includes, and can
conservatively fall back for the entire compile. Scanning the entry file or
guessing from staged whitespace cannot supply that provenance.

The internal raw-emission observer records visits to the legacy `#emit`
handler during the writing pass, not text matches in the root file. An
observed compile with such a visit is conservatively ineligible for a future
pass. Observation is not enabled for ordinary compile calls; skipped includes
and discarded procedures do not mark the result. A successful observed
image or assembly can distinguish present from absent. A listing, failed
compile, or unobserved request cannot prove absence. This marker neither
locates instructions nor changes any output. In particular, do not infer
suppression from the spelling of a conditional: the legacy handler can be
visited in write mode even for a direct directive inside `#if 0`.

### First measured post-return prototype

The internal [post-return jump pass](../internal/engine/optimizer_return_jump.go)
is available through the explicitly opted-in Go API
`compiler.CompileExperimental(..., compiler.PruneReturnJumps)` for virtual
AMXX builds. It is not selected by the normal CLI or ordinary Go API.
On compiler-produced, native-free `-d0 -C-` images whose frontend observation
proves no raw emission, it reads the supported instruction boundaries and
indexes entry, public, call, branch, switch and case targets before editing.
It removes a direct jump immediately after `RETN` only if no address refers to
the jump. It then remaps code-relative operands and entry/public addresses
and moves the initialized data unchanged, preserving the data-to-heap and
data-to-stack distances. Unknown provenance, compact/debug/checked images,
and other opcode/metadata forms fall back unchanged. The engine reads
the effective `-A` value when it assembles the image. The pass verifies
code/data/stack extent alignment and only removes a whole number of
alignment units. It preserves any trailing trailer padding and the
legacy header field residues rather than imposing new absolute offsets.

On the fixed benchmark this removed four instructions and exactly 32 logical
code bytes. The original 32-bit AMX VM matched 20 calls before and after,
plus 21 on a variant with initialized data and an explicit `main` entry.
The explicit `-A16` variant also matched 20 calls and kept its section
alignment; `-A64` retained the original image because 32 is not a full
64-byte unit. The test records return/status parity, not a dispatch or
timing improvement. Normal and disk-backed requests are unchanged.
The public API reports whether it applied the pass and the number of logical
code bytes removed. It does not report a specific fallback reason. The
[`TestCompileExperimentalStockCorpus` gate](../compiler/experimental_corpus_test.go)
compiles `admincmd.sma`, `adminvote.sma`, `mapchooser.sma`, `timeleft.sma`, and `tfc/stats.sma`
from AMX Mod X 1.10 (upstream commit
`edfa842d75d261bce362d40642a8c9731f75529e`). Each ordinary output must
actually contain native imports. Plain, symbolic-debug and compact requests
must return the same AMXX bytes and diagnostics with the opt-in: 15 fallback
comparisons. The test does not execute those plugins or claim stock runtime
coverage; they need a game server and registered natives.

The [separate native-free VM gate](../compiler/experimental_vm_test.go)
executes both public-API outputs in the original AMX VM, checking explicit
returns for loops, array wraparound, recursive calls, and an initialized-data
variant with a `main` entry. It also checks the compact fallback. These are
compatibility measurements, not a speed claim or a CLI default change.


### Adjacent same-register literal reload survey

The [survey](../internal/engine/optimizer_reload_survey_test.go) reads staged
assembly without rewriting it. It counts adjacent identical literal loads into
PRI or ALT (including the equivalent `zero.*` spelling); labels, debug
checkpoints and any other instruction end a pair. It uses the engine's
write-pass observation to detect raw emission in the compile, rather than
assuming that assembly text identifies a source instruction.

| Source | `-d0` pairs | `-d3` pairs | Raw emission observed |
| --- | ---: | ---: | --- |
| Four pinned AMX Mod X 1.10 stock plugins above, each | 0 | 0 | No |
| Native-free loop, array/switch, and recursion workloads | 0 | 0 | No |
| Ordinary branch with a literal return | 0 | 0 | No |
| Same branch with an included `#emit const.pri 7` | 1 | 0 | Yes, in both modes |

A separate ordinary local initialization shows what the compiler already
eliminates: the `-d3` zero-register load plus local store becomes one
`push.c 0` in `-d0`, consistent with the pinned
[legacy peephole rule](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/compiler/libpc300/sc7-in.scp#L491-L500).
The only adjacent pair observed in this survey came from the raw include;
it is present in plain output and separated by a checkpoint under `-d3`.
This sample does not justify adding a reload-elimination pass. It says
nothing about non-adjacent propagation or other plugin corpora.

### Direct jumps to the following instruction

A separate [census](../internal/compat/optimizer_fallthrough_survey_test.go)
looks for an unconditional staged `jump` immediately followed by its own
label, allowing intervening label aliases and comments but stopping at any
instruction, checkpoint or section boundary. Every positive is checked in
the separately emitted noncompact AMX image: the preceding opcode is
`JMP` and its code-relative operand equals the following logical address.
The census is not a full CFG, a relocation proof, or a size/speed benchmark.

| Source | `-d0` | `-d3` |
| --- | ---: | ---: |
| Synthetic jump directly to a Pawn label (plus a non-local-in-layout jump) | 1 | 0 |
| Native-free benchmark workload | 0 | 0 |
| Pinned `admincmd`, `adminvote`, `mapchooser`, `timeleft` (combined) | 0 | 0 |

In the positive `-d0` case, the compiler leaves the explicit `goto` in the
image and the target's stack restoration follows it. At `-d3` a `BREAK`
checkpoint separates that jump from the label; falling through would visit
a checkpoint the original jump skips. The compatibility job also measures
the synthetic fixture with the pinned C compiler. An improvement limited
to an explicit `goto` in this sample is not enough to justify a new pass.
No optimizer or default is changed; reachable block-local candidates need
their own census and VM/addressing proof.

### Stack-local constant propagation census

The [straight-line probe](../internal/engine/optimizer_local_constant_survey_test.go)
tracks literal PRI/ALT cells and direct stores into aligned negative
frame offsets; it can report a subsequent `load.s.pri`, `load.s.alt`, or
`push.s` from the same slot. A label, `BREAK`, call, pointer/indirect
operation, stack adjustment, or unknown instruction discards its facts.
It deliberately does not infer a frame offset from `push.c` or read
assembly that reports raw emission.

| Source | `-d0` | `-d3` |
| --- | ---: | ---: |
| Synthetic literal assignment, native call, and later by-reference mutation | 2 | 0 |
| Native-free benchmark workload | 0 | 0 |
| Pinned `admincmd`, `adminvote`, `mapchooser`, `timeleft` (combined) | 0 | 0 |

The two positive reads are the return's `load.s.pri` of 7 and the
native argument's `push.s` of 9, both from frame offset -4. The return
after the native call and the return after passing the slot by reference
are not counted. This is a staged-input census, not proof of reachability,
whole-frame alias analysis, a dispatch saving, or a size/performance
result. A corresponding immediate load or push is the same encoded
width as the observed instructions. With no matches in the measured
non-synthetic corpus, no transform or default change is proposed here.

### Coverage across the pinned AMXX release list

The [packaged-corpus test](../internal/engine/optimizer_packaged_corpus_test.go)
runs both staged probes on the 48 sources listed in the pinned
`plugins/AMBuilder`, plus `admin.sma` with `USING_SQL=1` (the additional
packaged `admin_sql.amxx` configuration). It reads the list as data and
does not run the build file. These are 49 source/define combinations
under each compiler mode, not 98 distinct plugins.

| Mode | Combinations | Adjacent identical reloads | Known stack-local reads | Raw emission |
| --- | ---: | ---: | ---: | ---: |
| `-d0` | 49 | 0 | 1 | 0 |
| `-d3` | 49 | 0 | 0 | 0 |

The only match is `load.s.pri` of a known zero at frame offset -4100 in
Day of Defeat's `dod/stats.sma` at `-d0`. Unlike a generic immediate
load, `zero.pri` is one logical cell shorter than this load, but still
dispatches one instruction. The measured sequence is `zero.s slot`,
`load.s.pri slot`, `push.pri`. The [stock fixture witness](zero-push-witness.md#encoded-stock-rewrite-and-vm-check)
applies the replacement to the exact pinned image in a test, leaving the
zero store in place. The result is four fewer logical CODE bytes: four
fewer padded CODE bytes at `-A4`, none at `-A16`. The original 32-bit VM
produces matching traces in the four tested `round_end` cases. This does
not establish a runtime gain. The compressed fixture is one byte smaller
at `-A4` and unchanged at `-A16`. The optimizer, flags, and defaults
are unchanged.

### TFC Stats: post-return jumps, but no applicable rewrite

A separate local census of the same 49 package configurations in each
of `-d0` and `-d3` looked for two narrow patterns: a direct jump to the
following instruction, and a jump directly after a return whose target
is a unique label in the same procedure. It found zero of the former in
either mode. Only `tfc/stats.sma` matched the latter: two staged jumps
per mode. The test compiler was the Go port at
`19f9f38ed26e20d96cc66b3da1e8520539198531`, with the pinned SDK above.
This was a local census, not an automated full-package regression gate.

Both matches came from the stock `tfc_isgrenade` switch in
[`tfcx.inc`](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/plugins/include/tfcx.inc#L74-L89).
The separately emitted noncompact images contained both `RETN; JMP`
pairs, one behind each return, and the case table pointed to the two
branches, not the jumps. This does not establish that no other code or
metadata references those addresses. The full plugin imports 47 natives
and the current experimental API returns it unchanged in all three
[fallback cases](../compiler/experimental_corpus_test.go).

The [original VM gate](../compiler/experimental_vm_test.go) also checks
a native-call-free wrapper using the unmodified SDK includes. Even without
native calls, those includes add metadata outside the current pass's
allowlist. The ordinary and opt-in AMXX containers are identical; both
return 1 for the eight grenade IDs (24 through 31) and 0 for six default
inputs. This tests fallback on a focused example, not an optimized image
or the TFC plugin in-game. No positive size or speed result was measured,
and there is no reason here to expand the pass or turn it on by default.
