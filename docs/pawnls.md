# Pawn language server (preview)

Build the standalone command with `go build ./cmd/pawnls`, then configure a
language client to launch `pawnls` over stdio for AMX Mod X / Pawn buffers.
It uses standard LSP framing on stdout, and writes transport errors to stderr.
It does not run the Pawn compiler or load any project files.

The server currently supports initialization, shutdown, full document sync
(open, change, close) and `textDocument/formatting`. It advertises UTF-16
positions, and uses the client's `tabSize` (1–16) and `insertSpaces` settings.
Formatting returns verified whitespace edits only, in the coordinates of the
document snapshot received from the editor. It keeps existing line endings and
does not resolve include files, expand macros, or rewrite unsafe regions.

The server also pushes `textDocument/publishDiagnostics` after opening or
replacing a buffer. It runs the shared `pawnlint` engine with four warnings:
unused private stock functions in `.sma` files, parameters that hide known
functions, unreachable statements after a branch, and repeated tag casts.
It uses only the editor's snapshot: it does not read a project configuration,
resolve SDKs or includes, or substitute these findings for compiler errors.
In particular, when an include or macro obscures the meaning of the source,
these rules skip uncertain code instead of guessing.

Diagnostic ranges use the same UTF-16 coordinates as formatting, including
with Unicode text and CRLF line endings. New full snapshots replace earlier
results; unsupported changes and closing a document clear that document's
results. Stale versions are ignored and version-aware clients receive the
snapshot's version. Diagnostics are pushed in message order, not via a
cancellable pull request. Analysis is limited to 64 KiB per snapshot and
publishes at most the first 128 findings.

Go to Definition jumps to a uniquely resolved declaration in the current
buffer. Hover shows the raw name and declaration kind (for example
`Pawn parameter: client`); it does not infer a type or show SDK documentation.
These two features handle functions, variables, parameters, constants, and
enum members in buffers up to 64 KiB. They return no result when source
recovery, preprocessing, or a conditional makes a binding uncertain. They
do not expand macros, load includes, guess a binding, or read a file URI.
Columns are UTF-16; a column past the line clamps to its end, while a
position between the two code units of a surrogate pair is invalid.

For a specific repeated-tag warning, Quick Fix can propose removing the
second cast (for example `Badge:Badge:value` → `Badge:value`). It is offered
only when the shared `pawnlint` fix planner approves the exact open `.sma`
snapshot and the client supports code action literals, diagnostic data, and
versioned document edits. It proposes one edit for the matching diagnostic.
The language server never applies it or writes a file; the editor decides
whether to apply it to the indicated document version. Diagnostics from
older edits or earlier openings of that document do not offer a fix.

The document outline lists functions, native and forward declarations,
globals, constants, and enums from the same buffer. It groups named enum
members for clients that support hierarchical symbols and gives older
clients a flat list. Whole declaration ranges and separate name ranges
let the editor show the scope and jump directly to a name. The outline
has the same 64 KiB input limit and conservative preprocessing policy
as navigation. Guarded declarations are not listed, and the total is
limited to 256 symbols, including enum members.

Use full text changes, not incremental edits. Individual buffers are capped at
256 KiB, with up to 32 open documents and 4 MiB of retained source. Oversized
buffers are not formatted. The next valid full replacement can recover a
tracked document without reopening it. Cross-file navigation and
other code actions are not yet supported.
