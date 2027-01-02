# EvoSpec 安装与管理

[返回快速开始](../README.md) · [实际架构](../evospec/architecture/overview.md) · [首版归档](../evospec/archive/2026-12-26-v0.1/change.md)

## 获取和核对

从 [EvoSpec 0.5.4 发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4)取得对应平台的单文件程序和 `SHA256SUMS`，核实来源与摘要后可离线使用。程序内置六项核心 Skill、项目引导和五项[可选工具](#可选工具)。也可自行下载[独立工具包 v1.3.0](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.3.0)。下表列出本版发布前的验证范围。

| 发布文件 | 已取得的证据 | 仍需验证 |
| --- | --- | --- |
| `evospec-0.5.4-darwin-arm64` | Apple 芯片 Mac 本地运行、安装、十代升级、跨版新工具提示、工具升级、知识体检、变更态势总览、Hook 提醒和退出，只有临时签名 | 正式签名、公证、浏览器下载后首次启动 |
| `evospec-0.5.4-darwin-amd64` | Apple 芯片 Mac 上经转译验证项目启用、检查、更新、知识体检、变更态势总览、Hook 提醒和退出 | Intel Mac 真机、签名、公证与下载分发 |
| `evospec-0.5.4-linux-amd64` | GitHub `ubuntu-latest` CI 验证全量测试、知识体检与变更态势总览 | 原生 AMD64 发行版、实际 Shell 和宿主 |
| `evospec-0.5.4-linux-arm64` | 交叉编译与摘要校验通过（沿用既有 Linux ARM64 容器生命周期验证基线） | 用户发行版和宿主 |
| `evospec-0.5.4-windows-amd64.exe` | GitHub `windows-latest` Runner 实机通过全部 Go 6 包与 Python 32 项单测、`install.ps1` 语法校验及离线完整 CLI 生命周期冒烟（含 `check changes`） | 个人 Windows 真机、下载信誉、Path 交互和真实宿主加载 |

从可信来源取得程序后，先比对该版本及平台的发布记录、签名情况和 SHA-256。在下载目录运行下面的命令，将结果与同一发布页的 `SHA256SUMS` 中对应文件逐字核对（也可运行 `sh scripts/install.sh --version v0.5.4` 或 PowerShell `scripts/install.ps1 --version v0.5.4` 自动下载并校验便携程序，避免未传版本时受 Latest 变动影响）。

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

`SHA256SUMS` 便于检查构建后文件是否变化，不能单独证明发布者身份。当前构建没有正式发布者签名。macOS 本地运行与下载后首次启动应分开验证，见 [Apple 的测试说明](https://developer.apple.com/forums/thread/130560)。遇到系统阻止或无法核实来源时先停止，不关闭系统防护。来源及内容确认后，macOS 或 Linux 上缺执行权限时才对**选中的文件**使用 `chmod u+x`。

以下命令中，`evospec` 可替换为已核实的文件完整路径，例如 `./evospec-0.5.4-darwin-arm64`。先用 `--version` 核对版本、系统和架构。便携运行不自动自安装。

## 第一次安装

本页使用 0.5.4 的安装菜单和项目索引。请先用 `--version` 核对手里的程序。

在项目根目录直接运行程序，选择 **安装与启用**。菜单会介绍探索共创、规格演化、变更管理、体验设计、成果验收、一致性审查这六个 Skill，AI 之后会按任务选用。预览中按 `t` 可另选工具，也可跳过，以后从「8 可选工具」补装。

- **个人级**适合跨项目复用。安装个人管理程序和 Skill。需要配置 PATH 时可以选择跳过，保留程序完整路径。
- **项目级**将 Skill 和随附资料放进项目，便于团队共享。使用便携管理程序，不修改个人配置。
- **同时启用**会在适用的项目指引中追加索引，并写入 `evospec/guidance.md`。选择暂不启用时，只完成所选范围的安装。已有资源可以复用，也可以只接入引导。

核对预览中的项目和路径。输入 `y` 执行，`d` 查看差异，`b` 调整，或取消。启用或升级后建议在项目根目录新开会话。保留旧会话时，请 AI 先重读当前的 `evospec/guidance.md`。

## 接入一个项目

先确定工作目录。默认识别当前 Git 项目根，非 Git 项目首次接入或根不明确时传 `--project <目录>`。不需要把程序放进项目。可以在交互终端直接运行 `evospec`，按提示选择并预览。

```sh
evospec enable --project ./demo --host codex --dry-run
evospec enable --project ./demo --host codex
evospec check --project ./demo --host codex
```

- 只为当前用户补齐缺少的 Skill 时，个人资源可供多个项目发现。只有接入了项目引导的项目才默认采用 EvoSpec。
- 选择 `enable guidance` 只接入项目引导。它可独立处理普通任务，专项能力仍需按需补装。
- 团队希望在项目中自带全部能力时，用 `enable --project ./demo --host codex --host claude-code --scope project`。即使已有个人副本，仍会准备项目副本。核实实际生成的引导、Skill、清单和参考资料都能纳入版本控制。不要共享个人配置、CLI 程序或个人自安装记录。
- 对每个需要的宿主重复传入 `--host`。安装和启用没有明确目标时，程序只在有唯一会话线索时自动选择。`--project` 只定位根目录，不单独授权项目写入。

### 哪些入口有证据

| 宿主 | 个人和项目 Skill 位置 | 项目引导与限制 |
| --- | --- | --- |
| `codex` | 个人主目录或项目根下的 `.agents/skills/`。另诊断 Codex 配置目录与工作目录链上的候选 | 检查 `AGENTS.override.md`、`AGENTS.md` 和可识别的备用文件。CLI 已观察启动输入及逐项选择，桌面新会话已验证从品牌请求到读取共创 Skill 的一次实际选择 |
| `claude-code` | 个人或项目的 `.claude/skills/`。个人配置覆盖需核实 | 使用[支持 AGENTS.md 的版本](https://code.claude.com/docs/en/memory#agents-md)（2.1.277 起，本机补测 2.1.358），不新建 rules。已有 `CLAUDE.md`、`.claude/CLAUDE.md` 或 `CLAUDE.local.md` 时，默认可能忽略共享入口。可在 `/config` 将 Project instructions 设为 `claude-md-and-agents-md`，或针对根 `CLAUDE.md` 在明确审批（`--approve import-agents=<digest>`）后由 0.5.0+ CLI 追加可对称撤回的受管 `@AGENTS.md` 导入块。建议从项目根目录启动 |
| `cursor` | 可复用同范围的 `.agents/skills/`、`.claude/skills/` 或已有的 `.cursor/skills/`，全新单独安装默认用 `.agents/skills/` | 首选根 `AGENTS.md`。若 Codex 使用覆盖或备用文件等，必要时用 `.cursor/rules/evospec.mdc` 常驻规则。已在本机编辑器内观察到个人与项目候选、规则和显式选用 |
| `agents`（0.5.0+ 显式预设） | 用户或项目的 `.agents/skills/` | 固定使用根 `AGENTS.md`，不读取 Codex 覆盖或备用文件。面向开放目录约定，不替代各宿主的新会话自动加载实测 |

**检查结果的含义。** 项目已表达启用意愿，某个宿主仍可能缺引导。文件齐全时也需区分候选、实际选中和上下文内的完整正文。CLI 的会话证据为 `unknown`。必要时在指定宿主、目录中另开会话，在补读前观察宿主提供的真实加载信息。仅凭 AI 的一句自述无法证明自动加载。

没有 CLI 时，可请 AI 在当前权限内检查适用项目引导的实际内容、Skill 的名称、路径、可读版本和引用。索引只记录管理格式、文件归属、分隔和摘要，项目采用的发布版本随正文维护。单独计算可见正文会误报修改，缺少完整校验依据时标为未核实。先只读，说明依据与缺口。项目意愿明确、来源可信、无实质冲突且允许补读时，才补读正确版本。文件修复和启用另需授权。

## 按对象管理

| 操作 | 默认范围 | 可选对象 |
| --- | --- | --- |
| `install` | 个人 Skill 和资料，项目不启用 | `skills`、`tools` 或 `cli` |
| `enable` | 指定项目，复用已有资源，必要时补装个人版 | `guidance` 只写引导 |
| `check` | 检查相关位置和风险，只读 | `skills`、`tools`、`guidance`、`cli`、`knowledge`、`changes`（后两项为直接命令专属） |
| `update` | 用当前程序更新已有个人安装，提示当前项目可选项 | `skills`、`tools`、`guidance`、`cli` |
| `disable` | 停用本项目受管理引导，保留资源 | `guidance` |
| `uninstall` | 移除可确认的个人资源，最后移除自安装 CLI | `skills`、`tools` 或 `cli` |

`--scope user` 指定个人资源，`--scope project` 指定项目资源。`enable` 无论资源范围如何都会接入项目引导。显式 `cli` 只支持个人，`guidance` 只支持项目。指定宿主只处理宿主资源，不处理 CLI。`check` 和省略对象的 `update` 可以重复指定两个范围。`update --scope project` 仅处理该项目已有的资源与引导。从 0.4.0 起，`uninstall --scope project` 同时移除项目核心和受管工具。只卸核心请用 `uninstall skills --scope project`。

### 长期安装、PATH 与更新

```sh
evospec install cli --dry-run
evospec install cli --path skip
evospec check cli
```

`--path skip` 保留现有 PATH，可继续使用显示的完整路径。需要时明确选择 `--path add`，也可用 `--dir <目录>` 指定安全的个人目录。程序优先复用已有自安装和用户所有的可执行目录，避免覆盖未知同名程序。缺少合适位置时采用以下专属目录。

| 系统 | 程序目录 | 归属记录 |
| --- | --- | --- |
| macOS | `~/Library/Application Support/EvoSpec/bin/` | 上一级的 `install.json` |
| Linux | `$XDG_DATA_HOME/evospec/bin/`，默认 `~/.local/share/evospec/bin/` | `$XDG_CONFIG_HOME/evospec/install.json`，默认 `~/.config/evospec/install.json` |
| Windows | `%LOCALAPPDATA%\EvoSpec\bin\` | 上一级的 `install.json` |

zsh 使用适用的 `.zshrc`，交互式 Bash 使用 `.bashrc`。自定义启动链、登录 Shell 或其他 Shell 建议先跳过，核实后手动配置。Windows 的候选实现只处理当前用户的 Path。原进程的环境不会被改写。重新打开终端后，用 `command -v evospec` 或 PowerShell 的 `Get-Command evospec -All` 检查实际位置，再核实版本。

<a name="从-041-升级"></a>
<a name="从-012042-升级"></a>
<a name="从-012050-升级"></a>
<a name="从-012051-升级"></a>
<a name="从-012052-升级"></a>

### 从 0.1.2–0.5.3 升级

从[发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4)取得 0.5.4，放在既有安装目录之外，按[获取和核对](#获取和核对)验证。CLI 不在线自更新。进入目标项目根目录，用 **0.5.4 程序的完整路径**运行 `check`，查看个人和项目的安装位置与版本。不要直接调用 PATH 中的旧程序。

0.5.4 内嵌自 `0.1.2` 起全部十代正式前序基线表（`0.1.2`、`0.2.0`、`0.3.0`、`0.4.0`、`0.4.1`、`0.4.2`、`0.5.0`、`0.5.1`、`0.5.2`、`0.5.3`），支持离线一步配套直升（从正式 `0.1.2` 升级会自动预告并补齐第六项 `evospec-design`），已选装的受管工具（`1.0.0`～`1.2.0`）升级至 `1.3.0`；若跨版引入了旧版未携带的新可选工具且目标范围尚未安装，更新预览会给出非阻塞提示与补装命令，但不会自动安装或接管手动副本。原版缺项需单独确认恢复。若存在手改、未收录旧稿、来源不明或混用多版，先保留现场。

**项目引导与关联 Skill 需要一起升级。** 即使 `AGENTS.md` 索引不变，完整正文 `evospec/guidance.md` 也会更新；若正文缺失、损坏或未知，单侧 Skill 更新会被拦截。根据使用范围选择一行，先预览，核实涉及的文件后再执行。

| 使用情况 | 预览 | 确认后执行 |
| --- | --- | --- |
| 仅更新个人环境，保留项目原状 | `update --dry-run` | `update` |
| 项目使用项目级 Skill，关联资源都在项目中 | `update --scope project --dry-run` | `update --scope project` |
| 项目使用个人 Skill，或两级都已安装，且同意更新两个范围 | `update --scope user --scope project --dry-run` | `update --scope user --scope project` |

个人 Skill 可能被多个项目复用。联合更新只处理当前项目和个人环境，其他项目的引导保持原样。其他已启用的项目请逐个更新，切换项目时在对应根目录运行 `check` 核对版本。仅下载新程序或运行 `install` 不会升级已有安装。

若只选了一侧，`DEPENDENCY_BLOCKED` 提示哪些资源需要配套处理。保留原件，核对范围后再预览。默认更新可能只完成独立的个人 CLI 并返回 `partial`。不要根据 CLI 版本推断项目已升级。人工修改可加 `--dry-run --diff` 查看，按[实际提示](#根据结果处理问题)处理。

完成后用目标程序运行 `check`，核对引导和 Skill 的版本及警告，再新开会话。若要继续原会话，请 AI 从磁盘重新完整读取 `evospec/guidance.md`。普通用户无需另行下载维护者留存的资源清单。

### 更早版本

0.5.4 已支持从 `0.1.2`～`0.5.3` 任一正式版离线一步配套直升。更早版本（`0.1.0`、`0.1.1`）仍按顺序先分步迁移至 `0.1.2`，再直接升至 `0.5.4`：

- 0.1.0 先按[正式 0.1.1 的说明](https://github.com/kangapp/EvoSpec/blob/v0.1.1/docs/management.md#从-010-升级)迁移旧内联引导和 Claude Code 旧规则。
- 0.1.1 按[正式 0.1.2 的说明](https://github.com/kangapp/EvoSpec/blob/v0.1.2/docs/management.md#从-011-升级)更新项目引导和关联 Skill，随后按[本版说明](#从-012053-升级)一步升级至 0.5.4。

### 从 0.2.0 升级

使用 0.5.4 时，正式 0.2.0 可直接按[从 0.1.2–0.5.3 升级](#从-012053-升级)一步离线配套直升（若使用旧版 0.4.x 程序，仍需按对应旧版说明先升 0.3.0 再逐版迁移）。

### 根据结果处理问题

| 情况 | 建议 |
| --- | --- |
| `CONTENT_UNKNOWN`、`VERSION_CONFLICT`、`VERSION_NEWER` | 保留原件，用已验证的原程序检查，核对发布来源和版本。不要手改版本、清单或标记来绕过检查 |
| `SKILLS_INCOMPLETE` | 查看缺少的名称。若是主动移除可保留。其余内容完整时，确认具体缺项后可将整组统一到目标版本 |
| `DEPENDENCY_BLOCKED` | 核对关联的引导、Skill 或管理入口。需要配套更新时先按[实际范围](#从-012053-升级)重新预览。已保留可信原版便携程序且确实只需换 CLI 时，可单独预览 `update cli --dry-run` 并按提示决定 |
| `GUIDANCE_BUDGET` 或 `GUIDANCE_SHADOWED` | 核实实际入口、配置、工作目录和预算。用户决定是否精简原文或调整宿主配置。保留原文，不另建覆盖文件 |
| `GUIDANCE_MODIFIED` | 用相同操作加 `--dry-run --diff` 核实受管区块。可保留定制，也可由用户选择替换或移除这一处。建议长期约定放在区块外 |
| `GUIDANCE_AMBIGUOUS`、`OWNERSHIP_UNKNOWN`、`FORMAT_UNSUPPORTED` | 核对原件、清单、配置或可信发行物。边界损坏、链接、来源不明或额外文件不能强制覆盖 |
| `SHARED_ENTRY` | 只移除所选宿主会影响另一宿主。保留原件，或在决定一起处理后按提示列出所有共享方 |
| `GUIDANCE_DUPLICATE` 或 `GUIDANCE_IMPORT_RISK` | 现有导入可能重复或失效。核实实际工作目录和规则来源，再决定沿用哪个入口 |
| `WRITE_FAILED`、`VERIFY_FAILED` | 留意具体位置和恢复材料。解除权限、文件占用或并发冲突后先检查再重试，不能把有残留的操作当作完成 |

## 停用、卸载和恢复

```sh
evospec disable --project ./demo
evospec uninstall --scope project --project ./demo --dry-run
evospec uninstall skills --scope project --project ./demo
evospec uninstall skills --scope user --host codex --host cursor
evospec uninstall cli
```

按需选择其中一条。项目完整卸载示例仅预览，核实范围后去掉 `--dry-run` 执行。撤销项目引导和移除项目资源是两次独立操作。个人完整退出可用 `evospec uninstall`。个人资源清理受阻时优先保留管理程序。公共目录、有其他用途或人工改过的配置会保留。Windows 上若正在运行的程序无法移除，退出后用经验证的同版便携文件执行 `uninstall cli`。

**共享入口按实际路径保护。** 例如只选 `--host codex`，移除共享的 `AGENTS.md` 索引也会影响 Claude Code 和 Cursor，因此先保留。确认停用整个项目时用 `evospec disable --project ./demo`。最后一个入口停用时一并移除可核实的受管正文，项目知识保留。相同原则适用于卸载共享 Skill。没有宿主登记，即使只用过一个宿主也可能需要明确范围。省略宿主表示按操作处理选定范围内全部相关入口。

停用后旧会话仍可能带有之前的引导。请明确告诉 AI 已停用，或另开会话。所有管理操作都保留 `evospec/` 内的项目资料。

重新启用、换宿主或压缩上下文后，先从 `evospec/changes/<编号>-<英文短名>/change.md` 核实当前阶段、已授权的范围和待决事项。项目引导依然可见时，最早的讨论也可能已离开上下文。

## 可选工具

**从 0.4.0 起内嵌可选工具（0.5.4 内嵌影响分析、检验判断、想法翻译、界面体检和变更复核五项）。** 可以随 `install` 或 `enable` 附加 `--tool impact`、`--tool challenge`、`--tool sharpen`、`--tool design-check` 或 `--tool review`，也可单独安装。0.3.0 及更早版本可用[独立包或免安装方式](../resources/tools/README.md)。

- 安装预览直接确认仍只装六项核心。按 `t` 可选影响分析、检验判断、想法翻译、界面体检、变更复核或多项组合。回车保留选择，`0` 撤销本次新增选择，`q` 取消。仅启用引导或仅安装 CLI 时没有选装步骤。
- 选「8 可选工具」可查看、补装、更新或移除。只装工具不会添加核心、引导、个人 CLI 或 PATH 配置。复用核心且需要新增工具时，明确工具放在个人目录还是项目里。
- 五项随附工具在 0.5.4 中来自独立包 1.3.0，离线安装，不执行脚本。新开会话后可明确点名，例如「用 evospec-review 对当前改动做一次只读红队复核」。`impact`/`challenge` 增强用法需 Python 3，`design-check` 实测脚本零 npm 依赖、需 Node.js 22+ 与本机 Chrome/Chromium/Edge（缺环境自动降级为静态核查），`sharpen` 与 `review` 为纯文本工具无需脚本，见[工具说明](../resources/tools/README.md)。

在临时 Git 项目中任选相应命令，核实预览后去掉 `--dry-run` 执行。安装和移除单项需要名称，可重复指定。检查和更新可省略名称。未安装或已移除的工具不会被更新补回。

```sh
evospec enable --scope project --host codex --tool impact --dry-run
evospec install tools --scope project --host codex --tool review --dry-run
evospec check tools --scope project --json
evospec update tools --scope project --tool impact --dry-run
evospec uninstall tools --scope project --tool review --dry-run
```

**从 0.3.0 或更早版本升级前先核对卸载脚本。** 0.4.0 起，`uninstall --scope project` 会同时移除项目核心和受管工具。只卸核心请改为 `uninstall skills --scope project`。两者保留项目引导、项目知识、手动工具和个人安装。个人完整卸载 `uninstall` 最后才移除自安装 CLI，有受阻的受管工具时保留 CLI。显式限定宿主不移除个人 CLI。共享目录须覆盖所有相关宿主，例如 `--host codex --host cursor`。单独 `disable`、`uninstall cli` 均保留工具。

**团队提交要保留两处文件。** 以 Codex 项目为例，提交完整的 `.agents/skills/evospec-impact/`（含 `evospec.json`）与 `.agents/evospec-impact.json`。完整复制会延续管理关系。只想手动分发时用独立 ZIP 中的原件。遇到单侧缺失、内容变动或较新版本，先核对版本库、安装来源和工具版本。不要手动伪造记录或删除副本来消除提示。

JSON 仍为 schema 1。工具行使用 `object=tools`，按 `tool`、`scope`、`host` 和 `path` 定位。`record_path` 是配套记录位置。`version` 表示可读到的版本，`bundled_version` 表示程序随附版本。`ownership` 分为 `cli`、`manual`、`none`、`unknown`。检查成功不保证文件完整或宿主已加载。缺少工具名或安装范围时查看 `TOOL_REQUIRED` 或 `TOOL_SCOPE_REQUIRED`。若手动目录占位，`TOOL_UNMANAGED` 提示保留原件。出现 `partial` 时按各行 `outcome` 和 `issues` 核对独立完成项。

## 给宿主 AI 与脚本

按用户的明确意图选择最小操作。`--json`、`--non-interactive`、没有交互终端及 `--dry-run` 都不会读取回答。JSON 模式只向标准输出写一份文档。预览和检查始终 `changed=false`。在有补装等相关影响时，用完全相同的目标先预览并向用户说明。

```sh
evospec update --scope project --project ./demo --dry-run --diff --json
```

查看 `results` 的实际对象、路径及结果，`issues` 的问题与选择，`warnings` 的提示，`observations` 的证据边界。`--diff` 可能包含受管区块里的人工内容，只在需要时显示。若用户已明确同意具体差异，才把对应 `issues[].approval` 的原值用 `--approve` 传给同一请求，并去掉 `--dry-run`。多项分别传入。出现 `APPROVAL_STALE` 重新核对变化部分。摘要无法代替用户同意。

| 退出码 | `status` | 下一步 |
| --- | --- | --- |
| 0 | `success` | 请求完成。检查成功仍须看实际部署结论 |
| 1 | `failed` | 核实参数、写入或复核失败原因和残留 |
| 2 | `action_required` | 缺少选择、授权或可安全操作的条件 |
| 3 | `partial` | 区分已满足和未完成的独立项，只重试需要处理的部分 |

写入失败后，`outcome=restored` 表示该组文件已恢复，操作仍未完成。`outcome=unverified` 表示可能有残留或未核实的变化，请先看问题中的具体位置。

程序只改写可确认归属的目标。不要通过重装、删除用户文件或修改全局设置来规避冲突。

### 轻量 Hook 自助提醒（0.5.0+）

若希望在宿主启动会话或上下文压缩后由外部 Hook 自动提醒读取项目引导，可按宿主自身配置自行挂载纯只读命令（CLI 不自动修改任何宿主 Hook 配置文件）：

```sh
evospec hook reminder
evospec hook reminder --project ./demo --json
```

未启用 EvoSpec 或未传 `--project` 且不在独立项目根内时，纯文本模式标准输出与标准错误均为 0 字节且退出 `0`；已有效启用时仅输出 1 行含版本、`evospec/guidance.md` 路径与最多 5 个非搁置在途变更目录名的精简提醒；引导损坏或异常时输出固定核实提示且退出 `0`（不阻断宿主启动）。
