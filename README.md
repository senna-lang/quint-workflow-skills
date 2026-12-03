# Quint Workflow Skills

Unofficial agent skills for taking [Quint](https://quint.sh/) verification from a human-reviewed executable specification to tests against the real implementation. They use official Quint tools; they do not replace the Quint LLM Kit or the CLI.

## Install

Inside the project where you want to use the skills:

```sh
npx skills add senna-lang/quint-workflow-skills --skill '*'
```

Select your agent when prompted. For manual installation, clone this repository and copy or symlink each directory under `skills/` into your agent's configured skill directory. Keep the five directories together so relative links and the MBT planning reference resolve. Use [`quint-toolchain`](skills/quint-toolchain/SKILL.md) to resolve the official skills, CLI and checker your task needs. The full Kit is optional.

## Choose a workflow

| Task | Skill |
| --- | --- |
| Add verification for a new behavior | [`quint-add-verification`](skills/quint-add-verification/SKILL.md) |
| Decide what is worth checking and how | [`quint-preflight`](skills/quint-preflight/SKILL.md) |
| Resolve tool and upstream skill dependencies | [`quint-toolchain`](skills/quint-toolchain/SKILL.md) |
| Reconcile the spec and replay with changed code | [`quint-maintain`](skills/quint-maintain/SKILL.md) |
| Run agreed checks in CI | [`quint-ci`](skills/quint-ci/SKILL.md) |

To start, ask your agent to use `quint-add-verification` for a named behavior. Review the actual `.qnt` in your project's formal spec directory (`quint-specs/` if it does not have one). Model checking tests the specification; **model-based testing (MBT) checks the implementation against model-generated traces**. An end-to-end check requires both, regardless of implementation language. For routine reruns, use the project's local command rather than an agent.

## Try a small example

With Quint 0.34.0, a compatible Java runtime (JDK 21+), `curl`, and Go on `PATH`, run:

```sh
sh examples/counter/check.sh
```

The script checks a pinned upstream [counter specification](https://github.com/quint-co/quint/blob/521099a171a920afa0e6632c5b634afef186944c/quint/testFixture/apalache/tlcCounter.qnt) with TLC and replays its generated traces against the local Go implementation. It needs neither the full Kit nor a Rust toolchain. Go is used for the example, not required by the workflow. The sample only covers the finite counter instance and the executed traces.

[MIT license](LICENSE) for the contents of this repository. Upstream tools and the upstream example retain their own licenses.
