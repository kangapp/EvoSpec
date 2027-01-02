<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/handoff-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/handoff.svg">
  <img src="docs/assets/handoff.svg" alt="EvoSpec · Two birds carrying one thread">
</picture>

**Agree once, continue next time.** EvoSpec (`v0.5.4`, Tool Pack `1.3.0`) is an open-source specification-driven development (SDD) toolkit for human-AI collaboration. Tasks route along the **shortest effective path** across clear permission boundaries—active skills advance work within authorization, optional tools inspect strictly read-only, and deterministic CLI checks guard repo health—keeping confirmed rules in `evospec/` across sessions and contributors.

[中文](README.md) · English ｜ [Website & Handbook (Chinese)](https://kangapp.github.io/EvoSpec/)

## Language & Platform Scope

- **Language:** The CLI output and the 6 core skill instructions are currently written in Chinese. Your host AI still communicates and maintains `evospec/` in your project's own language.
- **Release & Signing:** [EvoSpec 0.5.4](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4) binaries have **no official publisher signature**. Verify `SHA256SUMS` to check file integrity only, and stop if your OS blocks execution.
- **macOS (Apple Silicon):** Verified CLI lifecycle and real host integration with **Codex CLI**, **Claude Code CLI**, and **Cursor Agent** (plus the `--host agents` preset; the Intel macOS build was tested under translation only; official signing and notarization are not yet in place).
- **Linux (x86_64 & ARM64):** Verified CLI installation, upgrade, and uninstall in container environments and GitHub Actions `ubuntu-latest`; native desktop/CLI host loading on real Linux environments is not yet verified.
- **Windows (x86_64):** Verified full Go & Python test suites, `install.ps1` syntax, and offline CLI lifecycle on GitHub Actions `windows-latest`; personal desktop download trust and native host loading remain unverified. See the full verification matrix in [docs/management.md](docs/management.md#获取和核对) (Chinese).

## Four-Layer Workflow & Shortest Effective Path

Most AI collaborations drift not because code is hard to write, but because requirements stay ambiguous, small fixes get buried in heavy ceremony, or boundaries disappear in the next session.

```text
Layer 0 · Adoption Base   AGENTS.md pointer ──▶ evospec/guidance.md (sole opt-in signal; zero intrusion elsewhere)
Layer 1 · Shortest Path   Q&A (no writes) │ Exploration (chat-only) │ Light Fix (code + devlog) │ Formal Change (5 stages)
                          Formal stages: Co-create ─▶ Design (optional, 5 red lines) ─▶ Build ─▶ Accept ─▶ Archive
Layer 2 · Active Layer    6 default core skills combined on demand (no stage lock) + 6 shared reference specs
Layer 3 · Read-Only Tools 5 optional tools (Tool Pack 1.3.0, explicit invocation only, strictly zero side effects)
Layer 4 · CLI Guardrails  evospec check knowledge │ check changes │ hook reminder (deterministic, no LLM, read-only)
```

- **Give AI room to explore.** No rigid questionnaires; the AI inspects the codebase, looks for counterexamples, and designs, implements, and self-tests within your authorization.
- **Keep key trade-offs human.** You decide direction, major trade-offs, irreversible red lines, and final delivery. Small fixes finish and log briefly; formal changes confirm before crossing phases or follow an explicit upfront boundary.
- **Let consensus evolve with the repo.** Acceptance runs against real user paths, only confirmed rules graduate via three-way semantic merge into `evospec/specs/`, and the next iteration starts from what changed.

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

## Three Permission Layers: Skills, Tools & CLI Checks

### Active Layer — 6 Core Skills (Installed by Default)

Combined dynamically on demand; invoking a skill never silently changes stage or authorization:

| Core Skill | Role & Effect | Read/Write Boundary |
| --- | --- | --- |
| [`evospec-explore`](resources/skills/evospec-explore/SKILL.md) | Challenge assumptions, surface real counterexamples, compare mutually exclusive trade-offs | Chat-only by default; writes drafts only under explicit consent |
| [`evospec-design`](resources/skills/evospec-design/SKILL.md) | UX interaction selection, localized prototypes, three-frame verification, and anti-AI-slop refinement (8 topical guides) | Read-only for critique; writes prototypes/UI only within authorization |
| [`evospec-evolve`](resources/skills/evospec-evolve/SKILL.md) | Write verifiable rules & numbered ACs, backfill existing specs, run semantic three-way merges | Drafts stay in `changes/`; only verified, accepted rules enter `specs/` |
| [`evospec-change`](resources/skills/evospec-change/SKILL.md) | Three-way handoff check (`change.md` × Git state × active authorization), parallel work, and archiving | Strictly read-only for status queries; never runs `git commit` unapproved |
| [`evospec-acceptance`](resources/skills/evospec-acceptance/SKILL.md) | End-to-end verification, user walkthroughs, counterexample checks, and delivery gate | Read-only evaluation; separates real tests, simulations, feel, and sign-off |
| [`evospec-audit`](resources/skills/evospec-audit/SKILL.md) | Systematic consistency review across specs, architecture, tests, and actual behavior | Strictly read-only report first; edits only user-selected scope |

Backed automatically by 6 shared reference specs under `references/shared/` (`authority`, `knowledge`, `criteria`, `evidence`, `decisions`, `consistency`).

### Read-Only Inspection Layer — 5 Optional Tools (Tool Pack 1.3.0)

Bundled offline in [Tool Pack 1.3.0](resources/tools/README.md) (Chinese) and **not installed by default**; even when installed, they run **only when explicitly invoked by name** and never modify code, `evospec/`, stage, or authorization:

- **`evospec-sharpen`** (pure text) — Translates rough ideas against the real repo into a one-screen intent brief with reframing and key boundaries.
- **`evospec-impact`** (enhanced scripts use Python 3) — Traces how a change affects existing users, legacy data, and subsequent runs.
- **`evospec-challenge`** (enhanced scripts use Python 3) — Finds minimal counterexamples where existing checks pass yet the user goal still fails.
- **`evospec-design-check`** (zero npm deps; live check uses Node 22+ & local Chrome/Chromium/Edge, degrades gracefully to static review) — Multi-viewport DOM/contrast/overflow/anti-AI-slop audit separating hard `errors` from contextual `signals`.
- **`evospec-review`** (pure text) — Read-only red-team diff review and anti-fake-green test audit against `decision.md`, `specs/`, and `change.md`.

### Deterministic CLI Layer — 3 Read-Only Commands

No LLM calls and zero writes to `evospec/`:

- **`evospec check knowledge`** — Verifies relative links, GFM anchors, global AC / `D-xxxx` ID uniqueness (including sharded logs/decisions), archive timeline links, and symlink/FIFO safety.
- **`evospec check changes`** — Prints a deterministic overview of all in-progress `evospec/changes/*/change.md` stages and states.
- **`evospec hook reminder`** — Emits a one-line recovery reminder for enabled repos (silent exit `0` otherwise) for user-configured host hooks.

## Common Workflows

- **Fuzzy UI redesign:** `evospec-sharpen` → `evospec-design` → `evospec-design-check` → `evospec-acceptance`
- **Core business rule change:** `evospec-explore` → `evospec-evolve` → `evospec-change` (upfront authorization) → `evospec-impact` + `evospec-review` → `evospec-acceptance` → `evospec check knowledge`
- **Cross-session / parallel handoff:** `evospec check changes` + `evospec hook reminder` → `evospec-change` (read-only three-way check) → `evospec-evolve` (semantic three-way merge)
- **Claim check or legacy module audit:** `evospec-challenge` (single claim) or `evospec-audit` (read-only system report)
- **Quick fix with automatic guardrail:** Lightweight fix + `devlog.md` note; stops automatically to ask if a change conflicts with `decision.md`

## Managing an Existing Setup & What Lives in `evospec/`

- **Read-only check:** Ask your host AI to inspect user- and project-level CLI, guidance, and skill versions without modifying files, and verify auto-loading in a fresh session.
- **Offline updates only:** The CLI never self-updates online; verify checksums and preview with `--dry-run`.
- **Safe exit:** Disabling removes managed guidance while keeping skills and `evospec/` intact; uninstalling removes managed resources only and never deletes project knowledge.

Project knowledge stays in plain Markdown under `evospec/`:
`guidance.md` (opt-in guidance) · `changes/` (active drafts & authorization) · [`specs/`](evospec/specs/product.md) (delivered rules & ACs) · [`architecture/`](evospec/architecture/overview.md) (live architecture) · [`decision.md`](evospec/decision.md) (`D-xxxx` rationales) · [`archive/`](evospec/archive/) · [`devlog.md`](evospec/devlog.md) · `backlog.md`.

## Documentation & License

- [README.md](README.md) (Chinese) — Full workflow guide, 5 scenario playbooks, prompt examples, and environment management workflows.
- [INSTALL.md](INSTALL.md) (Chinese) — Official installation and checksum verification guide.
- [docs/management.md](docs/management.md) (Chinese) — Host entrypoints, manual CLI commands, upgrades, and recovery.
- [Philosophy (Chinese)](https://kangapp.github.io/EvoSpec/philosophy.html) · [Case Studies (Chinese)](https://kangapp.github.io/EvoSpec/cases.html) · [Issues](https://github.com/kangapp/EvoSpec/issues)

Licensed under [Apache License 2.0](LICENSE). Use of the EvoSpec name and logo is governed by [TRADEMARKS.md](TRADEMARKS.md) (Chinese).
