---
name: quint-ci
description: Add or update a project's CI checks for Quint models and model-based tests. Use when asked to put Quint verification in CI or keep checked-in MBT traces in sync with a model.
---

# Quint CI

Put an agreed verification plan into the project's existing CI. CI executes reproducible commands, not an agent workflow: use the Quint CLI, the selected checker, and the project's native replay driver. A request to integrate CI does not authorize publishing changes or changing branch protection.

## 1. Inventory what CI can verify

Read the CI configuration and required checks, local check targets, models and scenario suites, verification plan, replay drivers and fixtures, and dependency pins. Record the **spec and instance, properties, checker and scope, replay command and coverage, and fixture generator**. Identify historical counterexamples separately from models that should satisfy the invariants.

- If the model or conformance plan is missing, use [quint-add-verification](../quint-add-verification/SKILL.md) to establish it. For a change in the verification claim, load the official `quint-verification` skill to agree on the method and scope; do not silently substitute simulation for model checking or a proof.
- Use [quint-toolchain](../quint-toolchain/SKILL.md) to resolve the Quint version and required runtimes. Install quint-mbt-kit only if the project's replay command uses it. No Quint LLM Kit, agent runtime, or LLM API key is required by this workflow.
- Consult the official [Examples Dashboard workflow](https://github.com/quint-co/quint/blob/main/.github/workflows/examples-dashboard.yml) and [example runner](https://github.com/quint-co/quint/blob/main/examples/.scripts/run-example.sh) for CLI usage in GitHub Actions. The dashboard records outcomes; a project gate must propagate the exit status of each required check.

**Exit:** exact commands and expected results for each check, or an explicit missing prerequisite. For a planning-only request, report these and stop without editing CI.

## 2. Wire the checks into existing CI

Reuse the project's runner, install mechanism, and local entry point; add a shared runnable target only if needed to avoid duplicating commands. Pin the Quint release and any dependencies the project manages directly; select the backend explicitly and log the tool versions. Run noninteractively with an explicit time budget.

| Check | Integration |
| --- | --- |
| Model scenarios | Typecheck the target modules and run the named scenario suites. A historical broken model belongs in a test that asserts the expected violation, not in the passing invariant list. An install error or timeout is not the expected violation. |
| Properties | Run the agreed properties on the named instance with the agreed backend and bound or other scope. Put checks that fit the normal CI budget on PRs; put heavier exploration on scheduled or manual runs. Report those results separately; scheduled exploration does not count as a PR check. |
| Implementation conformance | Run model-generated traces against real code in the project's own test runner. Reuse the existing test job if it already executes that replay. Use [MBT planning](../quint-preflight/references/mbt.md) for oracle, adapter, coverage, and red-check requirements. No driver means conformance is unverified, not an optional pass. |

For checked-in traces, run a reproducible regeneration-and-compare check against the current model whenever any input to generation changes, or generate fresh traces and replay them in the same job. Pin the generator, seed where applicable, backend, and case selection. Compare the **exact replay inputs and model-derived expectations** after normalizing only unstable metadata; fail on stale fixtures, empty output, or missing required scenarios. A model test and an independent replay of an old fixture do not establish current conformance.

If the project uses [quint-mbt-kit](../quint-preflight/references/mbt.md#choose-a-replay-runner), run the same pinned corpus and native test command locally and in CI. Use a fixed seed plus committed regressions on PRs; put optional new-seed exploration in a scheduled or manual job. Include the corpus config, runner pin and saved regressions in input selection, and upload the failing batch and any saved regression on failure when available. Check that required traces are present and were validated against the current model; a runner warning that a trace was not rechecked does not pass that gate. Generated-pool observations do not replace coverage of the replayed cases.

If a job is required, keep its reported check present on every relevant PR, including merge-queue runs when configuration requires them. Apply path selection inside an always-triggered workflow when necessary; include imports, models, generator, fixtures, driver, and affected implementation code in the trigger analysis. See [upstream's required-check note](https://github.com/quint-co/quint/blob/main/.github/workflows/README.md). Use least privilege and keep untrusted PR checks free of secrets. Retain actionable checker logs and available counterexamples or failing replay traces on failure. Treat timeouts and infrastructure errors as failures to verify, not successes or counterexamples.

**Exit:** the jobs have separate, observable outcomes for model checks, replay, and fixture freshness (if applicable), without duplicating coverage already provided by existing jobs.

## 3. Verify the integration

Run the project's workflow/config validator if available, then execute the exact new check entry points once in a clean CI-like environment with the pinned tools. Confirm that a selective job triggers for changes to its actual inputs and still reports its required status when there is nothing to run. Use existing negative evidence or an isolated bad fixture/model/implementation to confirm that a relevant failure reaches CI as nonzero; do not weaken checks to make them green.

Report the CI files and local commands, PR and scheduled scopes, separate model and MBT results, and gaps. Distinguish local smoke results from an observed hosted CI run. Leave commit, push, and branch protection unchanged unless requested.
