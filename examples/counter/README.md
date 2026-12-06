# Counter smoke check

From the repository root, run `sh examples/counter/check.sh` with `curl`, `tar`, Quint 0.34.0, Java 21+, and Go on `PATH`. Both routes use Quint's Rust simulator on x64 or arm64 macOS or Linux; the first run can use `tar` to unpack it. The script downloads the pinned upstream model and runs in a temporary directory.

TLC checks `inv` (`counter >= 0`) in the model. The Go test uses the generated ITF states as its oracle: it compares the separate Go counter after `init` and each `step`, and requires a trace that reaches 3. The samples follow the same deterministic path. They reach the cap but do not replay an attempted step at the cap; this is a smoke check, not a proof about the Go code.

## Replay through quint-mbt-kit

```sh
sh examples/counter/check.sh --mbt-kit
```

This route uses Node.js 22+, npm, `curl`, `tar`, and Go. It uses the published `quint-mbt-kit@0.1.0` and the [pinned corpus](quint-mbt-kit.json) to generate two traces, report their coverage, and run the same Go assertions. This command does not run TLC and does not require Java or a global Quint install.

The Go driver reads `QUINT_MBT_KIT_TRACES`. It accepts single traces and prefixes for failure isolation and reports implementation mismatches through `QUINT_MBT_KIT_FAILED`. The direct run requires the batch to reach 3; the Kit driver checks each supplied step without making that batch-wide assertion on a shortened trace.

A failed Kit run prints the preserved workspace path. To keep a reported regression, inspect its `regressions/*.itf.json`, copy the reviewed trace to `examples/counter/regressions/`, and rerun after fixing the counter. The command copies those saved regressions into the new workspace and replays them alongside the fresh traces. The deterministic model is a wiring example; different seeds do not add new behaviors here.
