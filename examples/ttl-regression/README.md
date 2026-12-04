# Turning a Quint counterexample into a Go regression test

A cache entry is readable **before** its expiry, not **at** its expiry. The old implementation checked whether the clock was strictly after the deadline, so a read at the deadline still hit.

[`ttl.qnt`](ttl.qnt) preserves the failing sequence in `ttlBeforeFix`. `noExpiredHit` rejects a hit at time `2`, when the entry expires. [`TestDoesNotServeAtExpiry`](cache_test.go) translates the same boundary to the sample cache's production TTL of 30 minutes:

| Operation | Quint counterexample | Go regression test |
| --- | --- | --- |
| Store an entry | `storeEntry` at tick `0` | `put` at the fake clock's starting time |
| Reach the deadline | `advanceToExpiry` sets the clock to tick `2` | Move the fake clock to exactly 30 minutes after insertion |
| Read | `readAtExpiry` returns `Hit`, violating `noExpiredHit` | `get` must report a miss |

The test preserves `now == expiresAt`, not the number `2`. It also checks that the entry is readable just before expiry, so a cache that always misses cannot pass.

## Run the example

From the repository root, with Quint 0.34.0, Go, and `patch` on `PATH`:

```sh
sh examples/ttl-regression/check.sh
```

The script reports the expected invariant violation in `ttlBeforeFix` and reaches an expiry miss without a violation in `ttlAfterFix`. It runs the same Go test against both the fixed cache and a temporary copy with the [old comparison restored](testdata/before-fix.patch). The old copy must fail on the unexpected hit; an unrelated tool or build error is not a successful reproduction.

To run just the permanent regression, without Quint or `patch`:

```sh
go test -count=1 -run '^TestDoesNotServeAtExpiry$' \
  examples/ttl-regression/cache.go examples/ttl-regression/cache_test.go
```

This is a single-entry, single-sequence example. The Go test is a manual translation of a counterexample, not a generated-trace replay or a proof of general cache behavior. See the [counter example](../counter/) for generated-trace replay.
