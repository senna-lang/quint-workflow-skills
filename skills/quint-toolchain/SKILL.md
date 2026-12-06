---
name: quint-toolchain
description: Discover callable Quint capabilities and install missing CLI, skill, or backend dependencies for the current agent. Use from Quint preflight or for Quint, Quint LLM Kit, or quint-mbt-kit setup.
---

# Quint toolchain

Check the tools in the shell and agent that will use them. Setup supports the selected work; it does not choose the verification method or authorize running a property check.

## 1. Resolve what is needed

Read the project's Quint commands, lockfiles, toolchain pins, and CI setup. Use its launcher and version first. With no pin, reuse an installed release if it supports the required commands and flags; otherwise resolve a compatible published version and record the exact version. Check the exit status and version of the actual command, not just its presence on `PATH`. For agent skills, check whether the current agent can load `SKILL.md` and its linked references. A downloaded checkout alone is not a loaded skill.

For each requested stage, return the **operation, callable entry point, readiness, and any missing dependency**. Check optional [LLM Kit commands](https://github.com/quint-co/quint-llm-kit/blob/main/GET_STARTED.md#how-it-works) against the current agent's available commands or tools and their prerequisites. A command is callable only if this session can invoke it in the current workspace. An installed binary, source checkout, or plugin configured for a different session is not proof. If the current session cannot establish that the command is callable, report it as unavailable for routing. Capability discovery is read-only; do not run commands that change a model or implementation just to test availability.

| Selected work | Dependencies to check |
| --- | --- |
| Model, typecheck, simulate, or generate ITF traces | `quint` and its Node.js runtime; `quint-lang` and `quint-modeling` for the stages that use them. |
| Select or run a property check | `quint-verification` and the selected checker. For the JVM backends, check `java -version` and the requirement for the pinned Quint release ([current docs](https://quint.sh/docs/getting-started#verify-the-result): JDK 21+). For Veil, follow the selected release's first-run bootstrap. For direct Lean proofs, use the project's Lean toolchain and workspace. |
| Implement against a spec | `quint-execute-spec` from the Kit's standalone skills. |
| MBT replay | The project's test runner and driver; [Quint Connect](https://github.com/quint-co/quint-connect) only if selected for Rust. ITF replay in other languages uses the project's test stack, not Cargo. |
| Optional quint-mbt-kit replay runner | For the selected release, check the project-pinned CLI with `--help`, Node.js and npm (v0.1.0 needs Node.js 22+ on macOS or Linux), the corpus's Quint version, and the native driver. This CLI is separate from the Quint LLM Kit. |
| LLM Kit command or MCP | Reuse already callable capabilities. For a requested new installation, follow the [official Kit setup](https://github.com/quint-co/quint-llm-kit#setup) for the chosen distribution. Standalone skills do not expose Kit slash commands. |

Recheck method-specific dependencies when a later stage selects a backend or replay driver not yet known at preflight. Do not provision speculative backends.

## 2. Install missing dependencies

For execution, install only missing requirements of the selected route. Prefer the project's documented setup; otherwise use an isolated user-owned directory outside the checkout. If an optional Kit command is unavailable, report it and use the official skill and CLI route rather than provisioning a new agent or container. Install a full Kit distribution only on request. Get approval before replacing a shared installation or skill, modifying project manifests or CI, requiring administrator rights, or changing system or shell configuration. For planning-only requests, identify gaps without installing.

- **CLI:** Follow [official Quint installation](https://quint.sh/docs/getting-started#install-quint). Check the requested release's Node requirement in its `quint/package.json`; if needed, use the project's or user's Node version manager. Without a repository install command, use `npm install --prefix "$prefix" --no-save --no-package-lock "@informalsystems/quint@$version"` with an isolated user-cache prefix such as `${XDG_CACHE_HOME:-$HOME/.cache}/quint-toolchain/npm/$version`. Invoke `"$prefix/node_modules/.bin/quint"` directly; for tools that spawn `quint`, add that `node_modules/.bin` to their command environment. Keep the default global binary unchanged.
- **Agent skills:** Use the [Quint skill installation guide](https://github.com/quint-co/quint/tree/main/skills) for `quint-lang`, `quint-modeling`, and `quint-verification`; use the [Kit's lightweight distribution](https://github.com/quint-co/quint-llm-kit#agent-skills-no-docker-required) for `quint-execute-spec`. Install only the named skills. Choose a compatible upstream release or fixed commit and record it. Where the installer has no target for the current agent, fetch the official tree at that ref and place the complete missing skill directories, including referenced files, in that agent's configured skill root. If the current session cannot discover a newly installed skill yet, open its installed `SKILL.md` and referenced files directly.
- **Selected runtime or integration:** Follow the matching upstream or project instructions. For JVM backends, use a compatible JDK in the command environment and let Quint handle checker artifacts where the selected version supports it. For Veil, let Quint perform its documented bootstrap at first use. For MBT, use the repository's dependency and test tooling. Only set up Docker, Claude Code plugins, or MCP when the chosen Kit installation calls for them.
- **Optional MBT runner:** Follow the [quint-mbt-kit release instructions](https://github.com/senna-lang/quint-mbt-kit/releases) for the selected pin. Reuse a project-local dependency or a versioned `npx` invocation instead of installing it globally. Use the [replay runner checklist](../quint-preflight/references/mbt.md#choose-a-replay-runner) for the command and driver smoke test. If this runner is not selected or callable, direct Quint with the native driver remains available when its own prerequisites are met.

## 3. Verify readiness

From the same invocation environment, run `quint --version` (or the resolved launcher with `--version`), check required subcommands or backends, and confirm selected skills load with their references. When executing work, smoke-test the selected runtime on the smallest suitable example, not the project's full verification run. Confirm a lazy backend's startup at the selected checking stage rather than marking it ready from `--help`. Report the resolved command and version, available optional capabilities, installed items, and missing requirements that still block the selected route.
