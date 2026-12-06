# Pawn / AMXX toolchain roadmap

This project evolves the compatible Go port of AMX Mod X Compiler into a reusable Pawn toolchain. The [v0.2.0 compatibility release](https://github.com/wopox1337/go-amxx-compiler/releases/tag/v0.2.0) remains the reference for original behavior. The roadmap is issue-driven, with no fixed dates or preassigned release numbers.

## Principles

- Keep the AMXX container, 32-bit cell semantics and existing CLI contract compatible; document intentional differences and cover them with regression tests.
- Treat native and WASI support as first-class targets.
- Build the formatter and linter on a lossless syntax layer, independently of any compiler-core rewrite. Preserve comments, directives, inactive conditional branches and macro-sensitive syntax.
- Make formatter output idempotent and safe; lint fixes must be explicit, conservative and testable.
- Use differential tests and the original AMX VM as compatibility gates; optimize only after measurement.
- Treat issue dependencies as blocking only when listed explicitly. Unrelated work may proceed in parallel.

## Deliverables

| Tool | Purpose |
| --- | --- |
| `amxxpc` | Compiler CLI |
| `compile` | Batch compilation and interactive TUI |
| `pawnfmt` (proposed name) | Source formatter, check mode and style presets |
| `pawnlint` (proposed name) | Language and AMXX-aware linting, diagnostics and safe fixes |
| `pawnls` (proposed name) | Future language server |

## Workstreams

Start with [#10](https://github.com/wopox1337/go-amxx-compiler/issues/10), [#11](https://github.com/wopox1337/go-amxx-compiler/issues/11) and [#18](https://github.com/wopox1337/go-amxx-compiler/issues/18) in parallel. Formatter development can start once the lossless CST ([#20](https://github.com/wopox1337/go-amxx-compiler/issues/20)) is ready. The lint engine can start at the same time; semantic rules additionally require [#21](https://github.com/wopox1337/go-amxx-compiler/issues/21).

The following table is the authoritative dependency map for the initial roadmap. GitHub Issues track live status. Tracking epics are not implementation tasks.

### [M1] Compiler correctness ([#1](https://github.com/wopox1337/go-amxx-compiler/issues/1))

Reproduce historical bugs, expand differential coverage and validate behavior against the original VM.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#10](https://github.com/wopox1337/go-amxx-compiler/issues/10) | Audit upstream compiler defects and build regression catalog | — |
| [#11](https://github.com/wopox1337/go-amxx-compiler/issues/11) | Expand differential and runtime corpus | — |
| [#12](https://github.com/wopox1337/go-amxx-compiler/issues/12) | Fuzz compiler input and enforce resource limits | [#10](https://github.com/wopox1337/go-amxx-compiler/issues/10) |
| [#13](https://github.com/wopox1337/go-amxx-compiler/issues/13) | Fix verified legacy compiler defects | [#10](https://github.com/wopox1337/go-amxx-compiler/issues/10), [#11](https://github.com/wopox1337/go-amxx-compiler/issues/11) |

### [M2] Core & SDK ([#2](https://github.com/wopox1337/go-amxx-compiler/issues/2))

Expose a reusable compiler API with virtual filesystems, cancellation, isolated state and reproducible builds.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#14](https://github.com/wopox1337/go-amxx-compiler/issues/14) | Expose public Go compiler API | [#11](https://github.com/wopox1337/go-amxx-compiler/issues/11) |
| [#15](https://github.com/wopox1337/go-amxx-compiler/issues/15) | Introduce VFS and cancellation | [#14](https://github.com/wopox1337/go-amxx-compiler/issues/14) |
| [#16](https://github.com/wopox1337/go-amxx-compiler/issues/16) | Remove remaining process-global compiler state | [#14](https://github.com/wopox1337/go-amxx-compiler/issues/14), [#15](https://github.com/wopox1337/go-amxx-compiler/issues/15) |
| [#17](https://github.com/wopox1337/go-amxx-compiler/issues/17) | Make compiler outputs reproducible | [#11](https://github.com/wopox1337/go-amxx-compiler/issues/11) |

### [M3] Shared syntax infrastructure ([#3](https://github.com/wopox1337/go-amxx-compiler/issues/3))

Build a lossless, error-tolerant Pawn syntax layer shared by editor-facing tools, without replacing the compatible compiler backend.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#18](https://github.com/wopox1337/go-amxx-compiler/issues/18) | Specify Pawn dialect and lossless syntax contract | — |
| [#19](https://github.com/wopox1337/go-amxx-compiler/issues/19) | Implement lossless Pawn lexer | [#18](https://github.com/wopox1337/go-amxx-compiler/issues/18) |
| [#20](https://github.com/wopox1337/go-amxx-compiler/issues/20) | Implement error-tolerant CST parser | [#19](https://github.com/wopox1337/go-amxx-compiler/issues/19) |
| [#21](https://github.com/wopox1337/go-amxx-compiler/issues/21) | Build AST and semantic model | [#20](https://github.com/wopox1337/go-amxx-compiler/issues/20) |

### [M4] Formatter ([#4](https://github.com/wopox1337/go-amxx-compiler/issues/4))

Ship an idempotent formatter that preserves language semantics and preprocessor structure.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#22](https://github.com/wopox1337/go-amxx-compiler/issues/22) | Implement pawnfmt core and style configuration | [#20](https://github.com/wopox1337/go-amxx-compiler/issues/20) |
| [#23](https://github.com/wopox1337/go-amxx-compiler/issues/23) | Implement pawnfmt CLI and safe file handling | [#22](https://github.com/wopox1337/go-amxx-compiler/issues/22) |
| [#24](https://github.com/wopox1337/go-amxx-compiler/issues/24) | Add formatter golden tests and idempotence checks | [#22](https://github.com/wopox1337/go-amxx-compiler/issues/22), [#23](https://github.com/wopox1337/go-amxx-compiler/issues/23) |
| [#25](https://github.com/wopox1337/go-amxx-compiler/issues/25) | Publish formatter style presets | [#22](https://github.com/wopox1337/go-amxx-compiler/issues/22) |

### [M5] Linter ([#5](https://github.com/wopox1337/go-amxx-compiler/issues/5))

Ship configurable diagnostics and safe fixes, usable independently of the compiler.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#26](https://github.com/wopox1337/go-amxx-compiler/issues/26) | Implement pawnlint rule engine and config | [#20](https://github.com/wopox1337/go-amxx-compiler/issues/20) |
| [#27](https://github.com/wopox1337/go-amxx-compiler/issues/27) | Implement initial language lint rules | [#21](https://github.com/wopox1337/go-amxx-compiler/issues/21), [#26](https://github.com/wopox1337/go-amxx-compiler/issues/26) |
| [#28](https://github.com/wopox1337/go-amxx-compiler/issues/28) | Implement pawnlint CLI and reporting | [#26](https://github.com/wopox1337/go-amxx-compiler/issues/26) |
| [#29](https://github.com/wopox1337/go-amxx-compiler/issues/29) | Implement safe lint autofix | [#27](https://github.com/wopox1337/go-amxx-compiler/issues/27), [#28](https://github.com/wopox1337/go-amxx-compiler/issues/28) |

### [M6] AMXX-aware analysis ([#6](https://github.com/wopox1337/go-amxx-compiler/issues/6))

Use versioned AMXX API metadata for conservative, actionable semantic checks.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#30](https://github.com/wopox1337/go-amxx-compiler/issues/30) | Build versioned AMXX API metadata | [#21](https://github.com/wopox1337/go-amxx-compiler/issues/21), [#26](https://github.com/wopox1337/go-amxx-compiler/issues/26) |
| [#31](https://github.com/wopox1337/go-amxx-compiler/issues/31) | Validate callback names and signatures | [#30](https://github.com/wopox1337/go-amxx-compiler/issues/30) |
| [#32](https://github.com/wopox1337/go-amxx-compiler/issues/32) | Validate format strings and AMXX tags | [#30](https://github.com/wopox1337/go-amxx-compiler/issues/30) |
| [#33](https://github.com/wopox1337/go-amxx-compiler/issues/33) | Analyze handle lifecycle and unsafe access | [#30](https://github.com/wopox1337/go-amxx-compiler/issues/30), [#21](https://github.com/wopox1337/go-amxx-compiler/issues/21) |

### [M7] Modern builds ([#7](https://github.com/wopox1337/go-amxx-compiler/issues/7))

Improve repeatable project builds without changing compilation semantics.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#34](https://github.com/wopox1337/go-amxx-compiler/issues/34) | Implement include dependency graph and build cache | [#14](https://github.com/wopox1337/go-amxx-compiler/issues/14), [#15](https://github.com/wopox1337/go-amxx-compiler/issues/15) |
| [#35](https://github.com/wopox1337/go-amxx-compiler/issues/35) | Implement parallel batch compilation | [#16](https://github.com/wopox1337/go-amxx-compiler/issues/16) |
| [#36](https://github.com/wopox1337/go-amxx-compiler/issues/36) | Add watch mode and project configuration | [#34](https://github.com/wopox1337/go-amxx-compiler/issues/34) |

### [M8] Bytecode optimization ([#8](https://github.com/wopox1337/go-amxx-compiler/issues/8))

Measure and improve bytecode quality with compatibility and VM tests as release gates.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#37](https://github.com/wopox1337/go-amxx-compiler/issues/37) | Establish bytecode performance benchmark suite | [#11](https://github.com/wopox1337/go-amxx-compiler/issues/11) |
| [#38](https://github.com/wopox1337/go-amxx-compiler/issues/38) | Audit existing optimizer and design typed IR | [#37](https://github.com/wopox1337/go-amxx-compiler/issues/37) |
| [#39](https://github.com/wopox1337/go-amxx-compiler/issues/39) | Implement and verify safe optimization passes | [#38](https://github.com/wopox1337/go-amxx-compiler/issues/38), [#13](https://github.com/wopox1337/go-amxx-compiler/issues/13), [#16](https://github.com/wopox1337/go-amxx-compiler/issues/16) |
| [#40](https://github.com/wopox1337/go-amxx-compiler/issues/40) | Evaluate advanced optimizations | [#39](https://github.com/wopox1337/go-amxx-compiler/issues/39) |

### [M9] Integrations ([#9](https://github.com/wopox1337/go-amxx-compiler/issues/9))

Distribute CLI/WASI tools and integrate the shared analysis into editors, CI and Playground.

| Issue | Task | Blocked by |
| --- | --- | --- |
| [#41](https://github.com/wopox1337/go-amxx-compiler/issues/41) | Ship formatter and linter binaries and WASI artifacts | [#23](https://github.com/wopox1337/go-amxx-compiler/issues/23), [#24](https://github.com/wopox1337/go-amxx-compiler/issues/24), [#25](https://github.com/wopox1337/go-amxx-compiler/issues/25), [#27](https://github.com/wopox1337/go-amxx-compiler/issues/27), [#28](https://github.com/wopox1337/go-amxx-compiler/issues/28), [#29](https://github.com/wopox1337/go-amxx-compiler/issues/29) |
| [#42](https://github.com/wopox1337/go-amxx-compiler/issues/42) | Integrate Pawn tooling into HLDS.run Playground | [#41](https://github.com/wopox1337/go-amxx-compiler/issues/41), [#15](https://github.com/wopox1337/go-amxx-compiler/issues/15) |
| [#43](https://github.com/wopox1337/go-amxx-compiler/issues/43) | Implement Pawn language server MVP | [#21](https://github.com/wopox1337/go-amxx-compiler/issues/21), [#23](https://github.com/wopox1337/go-amxx-compiler/issues/23), [#26](https://github.com/wopox1337/go-amxx-compiler/issues/26), [#27](https://github.com/wopox1337/go-amxx-compiler/issues/27) |
| [#44](https://github.com/wopox1337/go-amxx-compiler/issues/44) | Publish CI integration and migration documentation | [#41](https://github.com/wopox1337/go-amxx-compiler/issues/41) |

## Delivery gates

- Compiler correctness: reproducible bug fixtures, expanded differential corpus, VM execution and documented compatibility changes.
- Formatter MVP: CLI, lossless semantics, golden corpus, idempotence and documented style policy.
- Linter MVP: stable rule IDs, config, suppressions, output formats, positive/negative fixtures and explicit safe fixes.
- Native/WASI release: packaged tools, checksums, CI tests and usage documentation.
- Optimization: baseline measurements, semantic equivalence, debug information and VM compatibility; no speculative performance claims.

## Agent execution policy

Select an open implementation issue with all blocking dependencies satisfied. Inspect current code before changing it, reuse existing behavior, make a small focused change, add tests and documentation, and submit a reviewable PR referencing the issue. Close tasks only after the acceptance criteria are met. Do not equate an epic with a single implementation PR.

## GitHub milestones

The nine workstreams have tracking epics. Native GitHub milestones can be created and the existing issues assigned with the repository script:

```sh
gh auth status
bash scripts/sync-roadmap-milestones.sh --dry-run
bash scripts/sync-roadmap-milestones.sh --apply
```

The script uses the currently authenticated GitHub CLI account. It is intentionally opt-in and does not change issue states, labels, assignees or deadlines.
