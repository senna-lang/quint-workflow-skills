---
name: quint-add-verification
description: >-
  Add Quint verification for a new target: select a property, model and check it, and test the real implementation against model-generated traces (MBT). Use for the project's first verification or for adding a new property or behavior to its coverage.
---

# Add Quint verification

This workflow connects model checking with implementation conformance. Record the **promise and authority, scope and assumptions, model and implementation revisions, and results and gaps**. On resume, reuse evidence only if it still covers the relevant revision and scope.

## 1. Set the verification scope

- **End-to-end verification:** check the model and use MBT to check conformance against the real implementation, regardless of language. Plan the replay before shaping a new model. Change production code only if implementation work is requested.
- **Explicitly narrower request:** deliver the requested design, model, or model-checking result. If asked only for advice, give the plan without running it.

Start with [quint-preflight](../quint-preflight/SKILL.md) for scope, method, and a toolchain handoff. On resume, reuse settled decisions and consult [quint-toolchain](../quint-toolchain/SKILL.md) for capabilities or dependencies not yet checked. For conformance work, read [MBT planning](../quint-preflight/references/mbt.md) even when starting from an existing model. **Exit:** one authoritative promise, a named observable failure, scoped assumptions, and (for conformance) how a real entry point and observable effects can be checked. Use the preflight's simpler route if it fully answers a request that does not require Quint-to-implementation conformance.

## 2. Review and check the executable specification

Put the `.qnt` specification and its Quint scenarios in the repository's established directory for formal specifications. If none exists, use `quint-specs/` at the repository root; an existing directory for prose specifications is not a reason to use it for Quint. Link the specification from the project's spec index or another maintainer-facing entry point. Skills and CI reference this location; keep the canonical specification out of agent skill directories.

Within the agreed scope, the reviewed `.qnt` is the source of truth for modeled behavior: states, transitions, properties, and required scenarios. Use a short human-facing note for rationale, assumptions, exclusions, and how to run the checks. Keep it an entry point to the executable spec, not a second description of the same rules. See [Quint's executable-specification rationale](https://quint.sh/posts/cognitive_debt#our-bet-executable-specifications).

Choose the entry point per stage from the callable capabilities reported by `quint-toolchain`, not the agent's name. Prefer a callable official Quint LLM Kit command for a stage it covers when it can respect that stage's agreed scope, approvals, and evidence. Otherwise use the official skill and Quint CLI route.

| Stage | Route |
| --- | --- |
| Create or revise the model | Use Kit `/spec:start` for a new model or the needed `/refactor:*` step for an existing model when available. Load the official `quint-modeling` skill for intake and type-sketch approval and to perform the model work when there is no suitable Kit command. |
| Investigate reachability or a counterexample | Use Kit `/verify:generate-witness`, `/verify:debug-witness`, or `/verify:explain-trace` as applicable. Otherwise use the official `quint-lang` skill and the Quint CLI. Execute witnesses before treating them as reachability evidence. |
| Verify properties | Use the official `quint-verification` skill to agree on the method and run the selected checker. Kit witnesses and trace explanations do not discharge this gate. |

- **Reproducing a suspected bug:** use the current-behavior model or existing counterexample. Map the trace to real operations and replay the relevant failure on the existing implementation. If the trace cannot happen there, resolve whether the model, its assumptions, or the reproduction is wrong. If not yet verified, report it only as a model counterexample.
- **Building or changing behavior:** use the intended model. When a finding requires a policy choice, present the observable tradeoff and get the decision before writing the new behavior. Keep the original counterexample as evidence; do not weaken the desired invariant to obtain a pass.

**Human review:** Put the actual `.qnt` diff and relevant scenarios in front of the maintainer. Ask whether the model encodes the intended behavior: what must never happen, what must be reachable, and which assumptions or exclusions change that answer. Record their decision against the reviewed revision. If a later edit changes that behavior or scope, return the affected diff for review. Model-checking results can inform the review but cannot stand in for it.

**Exit:** the specification is discoverable, human review status is recorded, and the model-check evidence names the method, bound or scope, result, and reachability witnesses. Report accepted failure paths separately from safety violations. Before changing production code, obtain explicit approval of the intended `.qnt` and complete its agreed checks. If review is pending, report read-only verification on the unapproved specification as draft evidence.

## 3. Check implementation conformance

If changing the implementation, load the official `quint-execute-spec` skill for the implementation plan and change. Reuse existing artifacts where they cover the agreed scope.

Map the in-scope actions, state, and effects to real entry points. For a requested implementation change, present the plan, obtain applicable approval, then implement and run focused real-code checks before the conformance replay. To verify existing behavior, replay against the existing implementation and report discrepancies.

**MBT is required for end-to-end verification.** Choose the native driver by language: reuse a compatible project driver, use [Quint Connect](https://github.com/quint-co/quint-connect) for Rust when it fits, or write a driver in the project's test stack. Use [MBT planning](../quint-preflight/references/mbt.md) for the oracle, coverage, artifacts, and red check, and [choose a replay runner](../quint-preflight/references/mbt.md#choose-a-replay-runner): direct Quint by default, or quint-mbt-kit for seed exploration, coverage selection, or failure shrinking. A missing language integration is a driver task, not a waiver. Model checking, hand-written tests, and trace validation do not replace replay of model-generated traces.

**Exit:** replay model-generated traces against real code and compare model-derived state and effects at the agreed observable boundaries. Exercise normal, failure, and recovery paths relevant to the promise. For a fix, show the same replay failing on the old implementation for the intended discrepancy and passing on the fix; if no old faulty version exists, use an isolated plausible break. Retain reproducible inputs, generator settings, and exact results. If a required path cannot be replayed, finish the other checks, label that path **model only**, and report the MBT gate as blocked rather than complete.

## 4. Leave a rerunnable check and report evidence

Record the specification path, covered code, assumptions, and exact rerun commands in the existing verification record or, for a first check, in the human-facing note. Leave a project-local check entry point that both maintainers and CI can run. If the project uses a per-target verify skill, keep it a thin pointer to the specification and that command. Use [quint-ci](../quint-ci/SKILL.md) if CI integration is requested.

Report **contract/model alignment**, **model checking** (properties and scope), and **implementation conformance** (traces, observed effects, red/green where applicable, gaps) separately. On a revision change, rerun the checks affected by changed model, implementation, or replay artifacts before claiming they still pass.
