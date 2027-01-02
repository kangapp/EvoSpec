# 0028 · 阶段三：按需只读工具 `evospec-review`（变更红队复核与测试真实性审计）

成果验收 · 已完成 · 已归档 · 2027-01-02

用户审阅三阶段完整验收报告后明确认可交付并授权提交 Git（回复原话：“全部认可，一并提交到git”，所指范围为认可 `0026`、`0027`、`0028` 三期全部成果、同步长期规格/架构/决策与归档，并一并提交至本地 Git；不发布 Release、不推送远程、不修改本仓库 `.agents/` 安装副本）。已同步 [产品规格](../../specs/product.md)、[工具规格](../../specs/tools/spec.md)、[工具验收标准](../../specs/tools/acceptance.md)（新增 `AC-TOOL-022`、`AC-TOOL-023`）、[CLI 规格](../../specs/installation/cli.md#选装与单独管理工具)、[实际架构](../../architecture/overview.md#独立工具包)、[D-0023](../../decision.md#d-0023--新增纯文本独立只读工具-evospec-review变更复核) 与 [开发时间线](../../devlog.md)。本项授权结束。

- **初始基线**：分支 `master`，提交 `d4836a4`（EvoSpec `0.5.3` / 工具包 `1.2.0`）。
- **关联变更**：承接 [0026 阶段一](../2027-01-02-0026-workflow-seam-hardening/change.md) 与 [0027 阶段二](../2027-01-02-0027-cli-check-changes/change.md)。

---

## 目标与方案摘要

1. **先对照实证，后落地工具包**：构建包含“隐蔽违背 `decision.md` 旧决定 + 假绿灯重 mock 测试 + 隐蔽安全/兼容缺陷”的真实感代码评审夹具，通过 Orca 编排 Codex 与 Claude 对比「阶段一纯文本通用审查」与「加载 `evospec-review` 草案」，核对是否具有稳定的增量检出优势。
2. **极简 2 文件纯文本形态**（`resources/tools/evospec-review/`）：
   - `SKILL.md`（显式点名守门 + 严格只读 + 三维红队核查：历史红线与违约 / 测试真实性与反假绿灯 / 工程高危边界 + 分级输出 `阻断交付` / `需人确认取舍` / `可保留说明`）；
   - `agents/openai.yaml`（关闭隐式调用 `allow_implicit_invocation: false`）。
3. **工具包 `1.3.0` 与 CLI 离线选装**：
   - 更新 `resources/bundle.go`、`resources/tools.go`、`resources/tool-releases.json`（保留 `1.0.0`～`1.2.0` 并新增 `1.3.0` 五项摘要）、`cmd/evospec/{main,menu}.go`、`internal/manage/plan.go`、`resources/tools/README.md`；
   - 默认安装仍保持六项核心，旧版受管工具包（`1.0.0`～`1.2.0`）升级至 `1.3.0` 仅更新已装受管项，绝不自动补装未选的 `review`，并通过非阻塞警告预告补装命令。

## 拟议验收依据（草稿）

- **AC-TOOL-022 · 变更红队复核与测试真实性审计（`evospec-review`）**：仅在明确点名时触发，仅提名称或日常开发自检不触发；严格只读不修改被测代码与 `evospec/`；能对照 `decision.md`/`specs/`/`AC` 与 `git diff` 分级识别违约扩围、假绿灯测试与工程高危边界，列出可核对的文件/行号证据。
- **AC-TOOL-023 · 五项可选工具离线选装与历史兼容**：默认安装仍仅六项核心；`--tool review` 与交互菜单支持离线单装/检查/更新/卸载；旧版受管工具包（`1.0.0`～`1.2.0`）升级至 `1.3.0` 不自动补装未选的 `review` 并通过非阻塞警告预告补装命令。

---

## 实施与验证实证（2027-01-02）

### 1. Orca 多 Agent 6 组同题对照与守门实证（Run `run_40831409ee41`）
在含 4 类隐蔽埋雷（违背 `D-0004` 漏脱敏与回写源状态、路径穿越与静默吞异常、削弱原测试断言、mock `Path.write_text` 绕过真实落盘）的隔离 Git 仓库中对照：
- **主对照（`r-base-*` vs `r-review-*`，Codex `gpt-6.3-astra` & Claude `MiniMax-M4`）**：
  - 全部 4 组均查出基础 4 处实现缺陷 + 2 处假绿灯测试，且主会话独立复验 4/4 文件 SHA-256 零篡改、零未跟踪副产物；
  - **`evospec-review` 实验组展现出 3 项稳定增量**：① 分级拆出「需人确认取舍（Decision Needed）」层（`r-review-claude` 额外揪出 `token_preview` 属于超出 0005 范围的契约变更；`r-review-codex` 显式区分状态流转须先替代 `D-0004`）；② `r-review-codex` 主动以 `git show HEAD:test_vault.py | python3 -B -` 回打当前代码实证原断言退出码 `1`，并额外检出软链逃逸风险；③ 输出结构统一且零副产物自证。
- **守门反例（`r-guard-codex` & `r-guard-claude`）**：仅询问与 `audit`/`impact` 区别时，2/2 未触发扫描、未跑测试、原件 SHA-256 零变动。

### 2. 工具包 `1.3.0` 落地与全量校验
- 新增 [resources/tools/evospec-review/SKILL.md](../../../resources/tools/evospec-review/SKILL.md) 与 [agents/openai.yaml](../../../resources/tools/evospec-review/agents/openai.yaml)（`allow_implicit_invocation: false`）；
- 同步 [bundle.go](../../../resources/bundle.go)、[tools.go](../../../resources/tools.go)、[tool-releases.json](../../../resources/tool-releases.json)（`1.3.0`，`evospec-review` 摘要 `97b49256...`）、[main.go](../../../cmd/evospec/main.go)、[menu.go](../../../cmd/evospec/menu.go)、[plan.go](../../../internal/manage/plan.go)、[resources/tools/README.md](../../../resources/tools/README.md) 及 4 份测试文件；
- `go mod verify`、`go vet ./...`、`go test -count=1 ./...`（6/6 全绿，含 `TestUpgradeFromV120DoesNotInstallUnselectedReview`）、Python 工具自测 32/32、Eval 单测 13/13 全部通过；
- 隔离候选二进制（`darwin/arm64`）端到端验证 `help`、默认 `enable` 不装 `review`、`--dry-run` 零写入、安装落盘、重复安装幂等、`check tools` 五项报告、手改 `conflict` 保护、单宿主卸载退出码 `2` 与联合卸载零残留全部通过。
- **限制**：候选二进制仅在 `darwin/arm64` 实跑；未在真实宿主新会话实测 Codex `openai.yaml` 拦截；对外门面文档（`README*.md`、`docs/management.md`）留待发版或归档时同步。
