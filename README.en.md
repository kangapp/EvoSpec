<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/handoff-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/handoff.svg">
  <img src="docs/assets/handoff.svg" alt="EvoSpec · Two birds carrying one thread">
</picture>

**Agree once, continue next time.** EvoSpec is an open-source specification-driven development (SDD) toolkit for human-AI collaboration: clarify goals together, verify against real outcomes, and keep confirmed rules in your repository across sessions and contributors.

[中文](README.md) · English ｜ [Website & Handbook (Chinese)](https://kangapp.github.io/EvoSpec/)

## Language & Platform Scope

- **Language:** The CLI output and the 6 core skill instructions are currently written in Chinese. Your host AI still communicates and maintains `evospec/` in your project's own language.
- **Release & Signing:** [EvoSpec 0.5.4](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4) binaries have **no official publisher signature**. Verify `SHA256SUMS` to check file integrity only, and stop if your OS blocks execution.
- **macOS (Apple Silicon):** Verified CLI lifecycle and real host integration with **Codex CLI**, **Claude Code CLI**, and **Cursor Agent** (the Intel macOS build was tested under translation only; official signing and notarization are not yet in place).
- **Linux (x86_64 & ARM64):** Verified CLI installation, upgrade, and uninstall in container environments and GitHub Actions `ubuntu-latest`; native desktop/CLI host loading on real Linux environments is not yet verified.
- **Windows (x86_64):** Verified full Go & Python test suites, `install.ps1` syntax, and offline CLI lifecycle on GitHub Actions `windows-latest`; personal desktop download trust and native host loading remain unverified. See the full verification matrix in [docs/management.md](docs/management.md#获取和核对) (Chinese).

## Three Principles

Most AI collaborations drift not because code is hard to write, but because requirements stay ambiguous or boundaries disappear in the next session. EvoSpec keeps three rules simple:

- **Give AI room to explore.** No rigid questionnaires; the AI inspects the codebase, looks for counterexamples, and designs, implements, and self-tests within your authorization.
- **Keep key trade-offs human.** You decide direction, major trade-offs, and final delivery. Small fixes finish and log briefly; formal changes confirm before crossing phases or follow an explicit upfront boundary.
- **Let consensus evolve with the repo.** Acceptance runs against real user paths, only confirmed rules graduate into project specs, and the next iteration starts from what changed.

| AI does | You decide | Kept in repo |
| --- | --- | --- |
| Research, design, build, and verify within authorization | Direction, major trade-offs, and whether to accept delivery | Confirmed specs, decision rationales, and acceptance criteria |

## Quick Start

Open **Codex (desktop or CLI)**, **Claude Code CLI**, or **Cursor Agent** in your target repository and send this prompt:

```text
Please install EvoSpec following the official guide and verify the source and SHA-256 first:
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
Ask me whether to install at user scope or project scope, and whether to enable it in this repo.
Show a dry-run preview and wait for my confirmation before writing anything.
Afterwards run a read-only check and explain how to verify auto-loading in a fresh session.
```

- **User scope vs. project scope:** User scope installs into your home directory for reuse across repos; project scope bundles skills into the repo for sharing without altering personal configs.
- **Explicit adoption:** Installing skills never auto-adopts a repository. Enabling appends a lightweight pointer to `AGENTS.md` and writes full guidance to `evospec/guidance.md` for that project only.
- **Verify in a fresh session:** Start a new session at the project root to verify both deployed files and actual auto-loading evidence before starting real work.

<details>
<summary>Manual binary download, install script, or building from source</summary>

Download the platform binary and `SHA256SUMS` from the [v0.5.4 Release](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4) (or run [scripts/install.sh](scripts/install.sh) / [scripts/install.ps1](scripts/install.ps1) with `--version v0.5.4`), verify the checksum, and preview with:

```sh
evospec enable --host codex --scope project --dry-run
```

Offline direct upgrades are supported in one step from any verified `0.1.2`–`0.5.3` release (plus read-only `evospec check knowledge`, `evospec check changes`, `evospec hook reminder`, and non-blocking notices when an upgrade introduces new optional tools). Building from source requires Git and Go 1.26+. Full commands, offline upgrades, disabling, and uninstalling are documented in [INSTALL.md](INSTALL.md) (Chinese) and [docs/management.md](docs/management.md) (Chinese).

</details>

### Managing an Existing Setup

- **Read-only check:** Ask your host AI to inspect both user-level and project-level CLI, guidance, and skill versions without modifying files, and confirm auto-loading in a fresh session.
- **Offline updates only:** The CLI never self-updates online; verify the release checksum and run the new binary with `--dry-run` before updating.
- **Safe exit:** Disabling removes managed guidance for the current project while keeping skills and `evospec/` intact. Uninstalling removes managed resources only and never deletes your project knowledge.

## What Lives in `evospec/`

Project knowledge stays in plain Markdown under `evospec/` and is preserved when you disable or uninstall EvoSpec:

- `evospec/guidance.md` — Project collaboration guidance and adopted version.
- `evospec/changes/` — In-progress and paused changes, active goals, authorization, and draft criteria.
- [`evospec/specs/`](evospec/specs/product.md) — Delivered product rules and acceptance criteria only.
- [`evospec/architecture/`](evospec/architecture/overview.md) — Current system structure and deployment differences.
- [`evospec/decision.md`](evospec/decision.md) — Major trade-offs and rationales to judge whether past choices still hold.
- [`evospec/archive/`](evospec/archive/) · [`evospec/devlog.md`](evospec/devlog.md) · `evospec/backlog.md` — Completed or stopped history, lightweight change timeline, and opted-in follow-ups.

## 6 Core Skills & 5 Optional Tools

After enabling EvoSpec, describe your goal naturally; the AI combines the 6 default core skills on demand:

| Core Skill | When it helps |
| --- | --- |
| [`evospec-explore`](resources/skills/evospec-explore/SKILL.md) | Clarify fuzzy problems, test risky assumptions, and compare costly directions |
| [`evospec-evolve`](resources/skills/evospec-evolve/SKILL.md) | Draft, revise, backfill, or merge verifiable specs and acceptance criteria |
| [`evospec-change`](resources/skills/evospec-change/SKILL.md) | Coordinate formal changes, authorization, cross-session handoff, and archiving |
| [`evospec-design`](resources/skills/evospec-design/SKILL.md) | Product experience, UX interaction selection, anti-AI-slop guardrails, and visual refinement |
| [`evospec-acceptance`](resources/skills/evospec-acceptance/SKILL.md) | End-to-end verification, user walkthroughs, feedback loops, and delivery judgment |
| [`evospec-audit`](resources/skills/evospec-audit/SKILL.md) | Read-only consistency review across specs, architecture, tests, and real behavior |

Five strictly read-only optional tools ship with the CLI in [Tool Pack 1.3.0](resources/tools/README.md) (Chinese) and are **not installed by default**; even when installed, they run only when explicitly invoked by name:

- **`evospec-sharpen`** — Translate rough or incomplete ideas against the real repo into a concise intent brief for confirmation before work starts.
- **`evospec-impact`** — Analyze how a proposed change affects existing users and subsequent runs.
- **`evospec-challenge`** — Pressure-test a contested claim with counterexamples and primary evidence.
- **`evospec-design-check`** — Run zero-npm multi-viewport DOM/contrast/anti-AI-slop inspection via local Chrome/Chromium/Edge CDP (gracefully degrades to static review when unavailable).
- **`evospec-review`** — Perform a read-only red-team diff review and anti-fake-green test audit against project decisions and acceptance criteria.

## Documentation & License

- [README.md](README.md) (Chinese) — Full overview, prompt examples, read-only check, offline update, disable, and uninstall workflows.
- [INSTALL.md](INSTALL.md) (Chinese) — Official installation and checksum verification guide.
- [docs/management.md](docs/management.md) (Chinese) — Host entrypoints, manual CLI commands, upgrades, and recovery.
- [Philosophy (Chinese)](https://kangapp.github.io/EvoSpec/philosophy.html) · [Case Studies (Chinese)](https://kangapp.github.io/EvoSpec/cases.html) · [Issues](https://github.com/kangapp/EvoSpec/issues)

Licensed under [Apache License 2.0](LICENSE). Use of the EvoSpec name and logo is governed by [TRADEMARKS.md](TRADEMARKS.md) (Chinese).
