# Formatting after a verified AMXX SDK include

The ordinary `pawnfmt.Format` API preserves lines whose interpretation may
depend on an unresolved include. The opt-in `pawnfmt.FormatResolved` API can
continue indenting after a leading literal `#include <amxmodx>` or
`#include <amxmodx.inc>` when the selected virtual SDK is the official
AMX Mod X 1.10.0.5490 base release (source revision `edfa842d`) or the
same verified closure used by HLDS.run Playground. Other SDKs,
local includes, advanced source macros, and uncertain modes do not get
implicitly trusted.

Callers with the actual compile environment can provide a bounded snapshot:

```go
snapshot := pawnfmt.IncludeSnapshot{
    SDKDigests: sdkDigestManifest,  // SDK-root-relative raw file SHA-256, lower-case hex
    WorkspacePaths: workspacePaths, // every virtual workspace file path, not just open files
}
proof := pawnfmt.VerifyIncludes(snapshot)
result, err := pawnfmt.FormatVerified("scripting/plugin.sma", source, options, proof)
```

For a single file, `FormatResolved` combines these two steps. The snapshot
must represent the compiler's actual virtual search: workspace before SDK,
no additional injected prefix file, and the extension fallbacks supported by
the compiler. An empty or invalid proof runs ordinary formatting. Rebuild the
proof when the SDK, compiler environment, or workspace inventory changes.
Neither verification nor formatting reads files, calls a resolver, or
fetches anything. Hash the bytes already used for the chosen compiler;
do not send SDK content or fetch arbitrary URLs to manufacture a proof.

## What the proof covers

All 26 SDK dependencies reachable from the verified include, even those
inside SDK conditionals, must match the approved byte-exact digests. The
[stock Playground archive](https://github.com/hlds-run/docs/blob/787f6ee16f53380386e8caf9bf41747cefdc95a5/public/playground-runtime/amxx-1.10.0.5490/includes.json.gz)
matches the official closure except for `amxmodx_version.inc`: the
Playground header omits four ASCII spaces at EOF after the final LF.
Both exact digests are recognized for that file only. The proof does not
normalize whitespace or accept other generated version headers. The
siblings of the pinned SDK closure were not assumed to be safe. Potential
workspace shadows, additional SDK candidates of the same name, and a
possible `default.inc` prefix invalidate the proof conservatively. This
check uses the complete path inventory rather than trusting a name like
`amxmodx.inc`. The current source path must be in that inventory.

The reviewed closure has no escape-character or semicolon changes. Its
only function-like macro is `charsmax()`; physical lines containing it are
kept verbatim in resolved mode. The compiler scans same-line macro matches
from their alphabetic start, not from leading indentation. The formatter
still disables inline brace spacing when includes or macro definitions are
present, and never changes joined lines, token spelling, the inside of a
literal, or a newline. Only plain source metadata definitions with a
single integer or simple string value and directly spelled supported mode
pragmas are accepted by this extra proof. Source pattern macros, stringizing
macros, indirect pragma arguments or names, and a non-default invocation
mode all fall back. The pinned SDK can still influence other compiler
settings (such as rational-number tags); this is not a full preprocessor.

The planner uses a private, same-length analysis mirror with just the
verified include replaced by an inert directive. Actual edits still target
the original source, protected directives are never touched, and the
original and mirrored token/CST shapes must both remain equivalent. Later
unknown includes and conditional arms remain blocked as before.
Indentation warnings can change; compile to verify code with stricter
warnings.

## Validation

```sh
go test ./internal/pawnfmt -run 'Resolved|Verified'
AMXX_REFERENCE=/path/to/original/amxxpc \
AMXX_FORMAT_SDK=/path/to/amxmodx-1.10.0.5490/addons/amxmodx/scripting/include \
go test ./internal/pawnfmt -run TestResolvedIncludePinnedStockParity -v
```

The stock-compiler fixture has a genuine `charsmax()` call and uses
`__LINE__` and an object macro. It requires nonzero formatting edits and
byte-identical AMXX output at `-d0`. Separate golden and fallback cases
exercise BOM/CRLF, nested mode changes, SDK/workspace shadows, malformed
directives, custom stringizing macros, and later unknown conditionals.
