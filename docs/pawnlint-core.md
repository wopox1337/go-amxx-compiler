# pawnlint core

The core applies rules to a raw Pawn concrete syntax tree. It is an internal Go package for the future CLI/editor integrations, not a new command in this change. It does not change the compiler or read files from disk. Its raw rules do not expand macros or guess which preprocessor branches run. An embedder can separately provide exact stock SDK include evidence for a small subset of rules.

## Configuration

```json
{
  "rules": {
    "style.todo-comment": "info"
  },
  "overrides": [
    { "files": "examples/**/*.sma", "rules": { "style.todo-comment": "warning" } },
    { "files": "examples/generated/**", "rules": { "style.todo-comment": "off" } }
  ]
}
```

Rule IDs use lowercase `category.rule-name` and do not depend on diagnostic text. Severity is `off`, `info`, `warning` or `error`. Resolution is rule default, then project setting, then matching overrides in order (last assignment to that rule wins). The demonstration rule `style.todo-comment` is off by default. When enabled it reports leading `TODO:` in a line comment, not in strings or block comments. These are lint findings; a caller, not the engine, decides whether any severity fails a build.

Use clean project-relative slash paths. Segment globs follow Go's `path.Match` for `*`, `?` and `[]`; a whole segment `**` also matches zero or more directories (or path segments at the end). A bare `*.sma` only matches project-root files. Paths and rule IDs are case-sensitive and there is no filesystem access during matching. JSON parsing rejects duplicate/unknown fields and invalid types. Setup rejects unknown rule IDs, invalid severities, empty override settings and invalid path patterns even if an override matches no files.

## Local suppression

For one line, put a standalone comment immediately above the line whose finding should be hidden:

```pawn
// pawnlint-disable-next-line style.todo-comment -- tracked in the map cleanup issue
// TODO: update the old map name.
```

For a whole file, add a standalone comment in its header, before the first
`#include`, other preprocessor directive, or code:

```pawn
// pawnlint-disable-file style.todo-comment -- imported file, tracked upstream
#include <amxmodx>
```

This applies to the named rules in that file only, not the rest of the
workspace or included files. Both forms take comma-separated rule IDs and
a nonempty reason after `--`. Wildcards and disabling all rules without IDs
are not supported. The next-line form covers only findings **starting** on the next physical line, never a later nonblank line or a whole block. Multiple IDs are validated together. A typo, duplicate ID, missing reason, or misplaced file directive produces `pawnlint.suppression`, a warning that cannot itself be suppressed or configured; an invalid directive suppresses nothing. Comments within conditional branches, unsafe lexer spans or parser recovery regions do not apply suppressions. The linter does not change `#pragma` or compiler diagnostics.

## Engine contract

- `DecodeConfig` validates the JSON object. `New(config, extraRules ...)` validates IDs/settings and snapshots configuration. Rules have an ID, a default severity and a check callback. Registered rules run by ID and should be stateless when reused across goroutines.
- `Engine.Analyze` takes named buffers and optional per-file parser settings, parses each file once, and passes read-only CST and lexer data to callbacks. Rules report with `Context.Emit`. An invalid span/message aborts analysis with a rule error instead of returning corrupt coordinates. Directives and conditional spans, malformed/uncertain tokens, and affected top-level units containing parser recovery are not eligible for output. Text following a definite `#endinput` is skipped. `Context.Definite` helps a rule exclude all such evidence, not just its reporting span.
- Byte spans are zero-based and half-open, physical line and byte column are one-based; CRLF counts as one line break. Unicode/editor columns must be converted separately. Findings sort by path, start byte, end byte, rule ID, severity and message; exact duplicates collapse. Source buffers and CST must not be modified by callbacks.
- Raw syntax can show that a token is present, not that a symbol resolves or code executes. Even a definite raw span may be changed by macros. Rules that need semantic certainty must wait for explicitly resolved facts. CST recovery, conditional and lexical filtering protect the reporting location, but are not proof for data inferred from some other span.

## Opt-in language rules

| Rule | What it reports |
| --- | --- |
| `scope.unused-private-stock` | A `static stock` function without any source reference in a self-contained `.sma`. Ordinary unused declarations (compiler warnings 203/204) and reusable stocks in includes are not reported. |
| `scope.parameter-shadows-function` | A parameter whose spelling hides a unique, known file-scope function. Ordinary variable shadowing is left to compiler warning 219. |
| `flow.unreachable-after-branch` | The statement after a simple two-arm `if` when one arm returns and the other exits. Direct returns and two branches that both return remain the compiler's warning 225. Functions containing labels or `goto` are excluded. |
| `amxx.literal-format` | A fixed-argument string literal in a verified or explicitly annotated formatting native describes more arguments than the call supplies. Requires the opt-in evidence below. |
| `amxx.literal-format-type` | Source literals and unambiguous scalar/array declarations that mismatch supported format operands; off by default. |
| `amxx.array-after-destroy` | `ArraySize` receives the same local handle immediately after a stock `ArrayDestroy` in the same block. Off by default; requires verified stock SDK evidence. |
| `amxx.trie-after-destroy` | `TrieGetSize` receives the same local handle immediately after stock `TrieDestroy`; same proof requirements. |
| `amxx.datapack-after-destroy` | `GetPackPosition` receives the same local handle immediately after stock `DestroyDataPack`; same proof requirements. |
| `amxx.empty-array-read` | `ArrayGetCell` reads a literal index immediately after verified fresh `ArrayCreate` or `ArrayClear` on the same local handle. |
| `amxx.discarded-handle` | A standalone call to a verified resource constructor discards a handle that would be needed for cleanup. |
| `amxx.invalid-array-cell-size` | The first positional argument of stock `ArrayCreate` is a nonpositive decimal integer literal. |
| `amxx.missing-literal-callback` | A provably absent source name used as a callback in a byte-verified stock SDK. Requires the opt-in evidence below. |
| `amxx.literal-callback-arity` | A same-file public handler requires more arguments than a verified stock dispatcher supplies. |
| `amxx.deprecated-native` | A call bound to an explicitly deprecated native in a byte-verified stock SDK. Requires the opt-in evidence below. |
| `amxx.enum-initializer-ellipsis` | File-scope scalar initialization such as `new row[Rows] = { -7, ... };` when the dimension resolves to a simple enum root, not an ordinary count. |
| `tags.repeated-cast` | Two consecutive casts to the same resolved source tag, such as `Badge:Badge:value`. This is not a compiler tag mismatch. |

All are off by default. Enable them by ID in project configuration or an
override, and use any supported severity. The
[example configuration](../internal/pawnlint/testdata/language/config.json)
enables the baseline language checks. An unresolved include, any macro directive, and unknown
directives make these rules opt out rather than guessing what preprocessing
will produce. Findings also exclude unknown conditional arms and recovered
spans. They do not prove a plugin builds or replace the compiler's warnings.
The existing comment rule is independent of these semantic gates.

### Enum layout versus numeric extent

In `enum _:Rows { First, Second, End }`, the root `Rows` describes
fields. In `new row[Rows] = { -7, ... };` the ellipsis does not
repeat `-7` into the remaining fields. By contrast, `[3]` or the
enum **member** used as a numeric count has ordinary flat array behavior.
Use explicit field entries if the layout matters, or a numeric extent if
you want an array of repeated cells. See the [VM regression](compiler-regressions.md).

The opt-in rule deliberately checks only a single nonzero decimal seed
followed by outer `...`, on a file-scope dimension bound to an earlier
simple enum of at least two scalar fields. It skips nested field
initializers, computed extents, custom offsets or steps, zero-filled
arrays, includes, macros, and ambiguous or recovered source. It changes no
compiler warning, source or bytecode and offers no automatic fix.

## Optional stock SDK include evidence

An embedder can attach `File.StockIncludes` to enable
`flow.unreachable-after-branch`, `amxx.deprecated-native`, and
`amxx.missing-literal-callback`, `amxx.literal-callback-arity`, `amxx.literal-format`, `amxx.literal-format-type`,
`amxx.array-after-destroy`, `amxx.trie-after-destroy`,
`amxx.datapack-after-destroy`, `amxx.empty-array-read`, `amxx.discarded-handle`,
and `amxx.invalid-array-cell-size` in a file
with known includes:

```go
file.StockIncludes = &pawnlint.StockIncludes{
    SDK:              pawnlint.StockAMXX1105490,
    NoImplicitPrefix: true,
    ReadResolved:      selectedAngleInclude,
    NoExternalSymbols: true, // required only for SDK symbol analysis
}
```

`ReadResolved` must return the actual bytes that the selected compiler
would load for the requested angle include, in its configured search order.
Do not substitute the stock SDK file for a workspace override. Set
`NoImplicitPrefix` only if no `-p`, implicit `default.inc`, or external
text macro preamble will be read. The linter never reads the filesystem on
its own.

The proof checks SHA-256 for the entire 26-header `<amxmodx>` closure from
[pinned AMXX source](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e/plugins/include);
the pinned `<fakemeta>` and `<hamsandwich>` dependencies are also allowed;
the official 1.10.0.5490 generated version header and the exact stock
Playground variant (which omits four ASCII spaces at EOF) are also
recognized. Other byte variants are not considered equivalent. All macro prefixes in these headers count as possible substitutions, even in
unknown SDK branches. A root prefix collision, altered or missing header,
quoted/custom dependency, unsupported directive, or late include makes this
rule decline. It also declines affected procedures with implicit terminators
or recovered syntax. The stock native deprecation, callback and literal-format checks additionally need
`NoExternalSymbols`: set it only if the compiler receives no extra symbols
or defines from flags, configuration, or the embedder. It analyzes an entry
`.sma` up to 32 KiB and warns only when a call has one unambiguous SDK native
binding and its original declaration has an adjacent deprecation annotation.
For example, the pinned `<amxmodx>` marks `md5()` deprecated in favor of
`hash_string()`. The finding points at the callee and includes the annotation,
without suggesting an automatic rewrite or replacing the compiler's own
deprecation warning. Unverified include closures, name collisions, conditional
or macro-generated calls, and incomplete bindings produce no warning.

With that same evidence, `amxx.literal-format` checks the direct variadic
arguments of `format`, `formatex` and `fmt` when the entire format is
a plain source literal. For example, `fmt("%d %s", 42)` describes two
values but supplies only one. In verified stock AMXX code, the rules also
read nested parentheses and same-line literal joins, such as
`server_print(("Score %" + "d"), 7)`. With the verified stock escape mode,
standalone literals may also contain `^n`, `^r`, and `^t`, for example
`server_print("Score: %d^n", 7)`. These escapes don't consume arguments.
It also recognizes the single-digit chat color controls `^1` through `^4`,
including a semicolon terminator, in one standard literal:
`client_print_color(0, 0, "^4Score: ^1%d", 7)`. It does not interpret
`^0`, multi-digit decimal escapes, or hex escapes.
For verified stock AMXX formats, a bounded positive width can follow
either flag order, as in `%-08d` or `%0-8d`. Both require one value;
other noncanonical flag patterns are not inferred.
Joins with computed strings, escapes, or segments on separate source lines
are not inferred.

`%%` is an escaped percent, not an
argument. The message describes the source contract; a destination
buffer can truncate output before reaching a missing value. This initial
rule does not infer operand tags or array shapes, check surplus arguments,
or interpret other escapes, named/defaulted
arguments, or the forwarded argument vectors in `vformat` and `vdformat`.

For a verified stock formatter, plain `%L` needs a language or player
selector and a translation key; `%l` needs only the key. For example,
`client_print(id, print_chat, "%L", id)` is missing the key. A dictionary
entry can consume more values at runtime, so the arity rule reports only
a minimum and the type rule does not check localization formats. An
unknown directive or a source macro the verifier cannot model (for
example, a `LANG_SERVER` operand) still makes the rule abstain. Custom
format contracts do not opt into stock AMXX translation semantics.

A same-file `stock` adapter can also be checked without a special comment
when it passes its destination, size, and unmodified format parameter
straight to the verified `vformat` native:

```pawn
stock make_text(out[], size, const pattern[], any:...)
{
    return vformat(out, size, pattern, 4);
}
```

For this declaration, `make_text(out, charsmax(out), "%d")` needs one
more argument. The fourth parameter to `vformat` is the index of the
wrapper's first variadic argument, counting from one.

A same-file logger can instead format into a fixed local buffer first:

```pawn
stock audit(const pattern[], any:...)
{
    new buffer[128];
    vformat(buffer, charsmax(buffer), pattern, 2);
    server_print("%s", buffer);
}
```

`audit("Score: %d")` is missing an argument; `audit("Score: %d", 7)`
supplies it. The rule recognizes the verified stock `charsmax(buffer)`
or `sizeof(buffer) - 1`, and the final `server_print`, `log_amx`, or
`log_message` call passing that buffer through `"%s"`. It does not infer a
contract if the format can change before `vformat`, forwarding is
conditional, or the native or macro has been replaced.

In a workspace with verified local include lookup, a quoted project header
that contains only native declarations can coexist with the pinned SDK.
It may start with ordinary line comments followed by the conventional `#if defined _name_included`,
`#endinput`, `#endif`, `#define _name_included` guard on separate
lines. Lint still checks the verified SDK calls without requiring any new
source syntax. It declines if the guard name is shared, referenced elsewhere
in the checked sources, or may come from external definitions. An ordinary
variadic declaration alone does not establish that a custom native
interprets percent sequences.

The same checks cover the pinned stock SDK's direct formatting calls,
including the console and HUD printers, logging, formatted commands, and
`fprintf`. For example, `server_print("%s")` needs a
string argument; `server_print("100%%")` does not. A literal in an ordinary
assignment or a call without a verified formatting contract is not checked.

### Custom formatting natives

Opt in with a standalone comment directly above the native declaration:

```pawn
// pawnlint-format 2 4
native notify(id, const text[], flags, any:...);

public example()
{
    notify(0, "%d", 0);    // Missing the value for %d.
    notify(0, "%d", 0, 7); // The fourth argument supplies it.
}
```

The two one-based positions identify the format string and the first direct
variadic argument. The declaration must have a plain `text[]` or
`const text[]` format parameter and a final `...` or `any:...` parameter
at the second position. The annotation is a promise that the native uses AMXX
format specifiers with direct variadics. It changes neither compiled code nor
rule severity. Ambiguous calls and invalid annotations are ignored. This
currently works when the declaration and call are in the same file and the
binding is definite, including an entry with a verified stock include closure.

Project headers can also declare contracts when the entire quoted include
chain is in the lint input. For example, pass both files to
`pawnlint plugin.sma api/notify.inc` with the format rule enabled, where
`plugin.sma` uses `#include "api/notify.inc"`. Header paths resolve relative
to the including file. A competing path in the supplied snapshot, including
a case variant or a header too large to analyze, prevents the rule from
choosing a declaration. Nested quoted includes work, but unknown headers,
duplicates, cycles, macro/conditional guards and angle includes are not
checked by this project proof. It does not read extra files or activate
stock SDK-only rules.

An embedding caller that supplies the verified stock SDK and confirms the
absence of local SDK shadows can also check an entry at the workspace root
that mixes verified SDK includes with direct quoted project includes,
for example `#include "api/notify.inc"`. Plain native declarations in these
leaf headers require no annotations or tool-specific configuration: verified
SDK calls remain checked. An unannotated third-party native is not treated
as a formatter based on its signature alone. The header must not contain
preprocessor directives or tokens subject to SDK macro substitution. Only
the two format rules use these mixed bindings.

The separate opt-in `amxx.literal-format-type` rule uses the same fixed
literal formats and points at the mismatched operand. It checks obvious
literal mismatches, such as `fmt("%d", "42")`, and the declared shape of
an unambiguous variable or simple function parameter in the same file. For example, `new values[2]` passed
directly to `%d` is an array, not a scalar; pass the intended element instead.
A declared scalar passed to `%s` is also flagged. An array passed to `%s`
is not proof of a valid string. A scalar declared with the verified SDK's
`Float:` tag also warns with `%d`, `%i`, or `%u`: these specifiers print
the cell as an integer, not as a float. Use `%f` to print the float or
`floatround(value)` to convert it. Hexadecimal and binary output may be
intentional raw-bit inspection; they do not get this tag warning.

With verified stock AMXX formatting, `server_print("%.2f", 42)` also warns:
the [AMXX formatter](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/amxmodx/format.cpp#L644-L648) reads the cell as binary32 bits, not as the number 42 converted to a
float. Write `42.0` to print a float or use `%d` for an integer. This check
is limited to positive decimal integer literals below 2²³, whose bits
represent subnormal floats. It leaves zero, larger integers, nondecimal
spellings, casts and computed values alone. A custom format annotation
does not establish this stock runtime behavior.

In verified stock AMXX, parentheses around a single operand preserve this
check: `fmt("%s", ((42)))` still points at `42`.

For example, in `stock show_count(count)`, `server_print("%s", count)`
warns on `count`: use `%d` for that scalar parameter. This declaration check
abstains on reference and multi-tag parameters, indexed/computed expressions,
explicit casts, and unresolved or conditional bindings. Local macro
definitions disable the declaration proof, not existing literal checks.
Packed/raw literals and runtime tag conversions remain outside the rule.

The opt-in `amxx.array-after-destroy` rule reports `ArrayDestroy(items);`
immediately followed by `ArraySize(items)` or `return ArraySize(items)` in
the same block. Both names must bind to the verified stock natives and
both arguments must refer to the same local variable. Labels, intervening
statements, aliasing, array elements, and conditional paths are not modeled.
The companion rules apply the same proof to `TrieDestroy` → `TrieGetSize`
and `DestroyDataPack` → `GetPackPosition`. All three rules are off by
default and do not provide general ownership, iterator, or bounds analysis.

The opt-in `amxx.empty-array-read` rule points at the literal index in
`ArrayGetCell(items, 0)` after a fresh `new Array:items = ArrayCreate(1, 16)`
or `ArrayClear(items)` in the same block. Reserved capacity allocates room
for items but does not insert them. No warning is emitted across intervening
statements, aliases, conditional paths, or computed indices. These checks do
not track capacity, element counts, or arbitrary offsets through the program.

The opt-in `amxx.discarded-handle` rule reports a standalone `ArrayCreate()`,
`TrieCreate()`, `CreateDataPack()`, `menu_create(...)`, or `fopen(...)` bound
to its verified stock native. If the call succeeds, the caller has lost the
handle needed for cleanup. The rule does not follow ownership through saved,
returned or passed handles, or inspect nested expressions.

The opt-in `amxx.invalid-array-cell-size` rule reports the argument in examples
such as `ArrayCreate(0)` or `ArrayCreate(-1, 16)`. Stock AMXX rejects a
nonpositive element width before allocating. The second argument is reserve
capacity, so `ArrayCreate(1, 0)` is valid. The check is limited to direct
signed decimal literals in positional calls; named arguments, constants and
computed widths are not evaluated. If an invalid size is recognized in a
standalone call, only the size rule can report it, because no handle is created.

SDK evidence is not a JSON setting and is never discovered automatically.
On native CLI builds, use `pawnlint -stock-amxx-include /path/to/stock/include`
with an explicit rule severity in the lint configuration. Browser embedders
must provide their own verified include resolver; this rule adds no network
or disk access to the core. Check the engine fixture with a pinned include
directory:

```sh
AMXX_STOCK_INCLUDE_DIR=/path/to/stock/include \
AMXX_REFERENCE=/path/to/amxxpc \
go test ./internal/pawnlint -run '^TestStockAMXX1105490Flow$'
```

To check the native-binding path against the exact browser SDK package:

```sh
AMXX_METADATA_SDK_GZIP=/path/to/includes.json.gz \
go test ./internal/pawnlint -run '^TestStockAMXX1105490(DeprecatedNative|LiteralFormat)$'
```

With `amxx.missing-literal-callback` enabled, a verified call such as
`set_task(1.0, "RoundTimre")` points at the string if no source declaration
could supply that name. Four stock natives are checked:

| Native | Callback argument (counting from 1) |
| --- | ---: |
| `register_clcmd` | 2 |
| `set_task` | 2 |
| `RegisterHam` | 3 |
| `register_forward` | 2 |

The slots match the pinned [core implementation](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/amxmodx/amxmodx.cpp#L1687),
[Ham](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/modules/hamsandwich/hook_native.cpp#L592), and
[Fakemeta](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/modules/fakemeta/forward.cpp#L863).
The check only handles plain positional string literals with an ASCII Pawn
identifier. It does not interpret computed/escaped strings, named arguments
or selector-dependent signatures, and does not guarantee that a declaration
actually exports the name or has the right parameters. All plausible same-name
declarations veto a warning; unknown SDKs (including ReAPI and custom include
overrides) also cause it to abstain. No automatic rewrite is offered.

Enable the separate `amxx.literal-callback-arity` rule to catch an ordinary
same-file `public` command handler with four or more required parameters.
The pinned [command dispatcher](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/amxmodx/meta_api.cpp#L1150)
passes three cells: the player index, access flags, and command ID. Fewer
parameters are valid when a handler ignores trailing values.

For stock `set_task`, omitting the fifth argument or passing a plain decimal
`0` means the timer passes only its ID. A proven positive decimal length
means it passes the array and then the ID, regardless of scheduling flags.
See the pinned [task dispatcher](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/amxmodx/CTask.cpp#L125).
The rule skips computed or named lengths, dynamic names, alternative
export forms, and ambiguous or nonlocal declarations; it does not infer types.

The selector-based check requires a direct reference to the verified SDK
enum member. Raw numbers, computed selectors and macro aliases are not
interpreted. The generated stock Fakemeta table contains 124 selectors whose
Pawn and native enum name and ordinal agree and whose forward registration
is a single fixed signature. Alias spellings and complex registrations are
intentionally unchecked. For Ham the generator proves 428 selectors against
the Pawn and C++ enum ordinals, hook table keys and fixed forward factories.
Removed hooks, mismatched keys and complex factories remain unchecked.
The warning points at the first formal that the dispatcher does not supply.
Identical registrations share one finding at that declaration. Suppressions
before either the offending formal or the original callback literal still work.
These checks count arguments; they don't establish parameter types or whether
an engine or mod provides the selected hook. For example:

| Arguments supplied | Fakemeta `register_forward` | `RegisterHam` |
| ---: | --- | --- |
| 0 | `FM_StartFrame` | |
| 1 | `FM_Spawn`, `FM_Think`, `FM_ClientDisconnect` | `Ham_Spawn`, `Ham_Think` |
| 2 | `FM_Use`, `FM_Touch` | `Ham_Touch` |
| 3 | | `Ham_Killed` |
| 5 | | `Ham_TakeDamage` |

To verify the checked-in tables against the pinned SDK source, run
`python3 scripts/generate-stock-callbacks.py --check /path/to/amxmodx`
with `gofmt` on your PATH. The generator checks the SHA-256 of all seven
input files before accepting them.

See the pinned [Fakemeta registrations](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/modules/fakemeta/forward.cpp#L1303),
[Ham hook table](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/modules/hamsandwich/hook_native.cpp#L40)
and [forward factories](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/modules/hamsandwich/hook_create.cpp#L16).

## Cyclomatic complexity (`flow.cyclomatic-complexity`)

This maintainability rule is off by default. To enable it with a project-wide
threshold, set its severity and optionally provide `complexity` options:

```json
{
  "rules": { "flow.cyclomatic-complexity": "warning" },
  "complexity": { "max": 20, "variant": "classic" }
}
```

The check reports the function name only when its score is **greater than the
limit**. The default `max` is 20 (zero is allowed) and the default `variant` is
`classic`. Path overrides can change the rule's severity, including turning
it off; the options themselves are project-wide. This is a lint finding,
not a compiler error or an automatic refactoring.

A function starts at 1. Each `if` (including `else if`), `for`, `while`, `do … while`,
ternary `?:`, or short-circuit `&&` and `||` in the body adds 1. In classic
mode each non-default `case` arm adds 1: a Pawn comma list or range is one arm,
not separate branches. In modified mode every `switch` adds 1 instead,
irrespective of its cases. Branching inside an arm counts in either variant.

For example with `max: 2`:

```pawn
// Reports 3: baseline + if + &&.
can_open_menu(player, enabled)
{
    if (player && enabled)
        return 1;
    return 0;
}

// No finding: exactly 2, the baseline plus &&.
can_open_menu(player, enabled)
{
    return player && enabled;
}
```

This applies to parsed, written source, not a bytecode control-flow graph.
Comments, strings, parameter defaults and compile-time case labels do not
count. The check does not expand macros, infer read-time includes, or
calculate paths through `goto`. Functions with unresolved conditional
directives or recovered syntax are skipped rather than partially counted.
When an include makes lexical settings uncertain, the existing explicit
stock SDK proof can enable analysis for eligible inputs. For an intentional
exception, put `// pawnlint-disable-next-line flow.cyclomatic-complexity -- reason`
immediately before the declaration or disable the named rule for that path.
