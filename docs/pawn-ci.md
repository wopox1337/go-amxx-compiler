# Check an AMX Mod X plugin in CI

Start by running the same lint and build commands in CI that you run locally.
Keep your sources in Pawn and keep your project's existing SDK. You can try
the Go compiler and linter from a pinned source revision before replacing your
original `amxxpc` job. This example does not require a toolchain release asset.

## GitHub Actions example

Save this as `.github/workflows/pawn.yml`. It assumes the entry is
`scripting/plugin.sma` and that your project makes the exact AMXX SDK include
directory available at `sdk/amxx/scripting/include`. Adjust those two paths
and keep the same include order, defines, and compiler flags as your existing build.

```yaml
name: Pawn checks

on: [pull_request, push]

permissions:
  contents: read

env:
  PAWN_TOOLCHAIN: '2b05e7fe68e8d6b705aa9d8f7552c89634d16b56'
  SDK_INCLUDE: sdk/amxx/scripting/include

jobs:
  pawn:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          repository: wopox1337/go-amxx-compiler
          ref: ${{ env.PAWN_TOOLCHAIN }}
          path: .pawn-toolchain
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: .pawn-toolchain/go.mod
          cache-dependency-path: .pawn-toolchain/go.sum
      - name: Build the pinned Pawn toolchain
        working-directory: .pawn-toolchain
        shell: bash
        run: |
          test "$(git rev-parse HEAD)" = "$PAWN_TOOLCHAIN"
          CGO_ENABLED=0 go build -mod=readonly -trimpath -o "$RUNNER_TEMP/pawn" ./cmd/pawn
      - name: Build the plugin
        shell: bash
        run: |
          test -d "$SDK_INCLUDE"
          "$RUNNER_TEMP/pawn" build scripting/plugin.sma "-i$SDK_INCLUDE" "-o$RUNNER_TEMP/plugin.amxx"
          test -s "$RUNNER_TEMP/plugin.amxx"
      - name: Lint and save SARIF
        shell: bash
        run: |
          report=$(mktemp "$RUNNER_TEMP/pawnlint.XXXXXX")
          status=0
          "$RUNNER_TEMP/pawn" lint --format sarif --fail-on warning scripting/ > "$report" || status=$?
          case "$status" in
            0|1) mv "$report" "$RUNNER_TEMP/pawnlint.sarif" ;;
            *) rm -f "$report" ;;
          esac
          exit "$status"
      - name: Attach the lint report
        if: ${{ always() }}
        uses: actions/upload-artifact@bbbca2ddaa5d8feaa63e36b76fdaad77386f024f # v7.0.0
        with:
          name: pawnlint
          path: ${{ runner.temp }}/pawnlint.sarif
          if-no-files-found: ignore
```

The sample uploads a downloadable artifact, not code-scanning alerts. Exit
status 1 from lint means a finding met the threshold; the report is still
uploaded. Status 2 means the check itself failed, and the step does not
publish an incomplete report as if it were valid. For a first, advisory run,
use `--fail-on off`: findings remain in the report but no longer fail the step.

To apply your own rule settings, add `--config pawnlint.json` before the file
or directory. For supported SDK-specific rules, also add
`--stock-amxx-include "$SDK_INCLUDE"` and enable the desired rule in the config.
That native-only option requires the exact supported stock AMXX 1.10.0.5490
headers and cannot infer special include paths or custom defines from an
earlier build step. An empty report is not proof that every SDK check ran.
See [Pawn lint CLI](pawnlint.md) for rule and SARIF details.

## Replace the compiler only after comparing builds

1. **Keep the old job during the trial.** Run each compiler on the same
   source, entry point, headers and flags. Compare the diagnostics and
   whether each build actually produced a fresh `.amxx`. Do not reuse the
   same output path for both jobs.
2. **Compare like with like.** For a reproducible fixture, try byte-for-byte
   comparison with identical flags, inputs and paths. Debug information,
   compiler differences, build paths and date/time macros can affect that
   comparison. A byte difference is a reason to investigate, not proof the
   gameplay changed. Test representative plugins on a spare server before
   replacing the production build.
3. **Keep policy and source changes separate.** A linter finding is not an
   original compiler warning. Start with `pawn lint`, then enable a
   formatting check such as `pawn fmt --check scripting/plugin.sma` after
   choosing a style and reviewing the baseline. Neither command in this
   workflow rewrites source.

Use the [unified CLI guide](pawn-cli.md) for `pawn build`, `pawn lint`,
`pawn fmt`, and `pawn check`. The latter runs formatting and lint on
explicit files but does not replace a compile test.
