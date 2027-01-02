<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/handoff-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/handoff.svg">
  <img src="docs/assets/handoff.svg" alt="EvoSpec · Two birds carrying one thread">
</picture>

**Agree once, continue next time.** EvoSpec (`v0.5.4`, Tool Pack `1.3.0`) is an open-source toolkit for human-AI software collaboration. It keeps goals, trade-offs, and acceptance criteria in your repository so work does not start from vague prompts, small fixes stay lightweight, and decisions survive across sessions and teammates.

[中文](README.md) · English

---

## Design Philosophy

Most AI coding collaborations drift for three simple reasons: **coding starts before requirements are clear, small fixes get buried in heavy ceremony, or key decisions vanish in the next session**.

EvoSpec organizes human-AI collaboration around three principles:

- **You make the calls; AI drives execution:** Leave repo exploration, trade-off analysis, coding, and self-testing to AI, while you own direction, key decisions, and final sign-off.
- **Shortest effective path by default:** Questions leave files untouched, small fixes go straight through with zero ceremony, and larger changes align acceptance criteria before coding. The workflow stays in the background—no steps or jargon to memorize.
- **Consensus lives in the repo:** Confirmed rules, decisions, and active change state stay as plain Markdown under `evospec/`, evolving in Git across sessions, people, and tools.

---

## How to Install

Works with **Codex (desktop / CLI)**, **Claude Code CLI**, and **Cursor Agent** (CLI also provides an open-directory preset `--host agents`). Open your AI host in the target repository and send this prompt:

```text
Please install EvoSpec following the official guide and verify the source and SHA-256 first:
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
Ask me whether to install at user scope or project scope, and whether to enable it in this repo.
Show a dry-run preview and wait for my confirmation before writing anything.
Afterwards run a read-only check and explain how to verify auto-loading in a fresh session.
```

You only need to decide two things during setup:

1. **Where to install:** **User scope** installs into your home directory for reuse across repos; **project scope** puts skills inside the repo for team sharing without touching personal configs.
2. **Whether to enable this repo:** Installing skills never affects other repos. Only repos you explicitly enable receive `evospec/guidance.md` and opt into the workflow.

After enabling, **start a fresh session** at the project root and begin working normally.

> **Language & platform scope:** CLI output and core skill instructions are currently written in Chinese, while your host AI still communicates and maintains `evospec/` in your project's own language. `v0.5.4` binaries have no official publisher signature—verify `SHA256SUMS` for file integrity only and stop if your OS blocks execution. macOS (Apple Silicon) is verified across all three hosts; Windows and Linux are verified via CI tests and offline CLI lifecycle checks, while desktop download trust and native host loading remain unverified. For manual installs, offline updates, disabling, and uninstalling, see the docs at the bottom.

---

## Skills, Tools & CLI

EvoSpec ships with **6 default core skills**, **5 optional read-only tools**, and **1 local CLI binary**.

### Core Skills (6 Installed by Default)

Just describe what you want in plain language—the AI combines these skills automatically. You can also ask for any of them directly when you want a specific entry point.

| Skill | When to Use | How to Use | What You Get |
| --- | --- | --- | --- |
| `evospec-explore` | Idea is fuzzy, options conflict, or hidden assumptions might fail | "Don't edit files yet—help me spot what could break this idea." | Key assumptions, counterexamples, 1–2 concrete trade-off options, and ways to validate them (chat-only by default) |
| `evospec-design` | Building a new UI, reworking a page, or comparing layouts | "Try two layouts with this real content and compare them before editing." | Comparable layout/interaction options or prototypes, refined into final UI within authorization (read-only for critique) |
| `evospec-evolve` | Turning consensus into verifiable ACs, backfilling specs, or merging delivered rules | "Turn what we agreed into an acceptance draft and list open questions separately." | Numbered, verifiable rules and acceptance criteria; merges into `evospec/specs/` only after you sign off |
| `evospec-change` | Tracking a formal change, resuming after a break, parallel work, or archiving | "Pick up where we left off—sync me on current status first." | Reconciled status against Git, active authorization, and next steps; maintains `change.md` and archives on sign-off (read-only for status checks, never auto-commits) |
| `evospec-acceptance` | Checking whether a finished change actually works end-to-end | "Walk me through the real user flow plus one error recovery." | End-to-end acceptance judgment separating real runs, simulations, and untested items (read-only evaluation) |
| `evospec-audit` | Specs, architecture, tests, and code have drifted apart | "Run a read-only check on where specs, tests, and code disagree." | Read-only drift report separating code bugs, stale docs, and missing evidence (edits only approved scope) |

### Optional Read-Only Tools (5 Available On Demand)

Not installed by default; opt in during install preview or add later via CLI. Even once installed, they **run only when explicitly named and stay strictly read-only—never editing code, `evospec/`, or change state**.

| Tool | When to Use | How to Trigger | What You Get |
| --- | --- | --- | --- |
| `evospec-sharpen` | Rough idea is hard to articulate and you do not want the AI guessing | "Use `evospec-sharpen` to turn this idea into an intent brief." | A one-screen intent brief grounded in the codebase, naming exact targets, key boundaries, and 1–3 open questions |
| `evospec-impact` | Unsure what downstream users, legacy data, or next runs a change affects | "Use `evospec-impact` to check what this change affects downstream." | A checklist of impacted downstream flows, legacy data, and next-run behavior (with optional reusable comparison scripts) |
| `evospec-challenge` | A conclusion sounds plausible but you suspect blind spots | "Use `evospec-challenge` to find a counterexample to this conclusion." | A minimal counterexample that breaks the claim, the conditions where it still holds, and evidence gaps |
| `evospec-design-check` | Web UI changed and you want objective checks for layout or AI-slop signals | "Use `evospec-design-check` on `dist/index.html`." | Multi-viewport audit report separating hard `errors` (contrast, overflow, tap issues) from contextual `signals` |
| `evospec-review` | Before merge or sign-off, checking for broken decisions or fake-green tests | "Use `evospec-review` for a red-team review of the current diff." | Tiered red-team report listing blockers, scope/decision trade-offs needing your call, fake-green tests, and high-risk edges |

All five work in normal chat with zero setup; live multi-viewport checks in `evospec-design-check` use Node.js 22+ and a local Chrome/Chromium/Edge browser (degrading cleanly to static checks if unavailable), and reusable comparison scripts in `evospec-impact` / `evospec-challenge` use Python 3.

### CLI Tool (Local Single Binary)

`evospec` is a standalone local binary with **no LLM calls and zero writes to project knowledge**:

| Command | When to Use | Output / Result |
| --- | --- | --- |
| `install` / `enable` / `check` / `update` / `disable` / `uninstall` | Installing, enabling, checking, offline upgrading, disabling, or uninstalling (normally run by AI, or manually with `--dry-run`) | Shows a preview before writing, applies changes safely, reports verification status, and always preserves `evospec/` |
| `evospec check knowledge` | Before/after archiving or big doc edits | Reports broken relative links, invalid GFM anchors, duplicate IDs, and symlink safety issues with exact file lines |
| `evospec check changes` | Returning after a break or juggling parallel work | Prints a one-screen overview of all active changes, stages, and states |
| `evospec hook reminder` | Preventing missed guidance after compaction or in new sessions (wire into your host hook) | Prints a one-line recovery reminder (version, `guidance.md` path, active changes) in enabled repos; silent exit `0` elsewhere |

---

## Best Way to Use It

**Rule of thumb: talk to your AI the way you talk to a reliable teammate—once enabled, the AI already knows the workflow rules, so you never have to recite process terms or file names.** Four everyday habits cover almost everything:

### 1. Small Fixes: Just Ask Directly

No workflow prefixes needed for routine bugs or clear tweaks:

```text
Clicking Export twice sends duplicate requests—please fix it.
```

The AI fixes the issue, adds tests, and logs a brief line automatically. It only stops to ask if the fix would break an earlier project decision.

### 2. Larger Changes: Pause First → Authorize Once → Sign Off After Trying It

For new features or core logic changes, this three-beat habit avoids both rework and constant interruptions:

1. **Add "don't edit code yet" up front:** Drop your rough idea (or invoke `evospec-sharpen` if it is still fuzzy) so the AI checks the repo, surfaces risks, and drafts acceptance criteria first.
   ```text
   I want family members to share one phone number during event signup. Don't edit code yet—show me
   where this could go wrong and draft the acceptance criteria first.
   ```
2. **Authorize up to a testable state in one go:** Once the plan looks right, give a clear boundary so it can keep moving.
   ```text
   Go ahead with this plan until I can try it locally. Stop and ask only if the scope needs to change
   or something risky comes up.
   ```
3. **Try the real flow before closing out:** For risky diffs or UI work, optionally run `evospec-review` or `evospec-design-check` before merging; once your own walkthrough feels right, close it out:
   ```text
   Tried it and it looks good—approved for delivery, please archive it.
   ```

### 3. Next Day or Fresh Session: Skip Re-Explaining Context

Run `evospec check changes` in your terminal if you have multiple threads open, then simply ask in a new session:

```text
Let's continue the previous change—sync me on where things stand first.
```

The AI checks `evospec/` against Git state and brings you up to speed.

### 4. Unfamiliar Code or High-Risk Edits: Scout Read-Only First

Before modifying legacy modules or touchy logic, explore read-only first:

- Ask the AI to run a read-only check on whether specs, tests, and code still match, then pick what to fix from the report.
- When unsure about ripple effects or skeptical of a "tests pass" claim, call `evospec-impact` or `evospec-challenge` before committing to a direction.

### Where to Look in `evospec/` When You Want to Check Records

Everything lives as plain Markdown under `evospec/` and stays intact even if you disable or uninstall EvoSpec:

- `evospec/changes/` — Active and parked changes (status, drafts, and active authorization)
- `evospec/specs/` — Delivered long-term rules and acceptance criteria
- `evospec/decision.md` — Major trade-offs and the reasoning behind them
- `evospec/devlog.md` — Delivery timeline and brief logs of small fixes

---

## More Docs

- [Website Handbook & Illustrated Cases (Chinese)](https://kangapp.github.io/EvoSpec/)
- [AI Installation Guide (Chinese)](INSTALL.md) — First-time install, manual downloads, source builds, and checksum verification
- [Environment Management & CLI Guide (Chinese)](docs/management.md) — Copyable AI prompts for check/update/disable/uninstall, CLI commands, platform verification matrix, and troubleshooting
- [Optional Read-Only Tools Guide (Chinese)](resources/tools/README.md) — Advanced usage, no-install mode, and regression verification for the 5 optional tools
- [中文 README](README.md) · [Issues](https://github.com/kangapp/EvoSpec/issues) · [Apache License 2.0](LICENSE) · [Trademarks (Chinese)](TRADEMARKS.md)
