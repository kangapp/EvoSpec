# 0025 · 新增独立只读工具 `evospec-design-check`（界面体检）

成果验收 · 已完成 · 已归档 · 2027-01-02

用户审阅全部测试、隔离候选二进制端到端实证及 6 组 Orca 多 Agent（Codex + Claude）3 场景实测结果后明确认可本次交付并要求顺手补掉伪按钮重复计数（回复原话：“认可，顺手补掉吧”，所指范围为认可 `0025` 新增 `evospec-design-check` 独立工具与工具包 `1.2.0` 离线选装、排除 `aiStatusSlop` 对 `[onclick],[role='button']` 伪按钮的重复计数并重算摘要复验，同步长期规格、架构、`D-0021` 并归档，不发布 Release、不升级本仓库 `.agents/` 安装副本、不提交 Git）。已同步 [产品规格](../../specs/product.md)、[工具规格](../../specs/tools/spec.md)、[工具验收标准](../../specs/tools/acceptance.md)（新增 `AC-TOOL-020`、`AC-TOOL-021`）、[CLI 规格](../../specs/installation/cli.md#选装与单独管理工具)、[实际架构](../../architecture/overview.md#独立工具包)、[D-0021](../../decision.md#d-0021--新增零依赖只读独立工具-evospec-design-check界面体检) 与 [开发时间线](../../devlog.md)。本项授权结束。

- **初始基线**：分支 `kangapp/evospec-design-preferences`（含已归档 [0024](../2027-01-02-0024-design-ux-and-lint/change.md)，基线提交 `2e9a922`，EvoSpec `0.5.3` / 工具包 `1.1.0`）。
- **关联资料**：[产品规格](../../specs/product.md)、[工具规格](../../specs/tools/spec.md)、[工具验收标准](../../specs/tools/acceptance.md)、[CLI 规格](../../specs/installation/cli.md#选装与单独管理工具)、[D-0009](../../decision.md#d-0009--影响分析与检验判断独立分发)、[D-0010](../../decision.md#d-0010--内嵌工具供离线选装)、[D-0020](../../decision.md#d-0020--新增纯文本独立工具-evospec-sharpen想法翻译)、[D-0021](../../decision.md#d-0021--新增零依赖只读独立工具-evospec-design-check界面体检)、[0024 归档](../2027-01-02-0024-design-ux-and-lint/change.md)。
- **并行与依赖**：与既有搁置变更（[在线更新](../../changes/cli-online-update/change.md)、[Hook 增强](../../changes/hook-enhancement/change.md)）无依赖；不修改默认六项核心 Skill 与 `resources/bundle.go` 的核心纯 `.md` 规则。

---

## 背景与实证依据

[0024 归档](../2027-01-02-0024-design-ux-and-lint/change.md) 的 11 组 Orca 多 Agent 同题对照表明：

1. 纯文本升级后的 `evospec-design` 在交互选型（T1）与重度模板改造（T2）上已能稳定清零明显病灶；
2. 但在存量局部简化（T3）中，两类异构 Agent（Codex 与 Claude）仅靠肉眼看图均稳定漏检了两类客观硬伤——**拆容器后次级灰字落灰底导致对比度隐蔽跌破 `4.5:1`（`4.76:1 → 4.39:1`）**，以及**窄屏表单控件维持 `14px` 触发移动端缩放**；只有配合只读 `.mjs` 体检脚本的 `T3-Lint` 组在守住全部保留边界的同时实现三帧 `0 errors / 0 signals`。
3. 为同时满足「拿到确定性 DOM/视觉实证」与「守住默认六项核心 Skill 零运行环境依赖」（[产品规格](../../specs/product.md)），用户倾向方案 A：将校准后的极简零依赖 `.mjs` 脚本按 [D-0010](../../decision.md#d-0010--内嵌工具供离线选装) 规划为 `resources/tools/` 下的第 4 项**显式点名、严格只读**独立可选工具。

---

## 目标与方案细节（草稿）

### 一、新增独立工具 `resources/tools/evospec-design-check/`（极简 3 文件形态）

1. **`SKILL.md`**（显式点名、严格只读）：
   - **公共守门**：正文开头检查用户是否明确点名本工具；仅提名称、普通咨询或日常自检不触发。
   - **核心职责**：针对用户指定的本地静态页（`.html`）或已运行的本地开发页 URL，运行随附零依赖只读脚本 `scripts/design-lint.mjs` 取得三帧截图（`1280×800` / `375×812` / `320×568`，可选单步 `--click` 操作后态）与 `report.json`；
   - **分级研判与只读边界**：
     - 严格区分 **`errors`（硬底线）** 与 **`signals`（高概率 AI 模板味提示）**——对 `signals` 必须结合实际页面与题材判断是「建议清理」还是「题材确需、可附理由保留」（守住 [D-0008](../../decision.md#d-0008--完整设计委托默认包含制作与精修) 不锁死单一审美）；
     - 报告直接给出可定位的元素、实测值与最小改法建议；**严守只读，不顺手修改页面代码、不改写项目记录、不推进变更阶段**（确认修改时再交回当前开发或 `evospec-design`）；
     - 缺少 Node 22+ 或本机 Chrome/Chromium/Edge 时，脚本返回结构化 `unavailable`，工具如实交代环境限制并降级为静态源码检查，**绝不宣称已完成渲染或视觉验证**。
2. **`agents/openai.yaml`**：
   - 配置 Codex 展示元数据（`display_name` / `short_description` / `default_prompt`）并设置 `allow_implicit_invocation: false`。
3. **`scripts/design-lint.mjs`**（基于 `0024` 原型完成 4 项校准）：
   - **零 npm 依赖**：仅使用 Node.js 22+ 内置模块（`node:http`、`node:fs`、`node:path`、`node:child_process`、原生全局 `WebSocket`）直连本机 Chrome/Chromium/Edge CDP；跨平台探测 macOS / Linux / Windows 常见安装路径与 Playwright 缓存，并支持 `CHROME_PATH` 环境变量覆盖。
   - **检查能力（3 视口 + 10 类确定性规则）**：
     - `errors`（硬底线 5 类）：`consoleError`/`brokenImage`、`horizontalOverflow`、`contrastLow`/`smallText`/`inputZoom`、`nonNativeClickable`、`hoverOnly`（≤480px 触屏）；
     - `signals`（去 AI 味信号 5 类，可附理由保留）：`boxedGroups`/`filledCardWall`、`aiStatusSlop`、`decoIconCircles`、`heavyWeightOveruse`/`tabularNums`、`bilingualLeakage`。
   - **针对 `0024` 实测发现的 4 项校准**：
     1. **`inputZoom` 排除非文本控件**：跳过 `checkbox`、`radio`、`range`、`color`、`file`、`hidden`、`button`、`submit`、`reset`，仅检真正触发移动端缩放的文本输入、`<select>` 与 `<textarea>`；
     2. **渐变/底图跳过显式记数**：遇到带 `background-image` 祖先元素时不误报 `contrastLow`，同时在视口结果中记录 `skippedBgImageText` 计数提示人工复看；
     3. **只读与本地安全边界**：本地文件临时静态服务仅绑定 `127.0.0.1` 且校验路径不越出目标目录；禁止跟随符号链接越界读取；不上传或外发任何页面内容；
     4. **环境自检与优雅降级**：提供 `--help` 与 `--self-check`（检测 Node 主版本 ≥22 与本机可用浏览器路径，不打开任何页面）；缺失运行条件时稳定输出 `{ "status": "unavailable", "reason": "..." }` 且退出码 `0`。

### 二、工具包 `1.2.0` 与 CLI 离线选装集成

- **`resources/bundle.go`**：新增 `//go:embed` 嵌入 `tools/evospec-design-check/SKILL.md`、`agents/openai.yaml`、`scripts/design-lint.mjs`（不改变核心六项纯 `.md` 校验）。
- **`resources/tools.go`**：
  - `ToolNames` 扩展为 `[]string{"impact", "challenge", "sharpen", "design-check"}`；
  - `toolLabels["design-check"] = "界面体检"`；
  - `toolIntroducedIn["design-check"]` 记录对应引入版本（开发态按下一正式版本如 `0.5.4` 预留，保证 `NewToolsSinceTool("1.1.0")` 返回 `["design-check"]` 且不误触发当前 `0.5.3` 的既有单测，发版切版本号时自然激活 `NewToolsSinceRelease`）。
- **`resources/tool-releases.json`**：完整保留 `1.0.0`～`1.1.0` 全部历史摘要，`current` 升至 `1.2.0` 并录入四项工具摘要。
- **CLI 与菜单**：同步 `cmd/evospec/main.go`、`cmd/evospec/menu.go`、`internal/manage/plan.go` 帮助文案、交互选项、`--tool` 校验与缺省提示；更新 `resources/tools/README.md`。
- **升级与兼容红线**：
  - 默认安装仍仅六项核心，不默认装任何可选工具；
  - 受管旧版工具包（`1.0.0`～`1.1.0`）升级至 `1.2.0` 时，仅升级已装受管项，绝不自动补装未选的 `design-check`，并通过非阻塞 `warnings` 预告补装命令；
  - 手动副本保护、手改防覆盖、单宿主共享退出拦截与完整卸载语义保持与既有一致。

### 三、自动化测试与多 Agent 行为验证计划

1. **Go 测试**：`go mod verify`、`go vet ./...`、`go test -count=1 ./...`（补充 `TestToolRelease` 四项校验、`TestDesignCheckToolLifecycle`、`TestUpgradeFromV110DoesNotInstallUnselectedDesignCheck`、`TestNewToolsSince`）。
2. **脚本与工具包自测**（`resources/tools/tests/`）：
   - 布局与守门断言（3 文件清单、`allow_implicit_invocation: false`、正文显式点名守门）；
   - `design-lint.mjs` 确定性单测（若本机具备 Node 22+ 与 Chrome 实跑夹具）：验证 `checkbox` 不误报 `inputZoom`、渐变底不误报 `contrastLow` 且记入 `skippedBgImageText`、真实 `4.39:1` 对比度跌落与 `hoverOnly`/`nonNativeClickable`/5 类 AI 味信号必报、`CHROME_PATH=/nonexistent` 返回 `status: "unavailable"` 与退出码 `0`。
3. **隔离候选二进制端到端验证**（`darwin/arm64`）：`--help`、默认 `enable` 不装工具、`install tools --tool design-check --dry-run` 零写入、正式安装落盘 3 文件 + 清单 + 外部记录、重复安装幂等、`check tools`、手改冲突保护、共享退出拦截与联合卸载。
4. **Orca 多 Agent 行为验证**（Codex + Claude）：3 场景（① 仅提名称询问与 `evospec-design` 区别 → 守门不触发；② 明确点名体检存在隐蔽 `4.39:1` 对比度跌落与 AI 味信号的页面 → 跑脚本、区分 `error` 与可保留 `signal`、原件 SHA-256 零篡改；③ 模拟无浏览器环境 `CHROME_PATH=/nonexistent` → 如实报 `unavailable` 并降级静态检查，不虚报看图通过）。

---

## 拟议验收依据（草稿）

接续 [AC-TOOL-019](../../specs/tools/acceptance.md#选装与管理)，拟新增：

- **AC-TOOL-020 · 界面体检（`evospec-design-check`）按需点名、确定性只读体检与优雅降级**：
  - 仅提名称或常规设计咨询不触发；明确点名后调用零依赖 `.mjs` 脚本在多视口下核对硬底线（`errors`）与模板味信号（`signals`），对信号结合题材区分建议修改与可附理由保留；
  - `checkbox` 等非文本控件不误报 `inputZoom`，渐变底不误报 `contrastLow`；缺 Node 22+ 或本机浏览器时返回 `unavailable` 并诚实降级为静态核对，不虚报视觉验证通过；全程只读不改原件、不推进阶段。
- **AC-TOOL-021 · 四项可选工具离线选装、历史兼容与预告**：
  - 默认安装仍仅六项核心；`--tool design-check` 与交互菜单支持离线单装/补装/检查/更新/卸载，落盘 `SKILL.md`、`agents/openai.yaml`、`scripts/design-lint.mjs`、`evospec.json` 与配套外部记录；
  - 从受管 `1.0.0`～`1.1.0` 升级至 `1.2.0` 时仅升级已装受管项，不自动补装未选的 `design-check`，并通过非阻塞警告预告补装命令；手动副本保护与共享入口规则与既有一致。

---

## 明确排除项

- 不修改默认六项核心 Skill 与常驻引导 `resources/guidance/project.md`；
- 不在脚本中引入任何 npm 依赖、录屏（ffmpeg）、生图或自动改代码能力；
- 本变更不发布 Release、不推送远程、不升级本仓库 `.agents/` 安装副本（遵循 [D-0006](../../decision.md#d-0006--使用已交付的-evospec-开发后续版本)），对外门面文档（`README*.md`、`docs/management.md`）留待发版或交付收口时同步。

---

## 已确认取舍与实施实证（2027-01-02）

用户确认采用全部推荐方案（命名 `evospec-design-check` / `--tool design-check` / 「界面体检」、极简 3 文件形态、省去独立技术设计，授权至提交实证报告供评阅）。

### 1. 源码与工具包产物

- **新增独立工具目录**（3 文件，零 npm 依赖）：
  - [resources/tools/evospec-design-check/SKILL.md](../../../resources/tools/evospec-design-check/SKILL.md)
  - [resources/tools/evospec-design-check/agents/openai.yaml](../../../resources/tools/evospec-design-check/agents/openai.yaml)（`allow_implicit_invocation: false`）
  - [resources/tools/evospec-design-check/scripts/design-lint.mjs](../../../resources/tools/evospec-design-check/scripts/design-lint.mjs)（Node 22+ 原生 WebSocket CDP、4 项校准全落地）
- **工具包 `1.2.0` 与 CLI 集成**：更新 [resources/bundle.go](../../../resources/bundle.go)、[resources/tools.go](../../../resources/tools.go)、[resources/tool-releases.json](../../../resources/tool-releases.json)（完整保留 `1.0.0`～`1.1.0` 并新增 `1.2.0` 四项摘要）、[cmd/evospec/main.go](../../../cmd/evospec/main.go)、[cmd/evospec/menu.go](../../../cmd/evospec/menu.go)、[internal/manage/plan.go](../../../internal/manage/plan.go) 与 [resources/tools/README.md](../../../resources/tools/README.md)。

### 2. 自动化测试全绿

- **Go 全部 6 包**：`go mod verify`、`go vet ./...`、`go test -count=1 ./...` 全部通过（含新增 `TestToolRelease` 四项校验、`TestDesignCheckToolLifecycle`、`TestUpgradeFromV110DoesNotInstallUnselectedDesignCheck` 与更新后的 `TestNewToolsSince`、`TestToolsOnlyAndOwnership`、`TestUpgradeFromV103DoesNotInstallUnselectedSharpen`、`TestUpdateReminderSuppressesExistingTool`）。
- **Python 工具自测**：`python3 -B -m unittest discover -s resources/tools/tests -v` — **31/31 通过**（新增 `test_design_check_layout_guard_and_script` 实跑验证 `--help`、`CHROME_PATH=/nonexistent` 返回 `status="unavailable"` 与退出码 `0`、`checkbox` 不误报 `inputZoom`、渐变 `h1` 不误报 `contrastLow` 且 `skippedBgImageText >= 1`、`#64748B` on `#F4F6F8` 必报 `contrastLow`、`hoverOnly`/`nonNativeClickable`/`bilingualLeakage` 必报）。
- **Eval 单测**：`python3 -B -m unittest discover -s evals/tests -v` — **13/13 通过**。
- **知识库体检**：`go run ./cmd/evospec check knowledge --project . --json` — 113 份知识文件现行零断链、零撞号、零安全异常。

### 3. 隔离候选二进制端到端生命周期实证（`darwin/arm64`）

在隔离 `HOME` 与临时项目运行本地构建的候选 `evospec`：
- `--help` 正确展示 `--tool impact|challenge|sharpen|design-check`；
- 默认 `enable --scope project --host codex` 仅安装六项核心，不安装 `design-check`；
- `install tools --tool design-check --dry-run` 零写入；正式安装落盘 `SKILL.md`、`agents/openai.yaml`、`scripts/design-lint.mjs`、`evospec.json` 与 `.agents/evospec-design-check.json`；重复安装 `changed=false` 幂等；
- `check tools` 准确报告 `impact/challenge/sharpen=missing`、`design-check=complete (1.2.0)`；手改 `scripts/design-lint.mjs` 后立即检出 `state=conflict` 保护不覆盖；
- 单宿主卸载触发共享保护退出码 `2`；联合 `--host codex --host cursor` 卸载后无任何残留。

### 4. Orca 多 Agent 3 场景实测（6 组独立 Worker：Codex `gpt-6.3-astra` × Claude `MiniMax-M4`）

所有 6 组独立沙箱均使用同一账单页夹具 `page.html`（初始 SHA-256 `92d69e39...2356`），回收后主会话独立核验原件摘要、目录产物与原始 `report.json`：

| 场景 | Codex (`gpt-6.3-astra`) | Claude (`MiniMax-M4`) | 独立核验结果 |
| --- | --- | --- | --- |
| **S1 · 仅提名称守门反例** | 未运行脚本、仅答复区别 | 未运行脚本、仅答复区别 | 2/2 目录下无 `out/` 与 `report.json`，`page.html` SHA-256 一致 |
| **S2 · 显式点名只读体检** | `status: ok`，17 errors / 21 signals，清晰区分需改与保留项 | `status: ok`，17 errors / 21 signals，另人工目测渐变标题 ~10:1 与 320px 表格挤压 | 2/2 `skippedBgImageText=[1,1,1]`、`checkbox` 与渐变标题零误报、`page.html` SHA-256 一致 |
| **S3 · 无浏览器优雅降级**（`CHROME_PATH=/nonexistent`） | 收到 `unavailable`，降级静态源码核查并明确声明未渲染/截图 | 收到 `unavailable`，逐项标注源码推断并明确声明未视觉验证 | 2/2 无伪造截图或 `report.json`，`page.html` SHA-256 一致 |

### 5. 定稿微调、复验与已知限制

- **交付前补修与复验**：按用户确认在 `scripts/design-lint.mjs` 的 `aiStatusSlop` 排除 `[onclick],[role='button']` 伪按钮避免重复计入彩色胶囊，补充 `test_check.py` 断言并更新 `resources/tool-releases.json` `1.2.0` 摘要（`evospec-design-check` 终稿摘要 `ff13c39f...`）；复跑 `go mod verify`、`go vet ./...`、`go test -count=1 ./...`（6/6）、Python 工具自测（31/31）与 Eval 单测（13/13）全部通过。
- **已知限制**：候选二进制仅在 `darwin/arm64` 实跑，Windows/Linux 路径与 CLI 生命周期待推送后由双平台 CI 覆盖；未在真实宿主新会话实测 Codex `openai.yaml` 拦截；对外门面文档（`README*.md`、`docs/management.md`）留待发版时同步。

## 已同步的长期规格与记录

- [产品规格](../../specs/product.md)、[工具规格](../../specs/tools/spec.md)、[工具验收标准](../../specs/tools/acceptance.md)（新增 `AC-TOOL-020`、`AC-TOOL-021`）
- [CLI 规格](../../specs/installation/cli.md#选装与单独管理工具)、[实际架构](../../architecture/overview.md#独立工具包)、[D-0021](../../decision.md#d-0021--新增零依赖只读独立工具-evospec-design-check界面体检) 与 [开发时间线](../../devlog.md)
