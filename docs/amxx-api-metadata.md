# Versioned AMXX API metadata (internal)

`internal/amxxapi.Build` indexes native declarations and `forward`
prototypes written in AMX Mod X / Pawn include files. A forward is a
**callback candidate**: it does not prove that the loaded module calls it.
This package does not compile or run source.

## Inputs and guarantees

- Pin the SDK identity, revision and individual SHA-256 digests in caller-owned
  metadata. Supply the corresponding file bytes, not URLs or host filenames.
  The builder rejects duplicate names, mismatches and invalid or oversized
  snapshots. It does not look up a release or download a missing file.
- Choose one or more root headers. For a broad catalog, list independent
  module headers as roots; an umbrella header alone can have unresolved
  transitive includes. Index alternative versions separately and compare
  their results using the SDK/revision labels.
- Include search is over that in-memory snapshot: literal quoted or bare
  operands look in its logical root, then the including file's directory,
  followed by the configured SDK directories in order. Angle forms use only
  those configured directories (the snapshot root is the default list).
  Search in each directory uses exact spelling, then `.inc`, `.p`, `.pawn`.
  Case sensitivity is intentional. Absolute paths, traversal, compiler flags,
  OS-specific filename aliases and implicit prefix files aren't modeled.
- Each result keeps the raw Pawn signature and its exact original byte span
  and line. Tags, defaults and variadics are not reserialized. A literal,
  adjacent `#pragma deprecated` or documentation `@deprecated` also carries
  that annotation's source and message, if present. It is not inferred from
  naming or prose. Literal duplicate reachability is deduplicated; conflicting
  same-name declarations are preserved individually.
- A declaration from a proven inactive condition is omitted. Conditions or
  termination points the analyzer cannot prove leave conditional candidates
  rather than invented names. `Observed` means the analyzer saw a raw
  declaration in its active model, not that the macro-expanded compiler
  would accept the signature. Unavailable, unresolved or cyclic includes
  are listed as gaps. Invalid declarations and ambiguous recovered literal
  escapes can be omitted. Do not treat absence from the catalog as proof of
  a missing API.

## Checking against real headers

Unit tests run with `go test ./internal/amxxapi`. An opt-in integration test
accepts the stock AMX Mod X 1.10.0.5490 Playground `includes.json.gz` through
`AMXX_METADATA_SDK_GZIP` and verifies the archive digest before indexing.
A second accepts `AMXX_METADATA_REAPI_INCLUDES`, the public include directory
from ReAPI 5.29.0.358 commit `1c448d06e8c1cebaea061d6b81b94e85f6262649`;
it verifies each selected header independently. Neither fixture is copied
into this repository and the tests never fetch them.

This is the source indexing slice. Wiring calls to SDK symbols and applying
deprecation/compatibility judgments in the linter are separate steps.
