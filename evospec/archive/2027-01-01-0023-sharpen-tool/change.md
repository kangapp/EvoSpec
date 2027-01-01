# 0023 · 新增独立工具 `evospec-sharpen`（想法翻译）

**已完成 · 已归档 · 2027-01-01**

用户审阅全部自动化测试、隔离候选二进制端到端实证及 3 个异构 Agent（Antigravity、Codex、Claude）5 场景只读验证结果后明确认可本次交付（回复原话：“认可”，所指范围为 `0023` 新增纯文本独立工具 `evospec-sharpen` 与工具包 `1.1.0` CLI 离线选装管理，保持当前方案并同步长期规格、架构、`D-0020` 及归档收口，不提交 Git、不发布 Release、不升级仓库 `0.5.1` 项目安装副本）。已同步 `specs/product.md`、`specs/tools/{spec,acceptance}.md`（新增 `AC-TOOL-018`、`AC-TOOL-019`）、`specs/installation/cli.md`、`architecture/overview.md`、`decision.md`（新增 `D-0020`）与 `devlog.md`。本项授权结束。

- **初始基线**：提交 `8954f13`（EvoSpec `0.5.1` / 工具包 `1.0.3`）。
- **关联资料**：[工具规格](../../specs/tools/spec.md)、[工具验收标准](../../specs/tools/acceptance.md)、[CLI 规格](../../specs/installation/cli.md#选装与单独管理工具)、[D-0009](../../decision.md#d-0009--影响分析与检验判断独立分发)、[D-0010](../../decision.md#d-0010--内嵌工具供离线选装)、[D-0020](../../decision.md#d-0020--新增纯文本独立工具-evospec-sharpen想法翻译)。

---

## 背景与动机

日常开发中，用户在提出前后端交互或流程想法时，常出现“心里有画面但说不全步骤、或找不到贴切术语表达效果”的情况；直接交给宿主 AI 时，AI 要么急于脑补改代码导致返工，要么抛出冗长的多题审讯问卷。

现有六项核心 Skill（`explore` 偏方向/前提、`design` 偏 UI/UX 出稿、`evolve` 偏收口定稿）不覆盖“动手前结合项目现场做口语翻译与边界补全、硬停等确认”的轻量动作。为守住默认六项核心不膨胀，参考 [D-0009](../../decision.md#d-0009--影响分析与检验判断独立分发) / [D-0010](../../decision.md#d-0010--内嵌工具供离线选装)，拟新增第 3 项**仅在明确点名时触发、严格只读不改原件**的独立工具 `evospec-sharpen`。

### 试跑实证摘要（会话临时区隔离对照）

在前端交互、后端批量导入、前后端订单防重 3 套带真实代码与 `decision.md` 约束的夹具上，经 Orca 编排 Codex 与 Claude 跑完 Baseline / v1 / v2 对照：
- **Claude（`MiniMax-M4`）**：待确认问题从 Baseline 24 个收敛至 9 个（-62.5%），v2 单主体约束将 3 题总篇幅从 v1 20.9 KB 压缩至 10.1 KB（低于 Baseline 14.2 KB），消除重复叙述并保留高质量换框与行内找词。
- **Codex（`gpt-6.3-astra`）**：v2 总篇幅由 Baseline 6.2 KB 降至 5.1 KB（单题约 17 行、一屏可读），在去过拟合（草案不含夹具词）前提下主动行内加粗点出“非模态侧抽屉 / 批次幂等 / 逐行回执 / 断点续传 / 端到端幂等”并清晰并列原意与换框。
- **v2 暴露并拟顺手消除的小瑕疵**：草案括号中的示例术语（“乐观更新”）被 Claude 在 Case 1 机械借用；拟在定稿正文中删去具体术语枚举，避免模型套词。

---

## 目标与范围（草稿）

1. **新增独立工具目录 `resources/tools/evospec-sharpen/`**：
   - `SKILL.md`：仅在用户明确点名时触发；先读项目现场（代码/组件/接口 + 既有 `evospec/specs/` 与 `decision.md`），以单份紧凑「意图确认稿」作为唯一主体输出——包含行内加粗找词与原意/换框并列（Reframe）、主路径与 2～4 个关键边界补全（Sharpen）、默认建议与 1～3 个关键待确认点；严格只读，不修改原件、不写记录、不推进阶段。
   - `agents/openai.yaml`：配置 Codex 展示元数据并设置 `allow_implicit_invocation: false`。
   - 保持纯文本形态，不附带多余的 `scripts/*.py` 与 `references/`（无需对照脚本或回归检查器）。
2. **CLI 离线内嵌选装与全生命周期管理**：
   - `resources/tools.go` 扩展 `ToolNames` 支持 `sharpen`；`resources/bundle.go` 嵌入对应文件；
   - `resources/tool-releases.json` 保留 `1.0.0`～`1.0.3` 全部历史摘要并新增新版本（待定 `1.1.0`）三项工具摘要；
   - CLI 菜单、帮助文案、`--tool` 参数校验与非交互提示同步支持 `sharpen`；
   - 默认安装仍保持六项核心、不默认安装任何工具；旧版（`1.0.0`～`1.0.3`）升级时仅升级已装受管项，绝不自动补装未选的 `sharpen`；
   - 保持既有手动副本保护、局部卸载、完整卸载、并发修改保护与跨宿主共享目录规则一致。
3. **测试与文档同步（验收通过并获认可交付后同步长期规格）**：
   - 更新 Go 单元测试（`resources/tools_test.go`、`cmd/evospec/tools_test.go`、`internal/manage/tools*_test.go`）与工具包自测（`resources/tools/tests/`）；
   - 更新 `resources/tools/README.md`、`docs/management.md`、`README.md` / `README.en.md` 相应说明；
   - 长期规格待交付同步：`evospec/specs/product.md`、`evospec/specs/tools/{spec,acceptance}.md`、`evospec/specs/installation/cli.md`、`evospec/architecture/overview.md`、`evospec/decision.md`。
4. **明确排除项**：
   - 不改动默认六项核心 Skill 与常驻引导 `resources/guidance/project.md`；
   - 不在本变更中发布 Release、推送远程或升级本仓库项目级安装副本（遵循 [D-0006](../../decision.md#d-0006--使用已交付的-evospec-开发后续版本)）。

---

## `evospec-sharpen/SKILL.md` 正文草稿（v2.1 · 去除示例词干扰）

```markdown
---
name: evospec-sharpen
description: "仅在用户明确调用 evospec-sharpen 时，结合当前项目把口语化、不完整或词不达意的想法翻译成清晰、可核对的意图与边界，供用户确认后再进入后续流程。提及名称、普通咨询或日常自检时不自动使用。"
---

# 想法翻译

**开始前先确认用户是否明确点名本工具。** 仅提名称、普通咨询或日常自检都不算。未明确点名时，立即停止使用本 Skill，不读随附资料，直接按普通任务完成。

先读当前项目现场，再翻译用户的想法。前端看对应页面、组件、交互与样式约定；后端看接口、数据流、状态与错误处理；同时核对已有 `evospec/specs/` 与 `decision.md`，不脱离项目空谈，也不遗漏既有约束。

**直接以一份简洁、独立可读的「意图确认稿」作为唯一主体输出**（单题尽量控制在一屏内），不先铺一遍长分析再抄一遍确认稿，同一事实只说一次：

- **找准说法与换框（Reframe）**：在确认稿开头，用当前项目的具体对象重述你想达到的效果；遇到口语词不达意处，**在行内用加粗点出对应的准确行业或交互说法**并顺口解释，不另起冗长对照表，也不堆砌黑话。若原话把猜测的实现手段当成了目标，或与既有约定冲突，先忠实保留原意，紧接着并列写出换框后的更准表述与核心差别，由用户决定取舍。
- **串通链路并补关键盲区（Sharpen）**：按“触发 → 过程/状态变化 → 可观察结果”写清主路径，只补最容易漏且会改变结果的 2～4 个关键边界（前端如中途打断、空/加载/报错态、窄屏与遮挡、撤销恢复；后端如重复提交/并发、部分失败与重试、旧数据兼容、权限与上限）。
- **默认兜底 + 只问 1～3 个关键歧义**：能按项目现状合理兜底的细节直接收进「默认建议」，**只列 1～3 个会改变体验或规则的待确认点**及不同选择的后果，不抛长问卷，不替用户拍板。

结尾明确问用户是否符合本意、哪几处需要调整。确认后的内容可直接衔接后续开发、`evospec-design` 试排或 `evospec-evolve` 规格与验收标准。

遵循当前项目引导。保持原件、当前阶段和授权不变，不顺手修改代码、写入记录或推进流程。
```

---

## 拟议验收依据（草稿）

- **AC-TOOL-018 · 想法翻译（`evospec-sharpen`）按需点名、结合现场翻译与换框并严格只读**（接续 [AC-TOOL-017](../../specs/tools/acceptance.md#选装与管理)）：
  - 仅提名称或日常自检不触发；明确点名后先核对当前项目代码与既有约束（含 `evospec/specs/` / `decision.md`），输出单份紧凑「意图确认稿」；
  - 面对口语化前后端描述，行内给出准确说法并补齐 2～4 个关键边界，将低风险项收进默认建议、待确认问题克制在 1～3 个；
  - 面对将实现手段误当目标或与既有决定冲突的表述，先忠实保留原意再并列换框表述与差别交用户取舍；全程不修改项目文件、不写入记录、不推进变更阶段。
- **AC-TOOL-019 · 三项可选工具的离线选装、独立升级与历史兼容**：
  - 默认安装仍仅装六项核心；预览展开与 `--tool sharpen` 可单独或组合安装/补装/检查/更新/卸载 `evospec-sharpen`（纯文本 2 文件 + 清单 + 外部记录）；
  - 从历史受管工具包（`1.0.0`～`1.0.3`，仅含 `impact`/`challenge`）升级时，已装受管项按授权升至新版，未选装的 `sharpen` 不自动新增；手动副本保护与局部/完整卸载边界保持与既有一致。

---

## 已确认的 3 项取舍

1. **命名**：CLI 参数 `--tool sharpen`、Skill 名 `evospec-sharpen`、中文名「想法翻译」。
2. **形态与版本**：纯文本 2 文件（`SKILL.md` + `agents/openai.yaml`，无 Python 脚本）；工具包版本升至 `1.1.0`（保留 `1.0.0`～`1.0.3` 历史升级摘要，旧版升级不自动补装未选的 `sharpen`）。
3. **阶段裁剪**：省去独立技术设计，直接完成开发实施与隔离实证后停待验收。

## 实施实证与已知限制

- **源码与工具包产物**：新增 [resources/tools/evospec-sharpen/SKILL.md](../../../resources/tools/evospec-sharpen/SKILL.md) 与 [agents/openai.yaml](../../../resources/tools/evospec-sharpen/agents/openai.yaml)；更新 `resources/bundle.go`、`resources/tools.go`、`resources/tool-releases.json`（`1.1.0` 三项摘要）、`resources/tools/README.md`、`cmd/evospec/{main,menu}.go`、`internal/manage/plan.go`。
- **自动化测试全绿**：
  - `go mod verify`、`go vet ./...`、`go test -count=1 ./...`（6 包全通过，含新增 `TestToolRelease` 三项全覆盖、`TestSharpenToolLifecycle` 与 `TestUpgradeFromV103DoesNotInstallUnselectedSharpen`）；
  - `python3 -B -m unittest discover -s resources/tools/tests -v`：30/30 通过（含新增 `test_sharpen_layout_and_guard`）；
  - `python3 -B -m unittest discover -s evals/tests -v`：13/13 通过。
- **隔离候选二进制端到端实证（darwin/arm64）**：
  - `--help` 正确展示 `--tool impact|challenge|sharpen`；
  - 默认 `enable --scope project --host codex` 仅装六项核心，不安装任何工具；
  - `install tools --tool sharpen --dry-run` 零写入；正式安装落盘 `SKILL.md`、`agents/openai.yaml`、`evospec.json` 与 `.agents/evospec-sharpen.json`（无 `scripts/`）；重复安装 `changed=false` 幂等；
  - `check tools` 准确报告 `impact=missing`、`challenge=missing`、`sharpen=complete (1.1.0)`；手改 `SKILL.md` 后检出 `state=conflict` 保护不覆盖；
  - 单宿主卸载触发 `SHARED_ENTRY`（exit `2`），联合 `--host codex --host cursor` 卸载后无残留；
  - 本仓库 `check knowledge --project . --json` 检查 111 份知识文件，零现行断链、编号冲突或安全异常。
- **行为实证（两轮累计）**：
  - 前期对照：Codex（`gpt-6.3-astra`）与 Claude（`MiniMax-M4`）在 3 套前后端夹具上完成 Baseline / v1 / v2 对照；
  - 终稿（v2.1）多场景异构复测：基于已落盘源码 `resources/tools/evospec-sharpen/SKILL.md`，经 Orca 编排 **Antigravity、Codex（`gpt-6.3-astra`）、Claude（`MiniMax-M4`）** 3 个异构 Agent 并行验证 5 个全新场景（Scene 1 仅提名称守门反例、Scene 2 前端批量删撤回、Scene 3 后端异步大报表安全导出、Scene 4 站内信秒级轮询撞 `D-0003` 换框、Scene 5 多环境配置迁移撞 `D-0004` 换框）：
    - 3/3 Agent 在 Scene 1 均严格守门不触发工具流程；
    - 3/3 Agent 在 Scene 2～5 全部零篡改（9 个夹具文件 SHA-256 全部一致）、无套词现象、全部命中既有 `D-0001`～`D-0004` 冲突并做到原意与换框并列；待确认点严格控制在每题 1～3 个（Codex 1/1/1/2，Antigravity 2/3/2/3，Claude 3/3/3/3）。
- **已知限制**：
  - 独立候选二进制仅在 `darwin/arm64` 实跑，未在 Windows / Linux 真机实测（推送后由双平台 CI 覆盖）；
  - 本轮多场景验证中 `cursor` 在本机启动报错 `Failed to initialize session services`，已干净停止未取得 Cursor 实跑样本；另未在真实宿主新会话中验证 Codex `openai.yaml` 发现与 `allow_implicit_invocation: false` 拦截；
  - 对外门面文档（`README.md`、`README.en.md`、`docs/management.md`）与长期规格留待认可交付/发版时同步，避免提前写入未发布的 `tools-v1.1.0` 下载链接。

## 已同步的长期规格与记录

- [产品规格](../../specs/product.md)、[工具规格](../../specs/tools/spec.md)、[工具验收标准](../../specs/tools/acceptance.md)（新增 `AC-TOOL-018`、`AC-TOOL-019`）
- [CLI 规格](../../specs/installation/cli.md#选装与单独管理工具)、[实际架构](../../architecture/overview.md#独立工具包)、[D-0020](../../decision.md#d-0020--新增纯文本独立工具-evospec-sharpen想法翻译) 与 [开发时间线](../../devlog.md)
