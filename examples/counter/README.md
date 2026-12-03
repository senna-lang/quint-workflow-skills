# Counter smoke check

From the repository root, run `sh examples/counter/check.sh` with curl, Quint 0.34.0, Java 21+, and Go on `PATH`. The script downloads the pinned upstream model and runs in a temporary directory.

TLC checks `inv` (`counter >= 0`) in the model. The Go test uses the generated ITF states as its oracle: it compares the separate Go counter after `init` and each `step`, and requires a trace that reaches 3. The samples follow the same deterministic path. They reach the cap but do not replay an attempted step at the cap; this is a smoke check, not a proof about the Go code.
