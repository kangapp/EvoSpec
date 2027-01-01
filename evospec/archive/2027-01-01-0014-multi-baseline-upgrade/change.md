# 0014 · 多前序基线直达升级

成果验收 · 已完成 · 2027-01-01

用户于 2027-01-01 明确认可 0014 / 0015 / 0016 全部三项交付并授权收口，原话为“1”（对应方案确认中的“认可全部三项（0014 / 0015 / 0016）交付：同步长期规格、架构、文档，合回 master、归档 0014～0016、追加 devlog.md 并清理临时子 Worktree”）。

已同步 [CLI 维护规格](../../specs/installation/cli.md#cli-自身的生命周期)、[安装验收标准](../../specs/installation/acceptance.md#更新与退出)（修订 `IN-030`、`AC-DES-004` 并新增 `AC-IN-037`）、[实际架构](../../architecture/overview.md#一次操作如何落地)、[D-0002 / D-0012](../../decision.md#d-0012--支持多正式历史前序基线直达升级) 与 [管理指南](../../../docs/management.md#更早版本)。本仓库已安装的 `0.4.2` 副本按 [D-0006](../../decision.md#d-0006--使用已交付的-evospec-开发后续版本) 保持原状，未发布 Release、未推送远程。

交付限制：6 代历史版本真实二进制直升在 macOS ARM64 实测通过；Windows 真机实跑仍缺。

## 阶段 4 实证摘要（E2E-1）

- 真实 `git archive` 编译 `v0.1.2`～`v0.4.2` 共 6 个历史正式二进制部署临时项目，经候选 `0.5.0` 一步配套升级后，纯核心 58 个文件均与全新 `0.5.0` 安装逐字节一致，重复更新 `changed=false`。
- `v0.1.2`（5 项核心）自动预告并补齐 `evospec-design`；`v0.4.1` 带受管 `impact` 1.0.0 同步升至 1.0.1 且保留原安装随机 ID（66 文件中 64 逐字节一致，2 份元数据保留原安装 ID 且校验全过）。
- 负面反例全通过：`v0.1.1` 报 `CONTENT_UNKNOWN`（exit 2）；`v0.2.0` 手改引导触发 `GUIDANCE_MODIFIED` + `--diff` + `--approve`；`v0.3.0` 删 `evospec/guidance.md` 后单侧 `update skills` 触发 `DEPENDENCY_BLOCKED`。

初始基线：提交 `7560d92c`（`0.4.2` + `0013`），现行规格见 [CLI 自身的生命周期](../../specs/installation/cli.md#cli-自身的生命周期) 与 [D-0002](../../decision.md#d-0002--离线升级应保留继续维护的能力) / [D-0012](../../decision.md#d-0012--支持多正式历史前序基线直达升级)。

## 目标与范围

将离线升级前序校验由单一 `predecessor.json` 扩展为内嵌多历史正式发行摘要表 `resources/baselines.json`，支持从 `0.1.2` 及之后经仓库正式 Git Tag 核实的所有历史版本（`0.1.2`、`0.2.0`、`0.3.0`、`0.4.0`、`0.4.1`、`0.4.2`）一步配套升级到候选版本 `0.5.0`。

- 同步递增开发态候选号至 `0.5.0`（仅改 `resources/VERSION`、`resources/guidance/project.md` 与六份 `resources/skills/*/SKILL.md` 的版本标题，不改业务正文）。
- **精确历史核对**：仅当前版本与内嵌 `kit`/`Guide` 逐字节比对；所有早于当前版本的历史资源（Skill 清单、引导正文、四类引导区块摘要）一律必须精确命中 `baselines.json` 中的对应版本条目，消除未收录版本靠改号绕过核对的漏洞。
- **数据驱动新增项识别**：按命中基线中 `Skills[name]` 是否为空识别新增能力（`0.1.2` 五项升六项自动识别 `evospec-design` 为 `added`），不硬编码版本号比较。
- **配套升级与正文缺失修补**：按历史基线顺序检查跨版路径是否存在 `compatible: false`（当前历代均为 `false`），强制引导与关联 Skill 配套更新；修补 `evospec/guidance.md` 缺损/损坏时索引误用当前版号导致放行单侧 Skill 更新的缺陷。
- 保留手改差异审批（`GUIDANCE_MODIFIED` + `--approve`）、缺项恢复审批（`SKILLS_INCOMPLETE` + `--approve`）及工具包独立版本管理；`0.1.0` 与 `0.1.1` 保留分步升级说明。

## 验收依据

沿用并扩展既有标准 [IN-030](../../specs/installation/acceptance.md#更新与退出)（可信前序由单版扩展为受支持的多历史正式版，未收录异稿仍拒绝）与 [AC-DES-004](../../specs/installation/acceptance.md#更新与退出)（任一受支持正式前序缺少新增能力时的配套直升与缺原有项保护），另增一条新承诺：

- **AC-IN-037 · 跨多版直达升级的基线可核验与配套保护**：`resources/baselines.json` 收录 `0.1.2`～`0.4.2` 六个正式版本摘要且均与对应 Git Tag 重建结果逐字一致；对任一受支持旧版执行单侧更新（仅个人 Skill 或仅项目引导）或项目 `evospec/guidance.md` 缺损时，均被 `DEPENDENCY_BLOCKED` 拦截；对任一旧版手改受管引导仍精准触发 `GUIDANCE_MODIFIED` + `--diff`/`--approve`；`0.1.0`/`0.1.1` 及未收录版本仍报 `CONTENT_UNKNOWN`。

## 交付后待同步规格

- `evospec/specs/installation/cli.md`（“可核实的升级来源”由单前序改为多历史正式前序表）
- `evospec/architecture/overview.md`（“发行基线”段）
- `docs/management.md`（分步升级说明改为区分 `0.1.2+` 直升与 `0.1.0/0.1.1` 分步）
