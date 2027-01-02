# EvoSpec 环境管理与 CLI 手册

本手册覆盖 EvoSpec 安装之后的全部维护工作：发给 AI 的快捷维护指令、平台核验与手动下载、CLI 命令参考、离线升级、停用卸载、可选工具管理、只读巡检命令以及异常排查。

---

## 让 AI 帮你维护（直接复制发送）

在目标项目中打开你的 AI 工具，按需要复制下面对应的一段发送即可。

### 只读检查

```text
请只读检查当前 AI 工具和当前项目的 EvoSpec，不安装、不修复。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
先保留补读前的加载证据，再核对个人与项目的 CLI、引导、Skill 位置、版本和警告。
分别说明文件是否齐全、当前会话能否使用、新会话是否有自动加载证据。未知就标明。
```

从项目根目录新开会话，在额外读取前观察宿主提供的完整指引和实际选用的 Skill。文件存在、手动补读和 AI 自述均不能证明自动加载。Claude Code 需使用支持 `AGENTS.md` 的版本，已有 `CLAUDE.md` 时注意入口遮蔽。

### 离线更新

```text
请先识别个人环境与当前项目的 EvoSpec 版本和安装范围，按管理指南离线更新。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
正式 0.1.2～0.5.3 均可一步直升 0.5.4，更早版本（0.1.0、0.1.1）按文档分步。逐步核实官方来源和 SHA-256，
用旧安装目录外的新版程序完整路径检查、预览和更新，配套处理引导与关联 Skill。
列出共享影响，保留手改并展示差异，等我确认范围再执行。每步复查版本和警告，
说明未完成项，提醒我另开会话。不要动其他项目或手动副本。
```

CLI 不在线自更新。个人资源可能供多个项目复用，其他项目的引导需分别核对。从受支持旧版升级时，已选装的受管工具升至 `1.3.0`；跨版新增的可选工具会在更新预览给出非阻塞提示与补装命令，但默认不自动安装。看到 CLI 升到新版后，仍须核对引导和六项核心。

### 仅停用当前项目

```text
请只停用当前项目的 EvoSpec 自动引导，保留 Skill、工具、个人配置和项目知识。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
预览将撤下的受管引导和共享入口涉及的宿主，等我确认再操作。
完成后只读复查，说明保留了什么，提醒我新开会话。
```

旧会话可能仍保留原指引。请在新会话中确认该项目不再自动采用；已安装的 Skill 仍可按需点名。

### 卸载指定资源

```text
请按管理指南帮我卸载 EvoSpec。先区分个人级和当前项目级，列出共享影响。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
项目完整卸载包含受管工具，只卸核心要保留工具。分开预览，等我选定并确认。
仅移除确认范围内的受管资源，保留项目引导、项目知识、手改和手动副本。
不改其他项目。完成后只读复查移除项和保留项，提醒我新开会话。
```

卸载后项目引导仍在；如需撤下引导，请另执行「仅停用当前项目」。个人完整卸载最后才移除自安装 CLI，可用同版便携程序复查。所有操作均完整保留 `evospec/` 项目知识。

---

## 获取和核对

从 [EvoSpec 0.5.4 发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4)获取对应平台的单文件程序和 `SHA256SUMS`，核实来源与摘要后可离线使用。程序内置六项核心 Skill、项目引导和五项可选只读工具；也可单独下载 [独立工具包 v1.3.0](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.3.0)。下表列出本版发布前的实测与验证范围：

| 发布文件 | 已取得的证据 | 仍需验证 |
| --- | --- | --- |
| `evospec-0.5.4-darwin-arm64` | Apple 芯片 Mac 本地运行、安装、十代升级、跨版新工具提示、工具升级、知识体检、变更态势总览、Hook 提醒和退出，只有临时签名 | 正式签名、公证、浏览器下载后首次启动 |
| `evospec-0.5.4-darwin-amd64` | Apple 芯片 Mac 上经转译验证项目启用、检查、更新、知识体检、变更态势总览、Hook 提醒和退出 | Intel Mac 真机、签名、公证与下载分发 |
| `evospec-0.5.4-linux-amd64` | GitHub `ubuntu-latest` CI 验证全量测试、知识体检与变更态势总览 | 原生 AMD64 发行版、实际 Shell 和宿主 |
| `evospec-0.5.4-linux-arm64` | 交叉编译与摘要校验通过（沿用既有 Linux ARM64 容器生命周期验证基线） | 用户发行版和宿主 |
| `evospec-0.5.4-windows-amd64.exe` | GitHub `windows-latest` Runner 实机通过全部 Go 6 包与 Python 32 项单测、`install.ps1` 语法校验及离线完整 CLI 生命周期冒烟（含 `check changes`） | 个人 Windows 真机、下载信誉、Path 交互和真实宿主加载 |

取得程序后，先比对发布记录、签名状态和 `SHA256SUMS`（也可运行 `sh scripts/install.sh --version v0.5.4` 或 PowerShell `scripts/install.ps1 --version v0.5.4` 自动下载并校验便携程序）：

```sh
# macOS
shasum -a 256 evospec-0.5.4-darwin-arm64
# Linux
sha256sum evospec-0.5.4-linux-amd64
```

```powershell
Get-FileHash .\evospec-0.5.4-windows-amd64.exe -Algorithm SHA256
Get-AuthenticodeSignature .\evospec-0.5.4-windows-amd64.exe
```

`SHA256SUMS` 只能核对文件构建后是否被修改，不能单独证明发布者身份。当前构建暂无正式发布者签名；遇到系统拦截或无法核实来源时请停止，不关闭系统防护。确认无误后，macOS 或 Linux 缺执行权限时仅对选定文件运行 `chmod u+x`。

下文命令中的 `evospec` 可替换为已核实程序的完整路径（如 `./evospec-0.5.4-darwin-arm64`）。先用 `--version` 核对版本、系统和架构；便携运行不会自动自安装。

---

## 手动安装与项目接入

### 交互菜单快速开始

在项目根目录直接运行 `evospec` 进入交互菜单，选择 **安装与启用**。预览中按 `t` 可另选装只读工具，也可跳过日后从「8 可选工具」补装。

- **个人级**：安装个人管理程序和 Skill，跨项目复用；配置 PATH 可选跳过，保留完整路径调用。
- **项目级**：把 Skill 和随附资料放进仓库，便于团队共享，使用便携程序且不改个人配置。
- **同时启用**：在项目入口追加索引并写入 `evospec/guidance.md`；暂不启用则仅完成资源安装。

核对预览后输入 `y` 执行、`d` 看差异、`b` 调整或取消。启用或升级后建议在项目根目录新开会话；继续旧会话时请让 AI 从磁盘重读 `evospec/guidance.md`。

### 命令行接入项目

默认识别当前 Git 项目根，非 Git 项目或根目录不明确时传 `--project <目录>`：

```sh
evospec enable --project ./demo --host codex --dry-run
evospec enable --project ./demo --host codex
evospec check --project ./demo --host codex
```

- 个人资源可供多个项目发现，但只有接入项目引导的仓库才会默认采用 EvoSpec。
- `enable guidance` 仅写入项目引导，可支撑普通任务，专项能力按需补装。
- 团队希望在仓库自带完整副本时，用 `enable --project ./demo --host codex --host claude-code --scope project`；把生成的引导、Skill、清单与参考资料纳入 Git，不要提交个人配置或 CLI 程序。
- 多个宿主重复传入 `--host`；`--project` 只定位根目录，不单独授权项目写入。

### 哪些入口有证据

| 宿主 | 个人和项目 Skill 位置 | 项目引导与限制 |
| --- | --- | --- |
| `codex` | 个人主目录或项目根下的 `.agents/skills/`；另诊断 Codex 配置目录与工作目录链上的候选 | 检查 `AGENTS.override.md`、`AGENTS.md` 和可识别的备用文件。CLI 已观察启动输入及逐项选择，桌面新会话已验证从品牌请求到读取共创 Skill 的实际选择 |
| `claude-code` | 个人或项目的 `.claude/skills/`；个人配置覆盖需核实 | 使用支持 `AGENTS.md` 的版本（2.1.277 起，本机补测 2.1.358），不新建 rules。已有 `CLAUDE.md`、`.claude/CLAUDE.md` 或 `CLAUDE.local.md` 时默认可能遮蔽共享入口：可在 `/config` 将 Project instructions 设为 `claude-md-and-agents-md`，或在明确审批（`--approve import-agents=<digest>`）后由 0.5.0+ CLI 在根 `CLAUDE.md` 追加可对称撤回的 `@AGENTS.md` 导入块。建议从项目根目录启动 |
| `cursor` | 可复用同范围的 `.agents/skills/`、`.claude/skills/` 或已有的 `.cursor/skills/`，全新单独安装默认用 `.agents/skills/` | 首选根 `AGENTS.md`；若 Codex 使用覆盖或备用文件等，必要时使用 `.cursor/rules/evospec.mdc` 常驻规则。已在本机编辑器内观察到个人与项目候选、规则和显式选用 |
| `agents`（0.5.0+ 显式预设） | 用户或项目的 `.agents/skills/` | 固定使用根 `AGENTS.md`，不读取 Codex 覆盖或备用文件。面向开放目录约定，不替代各宿主的新会话自动加载实测 |

**核对加载证据。** 文件齐全时仍需区分候选、实际选中和上下文内的完整正文；CLI 报告的会话证据为 `unknown`。确认自动加载需在目标宿主与项目根目录新开会话，在手动补读前观察实际载入的正文与选用记录，不能仅凭 AI 自述判断。

---

## 按对象管理

| 操作 | 默认范围 | 可选对象 |
| --- | --- | --- |
| `install` | 个人 Skill 和资料，项目不启用 | `skills`、`tools` 或 `cli` |
| `enable` | 指定项目，复用已有资源，必要时补装个人版 | `guidance` 只写引导 |
| `check` | 检查相关位置和风险，只读 | `skills`、`tools`、`guidance`、`cli`、`knowledge`、`changes`（后两项为直接命令专属） |
| `update` | 用当前程序更新已有个人安装，提示当前项目可选项 | `skills`、`tools`、`guidance`、`cli` |
| `disable` | 停用本项目受管理引导，保留资源 | `guidance` |
| `uninstall` | 移除可确认的个人资源，最后移除自安装 CLI | `skills`、`tools` 或 `cli` |

`--scope user` 指定个人资源，`--scope project` 指定项目资源。`enable` 无论范围如何都会接入项目引导；显式 `cli` 仅支持个人，`guidance` 仅支持项目；指定宿主只处理宿主资源不处理 CLI。`check` 和省略对象的 `update` 可同时传入两个范围。从 0.4.0 起，`uninstall --scope project` 会同时移除项目核心和受管工具，只卸核心请用 `uninstall skills --scope project`。

### 长期安装、PATH 与更新

```sh
evospec install cli --dry-run
evospec install cli --path skip
evospec check cli
```

`--path skip` 保留现有 PATH，继续用完整路径调用；需要加入 PATH 时显式传 `--path add`，也可用 `--dir <目录>` 指定安全的个人目录。程序优先复用已有自安装和用户所有的可执行目录，缺少合适位置时使用以下专属目录：

| 系统 | 程序目录 | 归属记录 |
| --- | --- | --- |
| macOS | `~/Library/Application Support/EvoSpec/bin/` | 上一级的 `install.json` |
| Linux | `$XDG_DATA_HOME/evospec/bin/`，默认 `~/.local/share/evospec/bin/` | `$XDG_CONFIG_HOME/evospec/install.json`，默认 `~/.config/evospec/install.json` |
| Windows | `%LOCALAPPDATA%\EvoSpec\bin\` | 上一级的 `install.json` |

zsh 写入适用的 `.zshrc`，交互式 Bash 写入 `.bashrc`；自定义启动链或其他 Shell 建议先跳过后手动配置。修改后请新开终端，用 `command -v evospec` 或 PowerShell `Get-Command evospec -All` 核对实际路径与版本。

---

## 离线升级

<a name="从-041-升级"></a>
<a name="从-012042-升级"></a>
<a name="从-012050-升级"></a>
<a name="从-012051-升级"></a>
<a name="从-012052-升级"></a>

### 从 0.1.2–0.5.3 升级

下载并核验 `0.5.4` 程序，放在既有安装目录之外。进入目标项目根目录，用 **0.5.4 程序的完整路径**运行 `check` 查看个人和项目的安装位置与版本，不要调用 PATH 中的旧程序。

`0.5.4` 内嵌自 `0.1.2` 起全部十代正式基线表（`0.1.2`～`0.5.3`），支持离线一步配套直升（从 `0.1.2` 升级会自动预告并补齐 `evospec-design`）；已选装的受管工具（`1.0.0`～`1.2.0`）同步升至 `1.3.0`，跨版新增的未装可选工具仅在预览给出非阻塞提示与补装命令，不会自动安装或接管手动副本。未收录旧稿、来源不明或存在手改时先保留现场。

**项目引导与关联 Skill 需一起升级。** 即使 `AGENTS.md` 索引不变，完整正文 `evospec/guidance.md` 也会更新；若正文缺失、损坏或未知，单侧 Skill 更新会被拦截。先预览核对涉及文件，再去掉 `--dry-run` 执行：

| 使用情况 | 预览 | 确认后执行 |
| --- | --- | --- |
| 仅更新个人环境，保留项目原状 | `update --dry-run` | `update` |
| 项目使用项目级 Skill，关联资源都在项目中 | `update --scope project --dry-run` | `update --scope project` |
| 项目使用个人 Skill，或两级都已安装且同意联合更新 | `update --scope user --scope project --dry-run` | `update --scope user --scope project` |

联合更新只处理当前项目和个人环境，其他已启用项目的引导需逐个更新。若只选了一侧，`DEPENDENCY_BLOCKED` 会提示需配套处理的资源；默认更新可能仅完成个人 CLI 并返回 `partial`。人工修改可加 `--dry-run --diff` 查看。完成后用新版程序运行 `check` 复核版本和警告，再新开会话（继续原会话请让 AI 从磁盘重读 `evospec/guidance.md`）。

### 更早版本

`0.1.0` 与 `0.1.1` 需先按顺序迁移至 `0.1.2`，再按上节一步直升 `0.5.4`：

- `0.1.0`：按 [正式 0.1.1 的升级说明](https://github.com/kangapp/EvoSpec/blob/v0.1.1/docs/management.md#从-010-升级) 迁移旧内联引导和 Claude Code 旧规则。
- `0.1.1`：按 [正式 0.1.2 的升级说明](https://github.com/kangapp/EvoSpec/blob/v0.1.2/docs/management.md#从-011-升级) 更新项目引导和关联 Skill，再直升 `0.5.4`。

### 从 0.2.0 升级

使用 `0.5.4` 时，正式 `0.2.0` 已纳入十代基线表，可直接按「从 0.1.2–0.5.3 升级」一步离线配套直升（若仍使用旧版 `0.4.x` 程序，才需先升 `0.3.0` 再逐版迁移）。

---

## 停用、卸载和恢复

```sh
evospec disable --project ./demo
evospec uninstall --scope project --project ./demo --dry-run
evospec uninstall skills --scope project --project ./demo
evospec uninstall skills --scope user --host codex --host cursor
evospec uninstall cli
```

按需选一条执行（项目完整卸载示例仅预览，核实后去掉 `--dry-run`）。撤销项目引导和移除项目资源是两次独立操作；个人完整退出用 `evospec uninstall`，清理受阻时优先保留 CLI。公共目录、其他用途或手改配置会保留。Windows 上若运行中的程序无法自我移除，退出后用同版便携文件运行 `uninstall cli`。

**共享入口按实际路径保护。** 例如只传 `--host codex` 时，移除共享的 `AGENTS.md` 会影响 Claude Code 和 Cursor，因此会被保留；确认停用整个项目请用 `evospec disable --project ./demo`，最后一个入口撤下时会一并移除可核实的受管正文。卸载共享 Skill 同理，省略宿主表示处理该范围内全部相关入口。

停用后旧会话可能仍保留原指引，请另开会话或明确告知 AI 已停用。所有管理操作都会保留 `evospec/` 内的项目知识。重新启用、换宿主或压缩上下文后，先从对应 `evospec/changes/<变更>/change.md` 核实当前阶段、有效授权与下一步。

---

## 可选工具

`0.5.4` 内嵌工具包 `1.3.0` 的五项严格只读工具：`impact`（影响分析）、`challenge`（检验判断）、`sharpen`（想法翻译）、`design-check`（界面体检）和 `review`（变更复核）。默认不装，离线选装，装好后仅在明确点名时触发：

- 交互菜单中按 `t` 选装，或选「8 可选工具」单独管理；命令行可在 `install` / `enable` 后附加一个或多个 `--tool <name>`，或用 `install tools` 单独安装。
- `sharpen` 与 `review` 为纯文本零依赖；`impact` / `challenge` 的增强脚本需 Python 3；`design-check` 多视口实测零 npm 依赖，需 Node.js 22+ 与本机 Chrome/Chromium/Edge（缺环境自动降级静态核查）。

```sh
evospec enable --scope project --host codex --tool impact --dry-run
evospec install tools --scope project --host codex --tool review --dry-run
evospec check tools --scope project --json
evospec update tools --scope project --tool impact --dry-run
evospec uninstall tools --scope project --tool review --dry-run
```

**注意两件事**：
- **卸载范围**：从 `0.4.0` 起，`uninstall --scope project` 会同时移除项目核心和受管工具；只想卸核心请用 `uninstall skills --scope project`。两者均保留项目引导、项目知识、手动副本和个人安装。
- **团队提交**：项目级选装需一并提交工具目录与配套记录（例如 Codex 项目的 `.agents/skills/evospec-impact/` 与 `.agents/evospec-impact.json`），以维持受管关系。手动放置的目录由用户自维护，CLI 不会接管或删除。

JSON 输出沿用 schema 1，工具行使用 `object=tools`，包含 `tool`、`scope`、`host`、`path`、`record_path`、`version`、`bundled_version` 与 `ownership`（`cli` / `manual` / `none` / `unknown`）。

---

## 只读巡检与 Hook 提醒

以下三个直接命令均为纯只读确定性本地运行，**不调用模型、不修改 `evospec/` 或任何宿主配置**：

### 知识库只读体检（`check knowledge`）

扫描 `evospec/` 内的相对链接与 GFM 锚点可达性、全局 AC 与 `D-xxxx` 编号撞号（兼容分卷目录 `evospec/devlog/` 与 `evospec/decisions/`）、归档时间线覆盖以及软链/FIFO 安全：

```sh
evospec check knowledge --project .
evospec check knowledge --project . --json
```

### 在途变更态势总览（`check changes`）

确定性读取 `evospec/changes/*/change.md` 的阶段与执行状态，一屏汇总全部在途变更（自由手写非标准首行诚实标为 `unparsed`）：

```sh
evospec check changes --project .
evospec check changes --project . --json
```

### 轻量 Hook 自助提醒（`hook reminder`）

如需在宿主开启新会话或压缩上下文后自动提醒读取项目引导，可按宿主自身机制挂载下面命令（CLI 不自动改写任何宿主 Hook 配置）：

```sh
evospec hook reminder
evospec hook reminder --project ./demo --json
```

未启用 EvoSpec 或不在有效项目根内时，纯文本模式标准输出与错误均为 0 字节且退出 `0`；已启用时输出 1 行包含版本、`evospec/guidance.md` 路径与最多 5 个非搁置在途变更名的精简提醒；引导异常时输出固定核实提示并退出 `0`（不阻断宿主启动）。

---

## 给宿主 AI 与脚本

按明确意图选择最小操作。`--json`、`--non-interactive`、无交互终端和 `--dry-run` 均不读取用户输入；JSON 模式仅向 stdout 输出一份文档，预览与检查始终 `changed=false`：

```sh
evospec update --scope project --project ./demo --dry-run --diff --json
```

核对 `results`（对象、路径与结果）、`issues`（问题与可选项）、`warnings`（非阻塞提示）和 `observations`（证据边界）。仅在用户明确同意具体差异后，将对应 `issues[].approval` 原值通过 `--approve` 传回同一请求并去掉 `--dry-run`；出现 `APPROVAL_STALE` 须重新核对。

| 退出码 | `status` | 下一步 |
| --- | --- | --- |
| 0 | `success` | 请求完成；检查成功仍须核对实际部署结论 |
| 1 | `failed` | 核实参数、写入或复核失败原因与残留 |
| 2 | `action_required` | 缺少选择、授权或安全操作前提 |
| 3 | `partial` | 区分已完成与未完成项，只重试剩余部分 |

写入失败后，`outcome=restored` 表示该组已回滚但操作未完成，`outcome=unverified` 表示可能存在残留或未核实变化。程序只改写可确认归属的目标，绝不通过强删用户文件来规避冲突。

### 根据结果处理问题

| 情况 | 建议 |
| --- | --- |
| `CONTENT_UNKNOWN`、`VERSION_CONFLICT`、`VERSION_NEWER` | 保留原件，用已验证的原程序检查，核对发布来源和版本；不要手改版本、清单或标记绕过检查 |
| `SKILLS_INCOMPLETE` | 查看缺失项：若是主动移除可保留；其余完整时，确认缺项后可将整组统一到目标版本 |
| `DEPENDENCY_BLOCKED` | 核对关联的引导、Skill 或管理入口，按实际范围重新预览配套更新；确需仅换 CLI 且保留可信便携程序时可单独预览 `update cli --dry-run` |
| `GUIDANCE_BUDGET` 或 `GUIDANCE_SHADOWED` | 核实实际入口、配置、工作目录和预算，由用户决定精简原文或调整宿主配置，不另建覆盖文件 |
| `GUIDANCE_MODIFIED` | 用相同操作加 `--dry-run --diff` 核实受管区块，可保留定制或由用户选择替换/移除；长期约定建议放区块外 |
| `GUIDANCE_AMBIGUOUS`、`OWNERSHIP_UNKNOWN`、`FORMAT_UNSUPPORTED` | 核对原件、清单、配置或可信发行物；边界损坏、软链、来源不明或额外文件不可强制覆盖 |
| `SHARED_ENTRY` | 只移除部分宿主会影响另一宿主；保留原件，或在决定一起处理后列出全部共享方 |
| `GUIDANCE_DUPLICATE` 或 `GUIDANCE_IMPORT_RISK` | 现有导入可能重复或失效，核实工作目录与规则来源后再决定沿用哪个入口 |
| `WRITE_FAILED`、`VERIFY_FAILED` | 核对具体位置与恢复信息，解除权限、占用或并发冲突后先检查再重试，不把有残留当成完成 |

---

## 相关文档

- [产品总览与快速上手](../README.md)
- [AI 安装执行手册](../INSTALL.md)
- [选装只读工具详细手册](../resources/tools/README.md)
- [实际架构](../evospec/architecture/overview.md)
