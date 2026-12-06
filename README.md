# Quint Workflow Skills

Unofficial agent skills for taking [Quint](https://quint.sh/) verification from a human-reviewed executable specification to tests against the real implementation. They use the official Quint CLI and can optionally run the replay through [quint-mbt-kit](https://github.com/senna-lang/quint-mbt-kit). The MBT runner and the official Quint LLM Kit are separate tools.

## Install

Inside the project where you want to use the skills:

```sh
npx skills add senna-lang/quint-workflow-skills --skill '*'
```

Select your agent when prompted. For manual installation, clone this repository and copy or symlink each directory under `skills/` into your agent's configured skill directory. Keep the five directories together so relative links and the MBT planning reference resolve. Use [`quint-toolchain`](skills/quint-toolchain/SKILL.md) to resolve the official skills, CLI and checker your task needs. Neither kit is required to install or use the skills.

## Skill workflow

Start with `quint-add-verification` for a new behavior. The solid arrows show the end-to-end path; the dashed arrows show supporting or follow-on tasks.

```mermaid
flowchart TD
    Add["quint-add-verification<br/>Start with one behavior"] --> Plan["quint-preflight<br/>Choose what to check and plan the replay"]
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

For a few fixed regression traces, use Quint and the project's test runner directly. When varied operation sequences, coverage-guided trace selection, or shrinking would help, use [the optional MBT runner](skills/quint-preflight/references/mbt.md#choose-a-replay-runner). The same language-specific test driver still supplies the conformance evidence.

## Try the examples

### Replay a model-generated trace

On x64 or arm64 macOS or Linux, with Quint 0.34.0, a compatible Java runtime (JDK 21+), `curl`, `tar`, and Go on `PATH`, run:

```sh
sh examples/counter/check.sh
```

The script checks a pinned upstream [counter specification](https://github.com/quint-co/quint/blob/521099a171a920afa0e6632c5b634afef186944c/quint/testFixture/apalache/tlcCounter.qnt) with TLC and replays its generated traces against the local Go implementation. It needs neither kit nor a Rust toolchain. Go is used for the example, not required by the workflow. The sample only covers the finite counter instance and the executed traces.

On the same platforms, run only the replay through `quint-mbt-kit` with Node.js 22+, npm, `curl`, `tar`, and Go:

```sh
sh examples/counter/check.sh --mbt-kit
```

This uses the same model and Go driver, pins the npm package and Quint, and skips TLC. See the [counter example](examples/counter/) for what each command covers.

### Turn a counterexample into a regression test

The [TTL example](examples/ttl-regression/) finds a hit at the exact expiry tick in Quint, then translates the boundary to the Go cache's 30-minute TTL. The same regression test fails against the old implementation and passes against the fix.

With Quint 0.34.0, Go, and `patch` on `PATH`, run:

```sh
sh examples/ttl-regression/check.sh
```

[MIT license](LICENSE) for the contents of this repository. Upstream tools and the upstream example retain their own licenses.
