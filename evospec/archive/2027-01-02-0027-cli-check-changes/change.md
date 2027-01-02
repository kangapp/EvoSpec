# 0027 · 阶段二：CLI 只读全局变更态势 `evospec check changes`

成果验收 · 已完成 · 已归档 · 2027-01-02

用户审阅三阶段完整验收报告后明确认可交付并授权提交 Git（回复原话：“全部认可，一并提交到git”，所指范围为认可 `0026`、`0027`、`0028` 三期全部成果、同步长期规格/架构/决策与归档，并一并提交至本地 Git；不发布 Release、不推送远程、不修改本仓库 `.agents/` 安装副本）。已同步 [产品规格](../../specs/product.md)、[CLI 规格](../../specs/installation/cli.md)、[安装验收标准](../../specs/installation/acceptance.md)（新增 `AC-IN-045`）、[实际架构](../../architecture/overview.md)、[D-0022](../../decision.md#d-0022--cli-扩展纯只读在途变更态势总览-evospec-check-changes) 与 [开发时间线](../../devlog.md)。本项授权结束。

- **初始基线**：分支 `master`，提交 `d4836a4`（EvoSpec `0.5.3` / 工具包 `1.2.0`）。
- **关联变更**：承接 [0026 阶段一纯文本补缝](../2027-01-02-0026-workflow-seam-hardening/change.md)，先于 [0028 阶段三审查工具](../2027-01-02-0028-review-tool/change.md)。

---

## 目标与方案摘要

复用 `internal/knowledge/` 基于 `os.OpenRoot` 的安全只读遍历底座，延续 [D-0014](../../decision.md#d-0014--cli-提供项目知识库的确定性只读体检) 边界（纯只读、确定性、不修改任何文件、不解析复杂自然语言、不引入状态机），新增 `evospec check changes`：

- 只读扫描 `evospec/changes/*/change.md`（并可选附带 `evospec/backlog.md` 存在性/条目概况与归档计数作为只读提示）；
- 按既有约定首行确定性解析：`目录/编号`、`标题`、`阶段 · 状态`、`末次修改时间`；不合首行约定则诚实标注 `unparsed`；
- 遵循既有 `check` JSON Schema 1 与退出码语义（完成返回 `success` / 退出码 `0`，参数错误 `1`，缺项目根 `2`），同时支持人类可读表格输出与 `--json`；
- 严格复用参数校验（拒绝 `--host`、`--tool`、`--dir`、`--path`、`--approve`、`--target-version`，仅接受 `--scope project` 与 `--project`）及软链越界/FIFO/非 UTF-8 安全防护。

## 拟议验收依据（草稿）

- **AC-IN-CHG-001 · 确定性只读变更态势与安全降级**：`evospec check changes` 只读列出 `evospec/changes/` 下各变更的编号/目录、标题、约定首行解析出的阶段与状态；非标准格式诚实标 `unparsed` 而不强猜语义；空目录或无 `evospec/` 优雅返回空摘要且零写入；软链越界、FIFO、空字节或非法 UTF-8 记为 `unsafe` 且不越界读取。
- **AC-IN-CHG-002 · CLI 契约兼容**：裸 `evospec check` 行为不变；`check changes` 支持 `--json` 与人类可读输出，拒绝不支持的参数并维持现有退出码约定。

---

## 实施与验证实证（2027-01-02）

- **源码实现**：新增 [internal/knowledge/changes.go](../../../internal/knowledge/changes.go) 与 [changes_test.go](../../../internal/knowledge/changes_test.go)，在 [fifo_unix_test.go](../../../internal/knowledge/fifo_unix_test.go) 新增 `TestCheckChangesFIFODoesNotBlock`；在 [cmd/evospec/knowledge.go](../../../cmd/evospec/knowledge.go)、[main.go](../../../cmd/evospec/main.go) 与 [knowledge_test.go](../../../cmd/evospec/knowledge_test.go) 接入 `evospec check changes`。同时支持现代 `阶段 · 状态` 首行与首版 `**开发阶段：X ｜ 执行状态：Y**` 历史首行，非标准格式诚实标 `unparsed`。
- **验证结果**：`go test -count=1 ./...` 6 包全绿；隔离候选二进制 `E2E-3` 验证空项目、现代/旧格式/自由文本混合项目与 `--json` 输出全部通过；本仓库实跑 `evospec check changes --project .` 精准解析全部 5 项在途变更（含 2 项历史搁置项），零文件写入。
- **限制**：候选二进制仅在 `darwin/arm64` 实跑，Windows/Linux 平台实机待推送后由双平台 CI 验证。
