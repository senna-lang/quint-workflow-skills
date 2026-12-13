# Counter smoke check

Use the [quint-mbt-kit command below](#replay-through-quint-mbt-kit) for MBT. The model-only TLC command is `sh examples/counter/check.sh` from the repository root with `curl`, Quint 0.34.0, and Java 21+ on `PATH`. The script downloads the pinned upstream model and runs in a temporary directory.

TLC checks `inv` (`counter >= 0`) in the model. It does not run the Go implementation.

## Replay through quint-mbt-kit

```sh
sh examples/counter/check.sh --mbt-kit
```

This route uses Node.js 22+, npm, `curl`, `tar`, and Go on x64 or arm64 macOS or Linux. It uses `quint-mbt-kit@0.2.0` and the [pinned corpus](quint-mbt-kit.json) to generate two traces, report their coverage, and compare the Go counter to the model after `init` and each `step`. This command does not run TLC and does not require Java or a global Quint install.

The Go driver reads `QUINT_MBT_KIT_TRACES`, accepts single traces and prefixes for failure isolation, and reports implementation mismatches through `QUINT_MBT_KIT_FAILED`. With `--require-completion`, the runner checks the driver's `QUINT_MBT_KIT_COMPLETED` receipt for every supplied trace, including saved regressions. The fresh traces reach the cap but do not replay an attempted step at the cap.

A failed Kit run prints the preserved workspace path. To keep a reported regression, inspect its `regressions/*.itf.json`, copy the reviewed trace to `examples/counter/regressions/`, and rerun after fixing the counter. The command copies those saved regressions into the new workspace and replays them alongside the fresh traces. The deterministic model is a wiring example; different seeds do not add new behaviors here.
