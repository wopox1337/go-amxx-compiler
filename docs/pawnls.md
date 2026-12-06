# Pawn language server (formatting preview)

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

Use full text changes, not incremental edits. Individual buffers are capped at
256 KiB, with up to 32 open documents and 4 MiB of retained source. Oversized
buffers are not formatted. The next valid full replacement can recover a
tracked document without reopening it. Diagnostics, hover, definitions, and
code actions are outside this first implementation.
