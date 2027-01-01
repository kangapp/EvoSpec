# 0016 · 开放宿主适配、Claude Code 兼容与分发闭环

成果验收 · 已完成 · 2027-01-01

用户于 2027-01-01 明确认可 0014 / 0015 / 0016 全部三项交付并授权收口，原话为“1”（对应认可全部三项交付、同步长期规格与架构、打磨审批当次多余警告、合回 master、归档并清理临时子 Worktree）。

已同步 [安装规格](../../specs/installation/spec.md)、[宿主接入](../../specs/installation/hosts.md)、[安装验收标准](../../specs/installation/acceptance.md#更新与退出)（修订 `IN-011` 并新增 `AC-IN-040`、`AC-IN-041`、`AC-IN-042`）、[实际架构](../../architecture/overview.md#内容如何到达宿主)、[D-0003 / D-0013 / D-0015](../../decision.md#d-0013--claudemd-共存显式审批导入) 与 [管理指南](../../../docs/management.md#哪些入口有证据)。收口时一并修复了 `CLAUDE.md` 审批成功当次残留预检警告的小瑕疵并补强单测。本仓库已安装的 `0.4.2` 副本保持原状，未发布 Release、未推送远程。

交付限制：① Claude Code CLI 2.1.358 与 Cursor CLI 在隔离沙箱受外部超时/未登录限制，未取得新会话加载与 Claude D-0011 实跑证据；② `scripts/install.ps1`、`packaging/homebrew/evospec.rb.tmpl` 与 `.github/workflows/release.yml` 仅完成静态核查（`sh -n`、`actionlint`、`ruby -c`、`GOOS=windows go vet`），未在 Windows 真机或 GitHub Runner 实跑；③ 代码签名与 macOS 公证仍为后续条件项。

## 阶段 4 实证摘要（E2E-1 / E2E-2 / E2E-3）

- **`--host agents` 与共享保护（E2E-1）**：存在干扰 `AGENTS.override.md` 时仍写入根 `AGENTS.md`、`.agents/skills/` 与 `evospec/guidance.md`；单卸 `agents` 触发 `SHARED_ENTRY` 零写入；三宿主联合 `enable/disable/uninstall` 零回归。
- **根 `CLAUDE.md` 显式审批导入（E2E-2）**：有/无末尾换行中文 `CLAUDE.md` 双变体全生命周期实测通过——默认 `enable` 保留原文并给 `optional_approvals.import-agents`；匹配审批追加独立 3 行 `evospec:import` 块后 `check` 为 `complete` 且无 `import_risk`；修改原文复用旧审批报 `APPROVAL_STALE`；共用 Codex 时单停 Claude 返回 `partial/3` 保留 `AGENTS.md` 且 `CLAUDE.md` 逐字节无损还原（SHA-256 逐字相等）；手改导入块受 `GUIDANCE_MODIFIED + remove-guidance` 保护；未闭合围栏拒提供审批；审批成功当次多余预检警告已在收口中清除并经单测复验。
- **安装脚本（E2E-1）**：本地 HTTP 桩实测 `scripts/install.sh` 固定 `--version v0.5.0` 下载校验逐字节一致、篡改二进制退出 1 且零残留、`--install-cli` 交回 CLI 自安装生成有效 `install.json` 并通过 `check cli`。
- **真宿主新会话探针（E2E-3）**：Codex CLI 0.180.0 在 `--host agents` 已启用项目初始上下文自动加载 `AGENTS.md` 与 6 项 Skill 并按提示读出 `0.5.0`；未启用项目（仅装 Skill）零建档零写入，通过本例 D-0011/WF-001 验证。

初始基线：提交 `7560d92c`（`0.4.2` + `0013`），现行规格见 [宿主接入](../../specs/installation/hosts.md)、[CLI 规格](../../specs/installation/cli.md)、[D-0003](../../decision.md#d-0003--项目入口只保留索引安装时说明范围和能力)、[D-0013](../../decision.md#d-0013--claudemd-共存显式审批导入) 与 [D-0015](../../decision.md#d-0015--提供显式开放标准宿主预设---host-agents)。

## 目标与范围

1. **开放标准目录约定预设（`--host agents`）与宿主元数据重构**：
   - 在 `internal/hosts` 保留 `All = {codex, claude-code, cursor}` 作为默认发现与共享入口计算集合，新增 `Agents = "agents"` 与 `Known = {codex, claude-code, cursor, agents}` 供显式参数校验与规划使用。
   - `agents` 固定映射 `.agents/skills/` 与根 `AGENTS.md`（不读取 Codex `config.toml`、`AGENTS.override.md` 或备用文件）；在 `plan.go` 与 `tools.go` 中先于 `cursor` 规划并与同路径写入合并；在 `menu.go` 宿主选择器增加第 4 项保持 `IN-023` 等价。
   - 规格与帮助中仅将其表述为“`.agents/skills/` + 根 `AGENTS.md` 的开放目录约定预设”，不将未实测宿主写入支持承诺。
2. **Claude Code 根 `CLAUDE.md` 显式审批导入（独立实现 `internal/manage/claude_import.go`）**：
   - 仅处理根 `CLAUDE.md`（不改 `.claude/CLAUDE.md`、`CLAUDE.local.md`，也不碰已作为 Codex 备用索引的 `CLAUDE.md`）；默认 `enable --host claude-code` 保持不改写 `CLAUDE.md`、不阻断 `AGENTS.md` 与 `evospec/guidance.md` 写入（保持既有 `index_test.go` 行为），同时在预览与提示中给出 `/config` 与 `--approve import-agents=<digest>` 两种显式路径。
   - 受管导入区块使用独立边界 `<!-- evospec:import format="1" file="existing" sep="<0|1|2>" sha256="<hash>" -->` + `@AGENTS.md` + `<!-- evospec:import:end -->`（彻底隔离于 `evospec:begin`，不被 `ManagedText`、`parseBlock`、`observeAdoption`、`linkGuides` 误判为第二主入口，也不触发 `hosts/guidance.go` 的 `<!--` 假 `ImportRisk`）。
   - 审批摘要绑定根 `CLAUDE.md` 全字节、目标 `AGENTS.md` 内容与范围，若原文件含未闭合围栏/HTML 注释则拒绝追加；若审批后 `CLAUDE.md` 变更、删除或变为手写导入，报 `APPROVAL_STALE` 且禁用区块外重基；获准追加时与 `AGENTS.md` 及 `evospec/guidance.md` 编入同一 `updateGroup` 原子执行。
   - `disable`（含单独 `disable --host claude-code` 即使 `AGENTS.md` 因共享保留）对称移除受管 `evospec:import` 区块并逐字节还原原 `CLAUDE.md`；区块被手改时按 `GUIDANCE_MODIFIED` + `remove-guidance` 保护。
3. **零门槛校验下载脚本、Homebrew 模板与 Release CI 配置**：
   - 新增 `scripts/install.sh`（POSIX）与 `scripts/install.ps1`（PowerShell）：识别 OS/Arch、从固定稳定标签 `vX.Y.Z` 或 `releases/latest/download/`（仅 HTTPS，本地测试显式传 `--allow-insecure-http`）下载唯一精确文件名与 `SHA256SUMS`、在私有随机临时目录校验 SHA-256（拒绝覆盖、失败清理零残留）、执行绝对路径 `--version` 校验原生退出码（含 `$LASTEXITCODE`）；不私自复制到 PATH 绕过 `install.json`，提供 `--install-cli` 将长期安装交回 `./evospec install cli`。明确说明同源 `SHA256SUMS` 仅证完整性不证发布者身份。
   - 新增 `packaging/homebrew/evospec.rb.tmpl`（仅作发布后接入 Tap 的模板），在 `internal/manage/self.go` 对无记录外部程序维持保护并补充常见包管理器提示。
   - 新增 `.github/workflows/release.yml`（tag 排除 `tools-v*`、校验与 `resources/VERSION` 一致、调用 `scripts/build.sh` 生成 5 平台产物、附带 `windows-latest` 原生测试作业）；因授权不推远程，CI 作业本期仅交付配置与静态核对，交付报告中明确列为未实跑项。

## 验收依据

- **AC-IN-040 · 开放目录约定预设与三宿主保护零回归**：`evospec enable --host agents --scope project` 在空项目部署 `.agents/skills/`、根 `AGENTS.md` 与 `evospec/guidance.md`；既有三宿主退出（`disable --host codex --host claude-code --host cursor`、`uninstall --host codex --host cursor`）不因新增 `agents` 误触发 `SHARED_ENTRY`；单独 `uninstall skills --host agents` 触发 `SHARED_ENTRY` 提示共享方。
- **AC-IN-041 · 根 `CLAUDE.md` 显式审批导入与对称撤回**（同步关联修订 [IN-011](../../specs/installation/acceptance.md#引导版本与实际生效)）：已有根 `CLAUDE.md` 且未导入时，默认 `enable --host claude-code` 保留 `CLAUDE.md` 原文并正常部署 `AGENTS.md` 与引导正文，给出 `/config` 与 `--approve import-agents=<digest>` 选择；传入匹配审批后追加独立 `evospec:import` 区块并清除导入风险告警；修改 `CLAUDE.md` 后旧审批报 `APPROVAL_STALE`；单独 `disable --host claude-code` 对称撤回该区块并逐字节还原原文，手改导入块受 `GUIDANCE_MODIFIED` 保护。
- **AC-IN-042 · 安装脚本强校验、失败零残留且交回 CLI**：在本地受控 HTTP 桩中验证 `scripts/install.sh` 正常下载、SHA-256 核验与 `--version` 校验，且不自动启用项目或改动当前目录；当二进制或 `SHA256SUMS` 被篡改时退出非 0 且不留残留文件。

## 阶段 4 关联实证（复用既有标准，不新立号）

- 结合真实 Claude Code CLI（如当前环境 API 额度可用）或如实标注外部额度受限条件，补充核验 [WF-001](../../specs/workflow/acceptance.md)（D-0011 未启用项目守门）与 [IN-020 / IN-018](../../specs/installation/acceptance.md)（`CLAUDE.md` 共存加载）。

## 交付后待同步规格

- `evospec/specs/installation/hosts.md`、`cli.md`、`acceptance.md`（同步 `IN-011` 与 `agents` 预设说明）
- `docs/management.md`、`INSTALL.md`
