# Legacy Pawn compiler regression catalog

This catalog separates intentional AMX Mod X dialect behavior from compiler
defects and compatibility-sensitive surprises. The historical comparison is
[AMX Mod X at edfa842](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e)
and the Go port's [v0.2.0 compatibility release](https://github.com/wopox1337/go-amxx-compiler/releases/tag/v0.2.0).
Historical observations were checked at `361002f`. An observation is
not an instruction to preserve incorrect semantics forever: a later change
must document the compatibility impact and assert the intended behavior.

| Report | Classification | Pinned baseline and current behavior | Acceptance target |
| --- | --- | --- | --- |
| [AMXX #927](https://github.com/alliedmodders/amxmodx/issues/927) | Legacy enum-shape semantics; ambiguous initializer deserves a diagnostic | An enum **root** used as a dimension carries its field layout, not just its numeric size. The scalar ellipsis does not fill the remaining enum fields. A three-cell array sized with a plain enum **member** or literal does get three copies. The fixture checks actual DATA, not a decompiler's guessed type. | Preserve explicit enum-field initialization. Warn when a scalar progression on an enum-shaped array is silently ignored, or document a compatibility mode before changing its meaning. Use a plain count constant for a homogeneous array. |
| [AMXX #1074](https://github.com/alliedmodders/amxmodx/issues/1074) | Fixed tag propagation in homogeneous arrays | Historically, an enum offset (named or anonymous) replaced the array element's tag and selected the mixed Float/untyped overload; a cast to `_:` removed the index warning for a named enum but did not change the emitted overload. The Go compiler excludes anonymous untagged constants from enum field interpretation and otherwise requires the original enum tag to match the dimension's declared index tag. These offsets into `Float:coordinates[3]` now emit the same Float+Float code as the corresponding numeric offset, with or without the cast. | This intentionally changes AMX for affected expressions, not index diagnostics: each mismatched index still produces warning 213. Genuine enum-shaped arrays retain per-field tags and multi-cell field access. An explicitly named, untagged enum and an untagged dimension still match under the legacy rules. For compatibility with old compilers, use a plain numeric offset or an untagged macro containing that number. |
| [AMXX #820](https://github.com/alliedmodders/amxmodx/issues/820) | Intended dialect behavior, not a compiler bug | AMX Mod X uses a caret escape by default. A backslash works after `#pragma ctrlchar '\'`; without the pragma the compiler rejects that syntax. Both valid forms produce the same quoted string data. | Keep the three tests and teach the configured escape mode in tools. Do not silently reinterpret C-style escapes under the default dialect. |
| [AMXX #922](https://github.com/alliedmodders/amxmodx/issues/922) | Historical debug metadata correctness issue; fixed in current Go main | The source history records a legacy discrepancy between the debug length and the serialized records. v0.2.0 preserves the compatibility layout; main [e083044](https://github.com/wopox1337/go-amxx-compiler/commit/e083044d86f6ff4d3ab2f74a6c05a958c65aceba) declares the length of the actual serialized records. Existing serializer and container tests cover the format. | Retain exact bounds and canonical serialization in new output. Use the existing defensive checks for malformed metadata; this catalog does not reproduce an unsafe reader scenario. |
| Historical wrapper output selection | Already fixed in Go main | The original wrapper could look for a binary after a compile error or after generating an assembly/listing. Current tests check explicit artifact selection and failure behavior independently of diagnostic wording. | Preserve the distinction between compile errors and successful nonbinary outputs. Use `TestCompiler` and `TestCompilerOutputPaths` for CLI compatibility. |

See the pinned [enum-dimension and initializer implementation](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/compiler/libpc300/sc1.c#L2475-L2655)
and the [SDK floating-point overloads](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/plugins/include/float.inc#L270-L301).
The overload fixture uses a minimal local pair of declarations to distinguish
mixed types from Float+Float without installing an SDK or a game server.

## Running the tests

```sh
go test ./internal/compat -run 'TestLegacyCompilerRegressions|TestCompilerEnumIndexTags' -v
go test ./internal/amxx
```

Set `AMXX_REFERENCE` to an absolute path to the pinned original compiler
(or v0.2.0 `amxxpc`) to verify the historical #1074 divergence and
byte-for-byte parity for genuine enum-shaped arrays. The #1074 test checks
diagnostic counts, native dependencies, and decoded `-d0` AMX bytes;
it does not require a live game server. The remaining language cases are
compatible with both compilers. The [original VM check](../scripts/check-vm.sh)
also reads enum-shaped and flat initializer values from compiled plugins in
all five tested modes; it compares against the pinned C compiler when
`AMXX_VM_REFERENCE` is set. The debug serializer tests cover #922
separately, without depending on legacy padding bytes.

### Combining multiple source files

The pinned C frontend emits an unquoted `#file` when it joins multiple
input files, but the directive parser expects a quoted filename. Keep the
filename quoted (including names with spaces) and separate a source that
ends without a newline from the next directive. Cleanup removes only the
reserved temporary file, not the current logical filename selected by
`#file`. On WASI the compiler can create that temporary file inside the
project if `/tmp` is not preopened; temporary-file creation errors use a
compiler diagnostic rather than leaving a null file handle in the parser.
