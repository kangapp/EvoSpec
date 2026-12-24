# EvoSpec 安装与管理

[首次使用](getting-started.md) · [返回首页](../README.md) · [常见问题](faq.md) · [实际架构](../evospec/architecture/overview.md) · [交付与验证记录](../evospec/devlog.md)

本页适用于 0.2.0。新装默认提供五个核心 Skill 与八个专业探索 Skill。升级保留原选择，旧版参数和验证记录见 [0.1.0 管理指南](https://github.com/kangapp/EvoSpec/blob/v0.1.0/docs/management.md)。

**按需要查找**

- 初次安装或换电脑，先[获取并核对程序](#获取和核对)，再[接入项目](#接入一个项目)。
- 已安装却找不到 Skill，核对[工具实际读到了什么](#确认宿主看到了什么)和[各工具的安装位置](#哪些入口有证据)。
- 调整现有安装时，可以[升级已有版本](#长期安装path-与更新)、[增装几项能力](#020-按需接入)或[关闭项目外的自然使用](#只关闭已装项的自然使用)。
- 看到错误代码时[按检查结果处理](#根据结果处理问题)。准备退出时先区分[停用与卸载](#停用卸载和恢复)。

## 0.2.0 按需接入

[从一个独立 Skill 开始试用](exploration.md)。先用程序完整路径运行 `--version`。0.1.0 没有以下选择参数。

- 安装、启用时可用 `--skills all`、`core`、`exploration` 或逗号组合的正式名和简称。第一次省略选择会准备全部 13 项，已有安装则保留原选择。再次指定只增装。启用时若要调整团队已有选择，明确指定 `--scope project`。仅接入引导仍用 `enable guidance`。
- `--auto-explore on|off` 只改变所选专业项的使用条件。省略时保留，新增默认关闭。安装和启用可同时指定名称。`update skills` 只按原名单整组更新，附加此选项会对该位置全部已选专业项生效。菜单在明确选定专业项后提供同一选择。个人和项目候选可能重叠，请结合宿主的实际发现情况核实。
- 从正式 0.1.0 升级时，先预览个人更新，明确范围后用 0.2.0 程序执行，旧五项保持原范围。团队决定是否另行更新项目。要添加八项，可在版本统一后用 `install skills --skills exploration` 指定宿主和范围。旧引导可继续使用，新能力可点名。同号候选的内容可能不同。看到 `VERSION_CONFLICT` 时保留原安装，核对来源和摘要，在独立目录核对目标版本。早期同号程序若与正式首版不符，也不能直接按正式版升级。
- 每个部署位置的 `.evospec-selection.json` 记录所选项与放开的范围，项目级安装时与受管子目录一同保留。`check skills --json` 中的 `selection.skills` 和 `selection.auto_explore` 表示该位置的选择。缺失与冲突另看 `state` 和 `summary`。有调整的预览还提供 `target_selection`。项目的启用状态和会话发现证据仍然单独判断。
- `uninstall skills --skills domain,metrics` 仅卸载所选项。全部移除后同步清理受管选择记录。`disable` 只撤项目引导，保留另行选择的自然使用范围。缺项或内容冲突时先检查原件，关闭设置无需顺便恢复或增装其他项。

### 只关闭已装项的自然使用

假设 Codex 的 Domain 安装在当前项目，项目根目录为 `.`，`EV` 指向已核实的 0.2.0 程序。先查原位置的选择。确认 `evospec-domain` 在 `selection.auto_explore` 中，且该位置的 `state` 是 `complete`，再预览第二条。

```sh
"$EV" check skills --host codex --scope project --project . --json
"$EV" install skills --host codex --scope project --project . --skills domain --auto-explore off --dry-run
```

路径相同、没有增装、共享影响符合预期后，移除 `--dry-run` 执行，重跑第一条核实。个人安装改用 `--scope user`。同一目录可能也被 Cursor 发现，另一目录的同名副本需要分别检查。若旧会话仍沿用原设置，另开会话确认。未选定任何项的新位置会按安装规则准备资源，不能省略核对。

### 确认宿主看到了什么

在 0.2.0 隔离测试中，Codex CLI 和 Claude Code CLI 的普通输入包含 13 项描述。Codex 桌面内置引擎能列出 13 项，普通输入只观察到名称和路径。三者逐项点名后都带入了相应正文。若 Claude Code 只读取项目配置，个人项可能不可见。项目外自然使用仍依赖宿主发现和选择，必要时直接点名。本轮未在 Cursor 编辑器内确认 13 项的实际选用。

## 获取和核对

从 [EvoSpec 0.2.0 发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)取得对应平台的单文件程序和 `SHA256SUMS`，核实来源与摘要后可离线使用。程序包含全部资源。本版不含发布者签名。以下记录按实际验证环境区分。

| 发布文件 | 已取得的证据 | 仍需验证 |
| --- | --- | --- |
| `evospec-0.2.0-darwin-arm64` | Apple 芯片 Mac 本地运行与自安装，只有临时签名 | 正式签名、公证、浏览器下载后的系统检查 |
| `evospec-0.2.0-darwin-amd64` | Apple 芯片 Mac 经转译运行、安装与退出 | Intel Mac 真机、签名、公证与下载分发 |
| `evospec-0.2.0-linux-amd64` | ARM64 Linux 容器跨架构运行、安装与退出 | 原生 AMD64 发行版、实际 Shell 和宿主 |
| `evospec-0.2.0-linux-arm64` | ARM64 Linux 容器运行、安装与退出 | 用户发行版和宿主 |
| `evospec-0.2.0-windows-amd64.exe` | 编译与静态检查 | Windows 真机、下载信誉、Path、占用和退出 |

从可信来源取得程序后，先比对该版本及平台的发布记录、签名情况和 SHA-256。在下载目录运行下面的命令，将结果与同一发布页的 `SHA256SUMS` 中对应文件逐字核对。

```sh
# macOS
shasum -a 256 evospec-0.2.0-darwin-arm64
# Linux
sha256sum evospec-0.2.0-linux-amd64
```

```powershell
Get-FileHash .\evospec-0.2.0-windows-amd64.exe -Algorithm SHA256
Get-AuthenticodeSignature .\evospec-0.2.0-windows-amd64.exe
```

`SHA256SUMS` 便于检查构建后文件是否变化，不能单独证明发布者身份。当前构建没有正式发布者签名。macOS 本地运行与下载后首次启动应分开验证，见 [Apple 的测试说明](https://developer.apple.com/forums/thread/130560)。遇到系统阻止或无法核实来源时先停止，不关闭系统防护。来源及内容确认后，macOS 或 Linux 上缺执行权限时才对**选中的文件**使用 `chmod u+x`。

以下命令中，`evospec` 可替换为已核实的文件完整路径，例如 `./evospec-0.2.0-darwin-arm64`。先用 `--version` 核对版本、系统和架构。便携运行不自动自安装。

## 接入一个项目

先确定工作目录。默认识别当前 Git 项目根，非 Git 项目首次接入或根不明确时传 `--project <目录>`。不需要把程序放进项目。可以在交互终端直接运行 `evospec`，按提示选择并预览。

```sh
evospec enable --project ./demo --host codex --dry-run
evospec enable --project ./demo --host codex
evospec check --project ./demo --host codex
```

- 可复用项目或个人已有选择。新装默认准备十三项。默认只在已启用项目按需使用，明确点名或已放开的专业项另按相应范围判断。
- 选择 `enable guidance` 只接入项目引导。它可独立处理普通任务，专项能力仍需按需补装。
- 团队希望在项目中自带全部能力时，用 `enable --project ./demo --host codex --host claude-code --scope project --skills all`。即使已有个人副本，仍会准备项目副本。核实实际生成的引导、Skill、清单、`.evospec-selection.json` 和参考资料都能纳入版本控制。不要共享个人配置、CLI 程序或个人自安装记录。
- 对每个需要的宿主重复传入 `--host`。安装和启用没有明确目标时，程序只在有唯一会话线索时自动选择。`--project` 只定位根目录，不单独授权项目写入。

### 哪些入口有证据

| 宿主 | 个人和项目 Skill 位置 | 项目引导与限制 |
| --- | --- | --- |
| `codex` | 个人主目录或项目根下的 `.agents/skills/`。另诊断 Codex 配置目录与工作目录链上的候选 | 检查 `AGENTS.override.md`、`AGENTS.md` 和可识别的备用文件。CLI 已观察启动输入及逐项选择，本版桌面证据限内置引擎 |
| `claude-code` | 个人或项目的 `.claude/skills/`。个人配置覆盖需核实 | 优先复用可靠入口。必要时创建 `.claude/rules/evospec.md`。Claude Code CLI 已测。根 `CLAUDE.md` 导入 `@AGENTS.md` 时，从子目录启动可能缺少正文 |
| `cursor` | 可复用同范围的 `.agents/skills/`、`.claude/skills/` 或已有的 `.cursor/skills/`，全新单独安装默认用 `.agents/skills/` | 首选根 `AGENTS.md`。若 Codex 使用覆盖或备用文件等，必要时用 `.cursor/rules/evospec.mdc` 常驻规则。首版曾在本机编辑器内观察到个人与项目候选、规则和显式选用，本版只验证 CLI 管理 |

**检查结果的含义。** 项目已表达启用意愿，某个宿主仍可能缺引导。文件齐全时也需区分候选、实际选中和上下文内的完整正文。CLI 的会话证据为 `unknown`。必要时在指定宿主、目录中另开会话，在补读前观察宿主提供的真实加载信息。仅凭 AI 的一句自述无法证明自动加载。

没有 CLI 时，可请 AI 在当前权限内检查适用项目引导的实际内容、Skill 的名称、路径、可读版本和引用。管理区块的摘要还包含格式、版本、文件来源与分隔信息。单独计算可见正文会误报修改，缺少完整校验依据时标为未核实。先只读，说明依据与缺口。项目意愿明确、来源可信、无实质冲突且允许补读时，才补读正确版本。文件修复和启用另需授权。

## 按对象管理

| 操作 | 默认范围 | 可选对象 |
| --- | --- | --- |
| `install` | 个人 Skill 和资料，项目不启用 | `skills` 或 `cli` |
| `enable` | 指定项目，复用已有资源，必要时补装个人版 | `guidance` 只写引导 |
| `check` | 检查相关位置和风险，只读 | `skills`、`guidance`、`cli` |
| `update` | 用当前程序更新已有个人安装，提示当前项目可选项 | `skills`、`guidance`、`cli` |
| `disable` | 停用本项目受管理引导，保留资源 | `guidance` |
| `uninstall` | 移除可确认的个人资源，最后移除自安装 CLI | `skills` 或 `cli` |

`--scope user` 指定个人资源，`--scope project` 指定项目资源。`enable` 无论资源范围如何都会接入项目引导。显式 `cli` 只支持个人，`guidance` 只支持项目。指定宿主只处理宿主资源，不处理 CLI。`check` 和省略对象的 `update` 可以重复指定两个范围。`update --scope project` 仅处理该项目已有的资源与引导。`uninstall --scope project` 只处理该项目的 Skill。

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

zsh 使用适用的 `.zshrc`，交互式 Bash 使用 `.bashrc`。自定义启动链、登录 Shell 或其他 Shell 建议先跳过，核实后手动配置。Windows 只处理当前用户的 Path，本版尚未在 Windows 上运行验证。原进程的环境不会被改写。重新打开终端后，用 `command -v evospec` 或 PowerShell 的 `Get-Command evospec -All` 检查实际位置，再核实版本。

**没有在线自更新。** 先在已有安装目录之外取得并核实目标版本。用目标文件的完整路径执行 `update --dry-run`，确认影响后执行 `update`。`--target-version 0.2.0` 可限制所用的本地程序版本。安装不会隐式替换不同版本的程序。程序只自动处理能核实原始内容和归属的版本，不能只靠清单上的版本号认定安全。个人更新不替团队升级。

**可直接升级的来源。** 在 Apple 芯片 Mac 上已用 [0.1.0 正式发布程序](https://github.com/kangapp/EvoSpec/releases/tag/v0.1.0) 验证升级。个人与项目可分别更新，原五项保持不变，升级后可增装八项探索。不同日期构建的同号候选可能不相同，不能直接互换。正式版本的支持范围以发布说明为准。维护者留存的 `evospec-<版本>-resources.json` 已纳入构建清单，普通用户只需运行核实过的目标程序。

**举例。** 个人安装先运行 `update --dry-run`。若只看到团队项目可选更新，保留项目即可。团队决定一起更新项目资源与引导时，再运行 `update --scope project --dry-run --diff`。两个范围都明确授权且需共同生效时，可选 `update --scope user --scope project`，也可在菜单选默认组合与个人和项目。先核对预览，再用相同选择执行。

### 根据结果处理问题

| 情况 | 建议 |
| --- | --- |
| `CONTENT_UNKNOWN`、`VERSION_CONFLICT`、`VERSION_NEWER` | 保留原件，用已验证的原程序检查，核对发布来源和版本。不要手改版本、清单或标记来绕过检查 |
| `SKILLS_INCOMPLETE` | 查看缺少的名称。若是主动移除可保留。其余内容完整时，确认具体缺项后可将整组统一到目标版本 |
| `SELECTION_CONFLICT`（0.2.0） | 选择记录缺失、损坏或与实物不符。先保留原件，核对同一安装位置的备份和来源。不要重写摘要或直接删除整个目录 |
| `DEPENDENCY_BLOCKED` | 先核对关联的引导、Skill 或管理入口。保留原程序，优先取得支持旧内容的版本。已保留可信原版便携程序且确实只需换 CLI 时，可单独预览 `update cli --dry-run` 并按提示决定 |
| `GUIDANCE_BUDGET` 或 `GUIDANCE_SHADOWED` | 核实实际入口、配置、工作目录和预算。用户决定是否精简原文或调整宿主配置。保留原文，不另建覆盖文件 |
| `GUIDANCE_MODIFIED` | 用相同操作加 `--dry-run --diff` 核实受管区块。可保留定制，也可由用户选择替换或移除这一处。建议长期约定放在区块外 |
| `GUIDANCE_AMBIGUOUS`、`OWNERSHIP_UNKNOWN`、`FORMAT_UNSUPPORTED` | 核对原件、清单、配置或可信发行物。边界损坏、链接、来源不明或额外文件不能强制覆盖 |
| `SHARED_ENTRY` | 只移除所选宿主会影响另一宿主。保留原件，或在决定一起处理后按提示列出所有共享方 |
| `GUIDANCE_DUPLICATE` 或 `GUIDANCE_IMPORT_RISK` | 现有导入可能重复或失效。核实实际工作目录和规则来源，再决定沿用哪个入口 |
| `WRITE_FAILED`、`VERIFY_FAILED` | 留意具体位置和恢复材料。解除权限、文件占用或并发冲突后先检查再重试，不能把有残留的操作当作完成 |

## 停用、卸载和恢复

```sh
evospec disable --project ./demo
evospec uninstall skills --scope project --project ./demo
evospec uninstall skills --scope user --host codex --host cursor
evospec uninstall cli
```

按需选择其中一条。撤销项目引导和移除项目资源是两次独立操作。个人完整退出可用 `evospec uninstall`。个人资源清理受阻时优先保留管理程序。公共目录、有其他用途或人工改过的配置会保留。Windows 上若正在运行的程序无法移除，退出后用经验证的同版便携文件执行 `uninstall cli`。

**共享入口按实际路径保护。** 例如只选 `--host codex`，移除共享的 `AGENTS.md` 会让 Cursor 也失去引导，因此先保留。确认两边都要停用时用 `evospec disable --project ./demo --host codex --host cursor`。若 Claude Code 也导入了该文件，按提示一并列出。相同原则适用于卸载共享 Skill。没有宿主登记，即使只用过一个宿主也可能需要明确范围。省略宿主表示按操作处理选定范围内全部相关入口。

停用后旧会话仍可能带有之前的引导。请明确告诉 AI 已停用，或另开会话。所有管理操作都保留 `evospec/` 内的项目资料。

重新启用、换宿主或压缩上下文后，先从 `evospec/changes/<编号>-<英文短名>/change.md` 核实当前阶段、已授权的范围和待决事项。项目引导依然可见时，最早的讨论也可能已离开上下文。

## 给宿主 AI 与脚本

按用户的明确意图选择最小操作。`--json`、`--non-interactive`、没有交互终端及 `--dry-run` 都不会读取回答。JSON 模式只向标准输出写一份文档。预览和检查始终 `changed=false`。在有补装等相关影响时，用完全相同的目标先预览并向用户说明。

```sh
evospec update guidance --host codex --project ./demo --dry-run --diff --json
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
