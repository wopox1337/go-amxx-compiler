# Legacy Pawn compiler regression catalog

This catalog separates intentional AMX Mod X dialect behavior from compiler
defects and compatibility-sensitive surprises. The historical comparison is
[AMX Mod X at edfa842](https://github.com/alliedmodders/amxmodx/tree/edfa842d75d261bce362d40642a8c9731f75529e)
and the Go port's [v0.2.0 compatibility release](https://github.com/wopox1337/go-amxx-compiler/releases/tag/v0.2.0).
The main-line observations below were checked at `361002f`. An observation is
not an instruction to preserve incorrect semantics forever: a later change
must document the compatibility impact and assert the intended behavior.

| Report | Classification | Pinned baseline and current behavior | Acceptance target |
| --- | --- | --- | --- |
| [AMXX #927](https://github.com/alliedmodders/amxmodx/issues/927) | Legacy enum-shape semantics; ambiguous initializer deserves a diagnostic | An enum **root** used as a dimension carries its field layout, not just its numeric size. The scalar ellipsis does not fill the remaining enum fields. A three-cell array sized with a plain enum **member** or literal does get three copies. The fixture checks actual DATA, not a decompiler's guessed type. | Preserve explicit enum-field initialization. Warn when a scalar progression on an enum-shaped array is silently ignored, or document a compatibility mode before changing its meaning. Use a plain count constant for a homogeneous array. |
| [AMXX #1074](https://github.com/alliedmodders/amxmodx/issues/1074) | Verified type/codegen defect in a homogeneous Float array indexed by an enum member | One tagged index on a Float array emits warning 213 and selects the mixed Float/untyped overload; a numeric index uses Float+Float. In the fixture, casting that enum member to `_:` removes the warning but **does not** change the emitted overload. Do not present that cast as a verified workaround. | Preserve the element's Float tag for a homogeneous array, or reject the ambiguous expression explicitly. For portable code today, use a plain numeric index or a macro containing that numeric value. Do not change intended per-field tags on genuine enum-shaped arrays. |
| [AMXX #820](https://github.com/alliedmodders/amxmodx/issues/820) | Intended dialect behavior, not a compiler bug | AMX Mod X uses a caret escape by default. A backslash works after `#pragma ctrlchar '\'`; without the pragma the compiler rejects that syntax. Both valid forms produce the same quoted string data. | Keep the three tests and teach the configured escape mode in tools. Do not silently reinterpret C-style escapes under the default dialect. |
| [AMXX #922](https://github.com/alliedmodders/amxmodx/issues/922) | Historical debug metadata correctness issue; fixed in current Go main | The source history records a legacy discrepancy between the debug length and the serialized records. v0.2.0 preserves the compatibility layout; main [e083044](https://github.com/wopox1337/go-amxx-compiler/commit/e083044d86f6ff4d3ab2f74a6c05a958c65aceba) declares the length of the actual serialized records. Existing serializer and container tests cover the format. | Retain exact bounds and canonical serialization in new output. Use the existing defensive checks for malformed metadata; this catalog does not reproduce an unsafe reader scenario. |
| Historical wrapper output selection | Already fixed in Go main | The original wrapper could look for a binary after a compile error or after generating an assembly/listing. Current tests check explicit artifact selection and failure behavior independently of diagnostic wording. | Preserve the distinction between compile errors and successful nonbinary outputs. Use `TestCompiler` and `TestCompilerOutputPaths` for CLI compatibility. |

See the pinned [enum-dimension and initializer implementation](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/compiler/libpc300/sc1.c#L2475-L2655)
and the [SDK floating-point overloads](https://github.com/alliedmodders/amxmodx/blob/edfa842d75d261bce362d40642a8c9731f75529e/plugins/include/float.inc#L270-L301).
The overload fixture uses a minimal local pair of declarations to distinguish
mixed types from Float+Float without installing an SDK or a game server.

## Running the tests

```sh
go test ./internal/compat -run '^TestLegacyCompilerRegressions$' -v
go test ./internal/amxx
```

Set `AMXX_GO_COMPILER` to an absolute path to a separately built v0.2.0
`amxxpc` to replay the same fixtures against the compatibility tag. Tests for
the three language cases passed on both Go builds, and all six accepted
fixtures emitted matching decoded `-d0` AMX bytes in the original C compiler
WASM build. The #1074 regression checks warnings and emitted native
dependencies, not a live game-server run. The ordinary debug serializer tests
cover #922 separately, without depending on legacy padding bytes.
