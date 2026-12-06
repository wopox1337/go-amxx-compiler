# Virtual build dependencies and cache

`internal/buildcache` wraps the Go compiler API for deterministic virtual
workspace builds. A build returns the usual compiler result, its observed
transitive dependency graph, a content ID when validated, and whether a
prior result was reused:

```go
cache := buildcache.New(buildcache.Limits{Entries: 32, Bytes: 16 << 20})
build, err := cache.Compile(ctx, workspaceIdentity, request)
```

The cache does not scan or guess `#include` directives. It observes the
actual compiler's workspace/SDK lookups. Each virtual translation unit is
the root of a flat graph of reads, including transitive includes, and
absences. This means that editing an unrelated file does not prevent reuse.
A new include in an earlier search directory does prevent reuse, even if
the previous fallback file is unchanged. The graph does not yet include
source spans or include-parent edges.

Before returning a hit, the cache reopens the observed paths: successful
reads must match content digests and sizes; known missing candidates must
still be missing. Cache identity also covers the enclosing workspace scope,
the source path, include order, SDK presence, defines, output kind, debug
mode, compact mode, warnings-as-errors and the explicit UTC timestamp.
Platform and available compiler version/build information are included;
the reported content ID also includes the output bytes' digest.

- Set `Request.Timestamp` to enable reproducible `__DATE__` and `__TIME__`.
  Virtual builds with a nil timestamp and host builds never reuse entries.
- Use a separate stable scope identity for each workspace or authorization
  context. An empty scope disables reuse. Filesystems and request data must
  remain stable during a call. Supply filesystem views that enforce the
  desired workspace boundary; a namespace key is not a security sandbox.
- Failed, canceled, ambiguous, or observably changing builds are not
  cached. Revalidation can read and hash source dependencies again, but
  it does not rerun Pawn compilation. Cancellation is cooperative and
  cannot interrupt a blocking filesystem method.
- Retention is an in-memory LRU capped by entry count and estimated bytes.
  Artifacts and diagnostics returned to callers do not mutate saved entries.
  No cache data is written to the workspace or persisted across processes.

Batch CLI wiring, a persistent on-disk cache, fan-out queries across cached
translation units, and watch-mode rebuilds are separate integration work.
