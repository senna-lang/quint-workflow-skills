---
name: quint-preflight
description: >-
  Select a Quint verification target and method, or plan or run Quint model-based testing (MBT), including reruns. Use the official Quint skills directly for model-only syntax and check reruns.
---

# Quint preflight

Decide what is worth checking, what result would answer the question, and how to connect it to real code. Leave Quint syntax, model construction, and checker operation to the official skills.

For a routine MBT rerun with a recorded scope, load [the MBT runner procedure](references/mbt.md#run-mbt-through-quint-mbt-kit) and [quint-toolchain](../quint-toolchain/SKILL.md), then run the pinned corpus through quint-mbt-kit. Reuse the recorded oracle, adapter, and coverage goals instead of selecting a new target.

## 1. Compare candidate promises

If the user named a property, area, or bug, start there. Otherwise compare plausible candidates from the code and existing tests. For each candidate record **promise and its authority** (requirement, public contract, accepted behavior, or unresolved intent), **user harm if broken**, **concrete operation order/input/failure that might break it**, **entry point**, and **what the relevant tests do and do not exercise**. Cite the repo paths; label an inferred test gap as such. Existing code is evidence of behavior, not sole authority for what ought to happen.

Rank candidates by the consequences of failure and the gap in existing tests. Among comparably important gaps, prefer the smallest scope that preserves the failure and yields a rerunnable check.

**First proposal:** if several materially distinct candidates are viable, present them together before choosing a target. For each, show the observable failure or user harm, the current test gap, and the likely check with its main cost or limitation. Recommend one and say why, but leave the other viable options visible. Present a single candidate only if it is the only viable one or the user has already selected the target. If a named target is a poor fit, keep it in view alongside the viable alternatives rather than silently substituting one.

If the user asked only for target options, stop at the proposal. Otherwise, ask the maintainer to choose when the alternatives change which promise will be checked and they have not already decided. If conflicting or missing intent would change the verdict, ask one targeted question. Once the target is settled, continue to steps 2 and 3 even for a planning request; keep planning read-only.

**Exit:** one agreed plain-language promise with its user impact and evidence. Keep the remaining candidates outside the chosen scope unless the user asks to cover them.

## 2. Choose the claim

| Question | Method and claim |
| --- | --- |
| Can a forbidden state arise under an ordering of operations or failures? | Quint model checking for the stated model, environment assumptions, and bounds. State which actions can interleave; preserve the boundary at which the failure could happen. |
| Does the implementation behave as specified along stateful input sequences? | MBT: generate sequences and expectations from the model, then exercise real code. Agreement is evidence only for the executed cases. Read [MBT planning](references/mbt.md) before writing the model. |
| Is the gap a concrete regression or independent input edge rather than a sequence? | Use a focused regression, table test, or fuzz/property test if it answers the question without a separate state model. |
| Is the claim universal over actual implementation inputs, including sizes beyond any bound? | Seek a code-level verifier or proof that matches the claim. A sampled run, finite model instance, or MBT replay cannot substitute for it. |

Choose both model checking and MBT only if both claims matter; report their results separately. Record the actors and effects in scope, environment/failure assumptions, and one explicit exclusion that limits the claim.

**Exit:** one scoped claim per method, with a named observable failure and a reason for the chosen method. If Quint adds no value, hand off to the simpler check and stop this preflight.

## 3. Prepare the toolchain and hand off

If the chosen route uses Quint, load [quint-toolchain](../quint-toolchain/SKILL.md) for callable capabilities and dependency setup. For planning-only work, report gaps without installing anything. Check dependencies for a checker or replay driver selected later before using it.

Carry forward the promise, authority, code/test citations, failure scenario, assumptions, open questions, and MBT replay plan where applicable. For planning only, name the relevant official skill and deliver the plan without writing a model.

When called from `quint-add-verification`, return the scope and toolchain findings to it for stage routing. When used standalone, route as follows:

- **New `.qnt` spec:** Open `quint-modeling` and read the intake guide for the authoritative input before writing the model:
  - **Written requirements or a functional/design spec** → `guidelines/from-requirements.md`. Pass the relevant sections and any unresolved gaps so the model can be traced back to the requirements.
  - **A human explanation or informal proposal, without a written spec** → `guidelines/from-nothing.md`. Pass the decisions already made and let the official interview elicit missing behavior. Do not re-ask settled questions or guess when two interpretations change the model.
  - **Source code is the starting point** → `guidelines/from-code.md`. Pass the relevant entry points and tests. For other inputs, use the official skill's “Pick the flow” table.
  - If requirements and code conflict and the intended behavior is unclear, confirm which source governs before modeling. Keep the official type-sketch approval before writing transition logic; consult `quint-lang` for syntax and CLI mechanics.
- Checking properties of a runnable spec: use `quint-verification` for the agreed property and method. A model counterexample is a candidate implementation bug until reproduced against real code.
- MBT: use [the MBT plan and quint-mbt-kit runner](references/mbt.md#run-mbt-through-quint-mbt-kit). Keep the project's native adapter and oracle. A passing model check is not a passing replay.
