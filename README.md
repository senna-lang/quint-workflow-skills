# Quint Workflow Skills

Unofficial agent skills for taking [Quint](https://quint.sh/) verification from a human-reviewed executable specification to tests against the real implementation. Use the official Quint tools for model checks and [quint-mbt-kit](https://github.com/senna-lang/quint-mbt-kit) for model-based tests (MBT) against real code. The MBT runner is separate from the official Quint LLM Kit.

## Install

Inside the project where you want to use the skills:

```sh
npx skills add senna-lang/quint-workflow-skills --skill '*'
```

Select your agent when prompted. For manual installation, clone this repository and copy or symlink each directory under `skills/` into your agent's configured skill directory. Keep the five directories together so relative links and the MBT planning reference resolve. Use [`quint-toolchain`](skills/quint-toolchain/SKILL.md) to resolve the dependencies for your task. Install the MBT runner only when running MBT; the official Quint LLM Kit is optional.

## Skill workflow

Start with `quint-add-verification` for new verification work. If several behaviors are worth checking, preflight compares them and recommends which to check first. The solid arrows show the end-to-end path; the dashed arrows show supporting or follow-on tasks.

```mermaid
flowchart TD
    Add["quint-add-verification<br/>Start verification"] --> Plan["quint-preflight<br/>Compare targets and plan the replay"]
    Plan -. "Resolve dependencies" .-> Tools["quint-toolchain<br/>Find the CLI, checker, and upstream skills"]
    Plan --> Spec["Write or update the .qnt spec<br/>Review it with a maintainer"]
    Spec --> Verify["Model checking<br/>Check agreed properties of the spec"]
    Verify --> Replay["Model-based testing (MBT)<br/>Replay model-generated traces against real code"]
    Replay --> Check["Project-local command<br/>Rerun the agreed checks without an agent"]
    Check -. "When covered code changes" .-> Maintain["quint-maintain<br/>Restore alignment and rerun affected checks"]
    Check -. "When wiring checks into CI" .-> CI["quint-ci<br/>Run the local checks in CI"]
```

Skill instructions: [`quint-add-verification`](skills/quint-add-verification/SKILL.md) · [`quint-preflight`](skills/quint-preflight/SKILL.md) · [`quint-toolchain`](skills/quint-toolchain/SKILL.md) · [`quint-maintain`](skills/quint-maintain/SKILL.md) · [`quint-ci`](skills/quint-ci/SKILL.md).

Keep the reviewed `.qnt` in your project's formal spec directory (`quint-specs/` if it does not have one). A passing model check does not establish that the implementation conforms; report the model check and the real-code replay separately.

Run [MBT through quint-mbt-kit 0.2.0](skills/quint-preflight/references/mbt.md#run-mbt-through-quint-mbt-kit), including fixed-seed and saved-regression runs. The project's language-specific driver still compares the real implementation with the model.

## Try the examples

### Replay a model-generated trace

On x64 or arm64 macOS or Linux, with Node.js 22+, npm, `curl`, `tar`, and Go on `PATH`, run:

```sh
sh examples/counter/check.sh --mbt-kit
```

This pins the npm runner and Quint, generates traces from the pinned counter model, and requires the Go driver to confirm it replayed every supplied trace. Go is used for the example, not required by the workflow. The [counter example](examples/counter/) also documents a standalone TLC smoke check for comparison.

### Turn a counterexample into a regression test

The [TTL example](examples/ttl-regression/) finds a hit at the exact expiry tick in Quint, then translates the boundary to the Go cache's 30-minute TTL. The same regression test fails against the old implementation and passes against the fix.

With Quint 0.34.0, Go, and `patch` on `PATH`, run:

```sh
sh examples/ttl-regression/check.sh
```

[MIT license](LICENSE) for the contents of this repository. Upstream tools and the upstream example retain their own licenses.
