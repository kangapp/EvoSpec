# 0015 · 项目知识库只读体检（check knowledge）

成果验收 · 已完成 · 2027-01-01

用户于 2027-01-01 明确认可 0014 / 0015 / 0016 全部三项交付并授权收口，原话为“1”（对应认可全部三项交付、同步长期规格与架构、合回 master、归档并清理临时子 Worktree）。

已同步 [产品规格](../../specs/product.md)、[实际架构](../../architecture/overview.md#一次操作如何落地)、[安装规格](../../specs/installation/spec.md)、[CLI 规格](../../specs/installation/cli.md)、[安装验收标准](../../specs/installation/acceptance.md#更新与退出)（新增 `AC-IN-038`、`AC-IN-039`）、[D-0014](../../decision.md#d-0014--cli-提供项目知识库的确定性只读体检) 与 [管理指南](../../../docs/management.md#按对象管理)。本仓库已安装的 `0.4.2` 副本保持原状，未发布 Release、未推送远程。

交付限制：UTF-8/NUL 检查仅作用于 Markdown（避免误报图片等二进制）；暂不解析 Markdown 引用式链接（`[text][ref]`）；Windows 路径实测待真机或 CI 补齐。

## 阶段 4 实证摘要（E2E-2 & 本仓库自检）

- 空项目与仅含 `evospec/guidance.md` 项目均返回 `success / exit 0 / changed=false` 且零误报；无参 `evospec check` 行为不变且不含 `knowledge`。
- 8 场景综合对抗沙箱严格遵守 `IN-029`（`status=success / exit 0 / changed=false`、项目快照零变化）：中文/双连字符 `#d-0013--claudemd`/重名 `-1`/围栏与行内代码/HTML 注释零误报；现行断链、失效中文锚点、`E2E-001` 与 `D-0001` 撞号（含字典序在前的 `00-alias.md`）、多级软链实指 FIFO（仅耗时 4.05 ms / 4.45 ms，零阻塞）全部精准命中；归档旧断链与漏记 `devlog.md` 仅进 `warnings[]`；6 项禁参全报 `failed / exit 1 / INVALID_ARGUMENT`。
- 收口后对本仓库真实 `evospec/` 全量自检通过，现行目录零断链、零撞号、零安全异常。

初始基线：提交 `7560d92c`（`0.4.2` + `0013`），现行规格见 [项目知识](../../specs/knowledge/spec.md)、[CLI 规格](../../specs/installation/cli.md) 与 [D-0014](../../decision.md#d-0014--cli-提供项目知识库的确定性只读体检)。

## 目标与范围

为 `evospec check` 新增直接命令专属的只读对象 `knowledge`（`evospec check knowledge [--project <dir>] [--json]`，不加入交互菜单），新增无循环依赖的独立包 `internal/knowledge`，把 `evospec/` 中确定性、易漏的机械检查下沉至 CLI。

- **严格隔离默认检查**：无参 `evospec check` 维持现有部署检查语义与 JSON 输出；`check knowledge` 在 `cmd/evospec/main.go` 中于 `manage.Prepare` 之前独立分流，拒绝 `--host`、`--scope user`、`--tool`、`--approve`、`--target-version`。
- **对齐 IN-029 与 Schema 1 语义**：检查完成（无论是否发现知识缺陷）均返回 `status: "success"`、退出码 `0`、`changed: false`；仅参数错误（`failed / 1`）或无法确定项目根（`action_required / 2`）返回非零。每条实质缺陷以 `object: "knowledge"`、`scope: "project"`、`path: "<relpath>:<line>"`、`outcome: "unchanged"` 与 `state`（`broken` / `collision` / `unsafe`）写入 `results[]`；提示性观察写入 `warnings[]`。
- **精简后的确定性检查项（底层统一用 `os.OpenRoot(projectRoot)` 限界防越界）**：
  1. **相对链接与 GFM 锚点可达性**：扫描 `evospec/**/*.md`（按语法结构跳过围栏代码块、行内代码与 HTML 注释），核对相对目标文件/目录存在（含指向 `evospec/` 之外的仓库路径）；对 `.md` 目标按 GFM 规则校验 `#anchor`（支持中文、连续连字符如 `d-0013--claudemd`、同名标题 `-1`/`-2` 碰撞）。现行目录失效 → `state: "broken"`；`archive/` 历史快照内失效 → `warning`。
  2. **三类确定性编号唯一性**：
     - 长期 `evospec/specs/` 内（排除 `archive/` 与 `changes/`）验收标准**定义位**（仅认表格首列与粗体标题完整 ID，忽略正文引用）重复 → `state: "collision"`；
     - `evospec/decision.md` 中 `### D-\d{4}` 标题重复 → `state: "collision"`；
     - `evospec/changes/` 与 `evospec/archive/` 的 4 位变更号（取归档日期后的 4 位，跳过历史无号目录如 `cli-online-update`、`hook-enhancement`、`2026-12-26-v0.1`）重复 → `warning`（尊重并行分支可能暂时同号）。
  3. **归档时间线引用完整性**：`evospec/archive/<dir>` 在 `evospec/devlog.md` 中未出现链接 → `warning`。
  4. **安全与文本完整性**：越界符号链接、软链循环、特殊文件、非法 UTF-8 或空字节（含归档目录内）不跟随读取，记录 `state: "unsafe"`（非法文本提示复用 `UNSUPPORTED_TEXT` 语义）。

## 验收依据

- **AC-IN-038 · 知识库只读体检隔离且优雅兼容**：无参 `evospec check` 行为不变；对未建 `evospec/` 或仅有 `evospec/guidance.md` 的项目运行 `evospec check knowledge --json`，返回 `status: "success"`、`changed: false` 且无写入；非法组合参数（如 `--host`、`--scope user`、`--tool`）在扫描前返回错误。
- **AC-IN-039 · 链接、锚点、编号与安全边界精准核对**：对本仓库真实 `evospec/` 运行 `check knowledge --json` 零误报（归档中的已知旧锚点与删文件仅作 `warning`，现行目录无假阳性）；对故意埋入的现行断链、中文/重名失效锚点、长期规格标准撞号、决策号撞号、越界软链与损坏 UTF-8 均以准确 `state` 写入 `results[]`；代码块/行内代码/HTML 注释中的伪链接零误报。

## 交付后待同步规格

- `evospec/specs/product.md`、`evospec/architecture/overview.md`、`evospec/specs/installation/spec.md`、`evospec/specs/installation/cli.md`（补充 `check knowledge` 边界与直接命令专属说明）
- `cmd/evospec/main.go` 顶部注释与帮助文本
