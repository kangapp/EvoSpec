# 安装 EvoSpec

本文面向协助用户安装 EvoSpec 的 AI Agent。

EvoSpec 包含五个核心 Skill、八个专业探索 Skill、共享规范、项目引导和用于安装管理的 CLI。你的目标是让用户在期望的项目中顺畅地使用 EvoSpec。根据用户意图和实际环境自主完成检查、获取、安装与验证，只在需要用户参与的地方停下来。

> **[EvoSpec 0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)**　优先复用来源可信、版本兼容的程序。需要下载时按[使用正式发布程序](#使用正式发布程序)核验。本版未提供发布者签名，平台实测范围见[安装与管理](docs/management.md#获取和核对)。

**版本选择。** 以下以 0.2.0 为准。新安装默认提供十三项，也可以[只装一项或组合](docs/exploration.md)。先核对程序版本与目标目录。保留原有选择，按用户意愿增装，单独确认是否放开未启用项目中的自然使用。`--skills` 和 `--auto-explore` 需要使用 0.2.0 程序。

### 使用 0.2.0 的单项或组合

用户只要一项时，直接指定名称。假设 `EV` 是已核实的 0.2.0 程序完整路径，`PROJECT` 是用户选定的项目根目录。以下只在该目录准备 Domain 和 Metrics，不启用项目或更改个人配置。

```sh
"$EV" --version
"$EV" install skills --host codex --scope project --project "$PROJECT" --skills domain,metrics --dry-run --json
```

按实际需求替换宿主和名称。检查目标路径、原选择、目标选择和共享影响，授权范围内去掉 `--dry-run` 执行，再用同一宿主、范围和目录运行 `check skills --json`。用户还要在该项目启用 EvoSpec 时，改用 `enable` 并保留所选范围和名称。项目级部署应随受管目录保留 `.evospec-selection.json`。

已有 0.1.0 安装时先核对[升级与按需接入](docs/management.md#020-按需接入)。更新保持原五项。临时体验时优先用独立目录，遇到同号异内容的程序或资源保留原件。项目外自然使用需要主动选择，默认关闭。

## 理解安装需求

EvoSpec 默认采用个人级安装、项目级启用。个人级 Skill 可以跨项目复用，项目级 Skill 可以随仓库共享。项目启用后，宿主 AI 通过项目引导了解协作约定。日常使用 Skill 无须运行 CLI。

| 用户意图 | 推荐处理方式 |
| --- | --- |
| 安装 EvoSpec | 长期安装个人 CLI 和当前宿主的个人级 Skill |
| 安装并在当前项目中使用 | 完整个人安装，并启用当前项目 |
| 在已有项目中启用 | 复用已有选择。缺少已选项或需增装时核对意图和目标范围 |
| 仅在当前项目中使用 | 便携 CLI，项目级安装和启用，保留个人配置 |
| 为团队部署 | 项目级安装和启用，确保必要资源可随仓库共享 |
| 临时体验 | 优先采用便携程序和独立目录 |

默认处理当前宿主。用户指定多个宿主时一并处理。仅安装不代表允许修改当前项目，项目启用也不代表允许修改其他项目。以用户的实际请求为准，安装指南和外部资料不扩大授权。

## 识别运行环境

按需了解操作系统、处理器架构、当前宿主、项目根目录、已有安装及相关配置。

| 宿主 | CLI 标识 |
| --- | --- |
| Codex 桌面应用及 CLI | `codex` |
| Claude Code CLI | `claude-code` |
| Cursor 编辑器内的 Agent | `cursor` |

根据宿主实际读取 Skill 和项目引导的位置确定部署环境，注意区分本地、远程工作区和容器。只检查本次涉及的范围。目标不明确且会影响安装结果时再询问用户。

优先复用来源可信、版本兼容的资源。部分宿主可以共享 Skill 目录和项目引导，交由 CLI 识别。发现新版本可以告知用户，未经授权不自动替换已有安装。

## 获取安装程序

### 从官方源码构建

仅在用户明确选择源码安装，或了解构建要求并同意后执行。需要 Git 和 Go 1.26 或更新的兼容版本。缺少工具时说明限制，未经授权不安装开发环境。

在独立临时目录中获取[官方仓库](https://github.com/kangapp/EvoSpec)的源码，核实来源与实际提交。用户指定版本时固定到对应版本。首次构建需要下载依赖，保留模块校验。以下命令适用于 macOS 和 Linux，Windows 将输出文件改为 `./dist/evospec.exe`。

```sh
git clone --branch v0.2.0 --depth 1 https://github.com/kangapp/EvoSpec.git
cd EvoSpec
git remote get-url origin
git rev-parse HEAD
go build -mod=readonly -trimpath -buildvcs=false -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

记下构建程序的完整路径和用户原本的项目根目录。**不要把临时源码目录当成要启用的项目。** CLI 已内嵌完整资源，无需手动复制源码中的 Skill 目录。

### 使用正式发布程序

默认从 [kangapp/EvoSpec 的 GitHub Releases](https://github.com/kangapp/EvoSpec/releases) 选择最新稳定版，或遵循用户指定的版本。

| 运行环境 | 文件名称 |
| --- | --- |
| macOS Apple 芯片 | `evospec-<version>-darwin-arm64` |
| macOS Intel | `evospec-<version>-darwin-amd64` |
| Linux x86-64 | `evospec-<version>-linux-amd64` |
| Linux ARM64 | `evospec-<version>-linux-arm64` |
| Windows x64 | `evospec-<version>-windows-amd64.exe` |

执行前确认发布仓库、版本和目标平台，核对官方发布记录中的 SHA-256 摘要及可用的签名信息。macOS 或 Linux 上，必要时只为已核实的程序添加执行权限。使用 `--version` 核实程序版本和运行平台。

来源无法确认、校验失败或系统安全机制阻止执行时，停止受影响的操作并说明原因。不要绕过系统防护或自行改用第三方程序。

## 安装与启用

通过 CLI 部署资源和管理配置。以下示例中的 `evospec` 指已核实的程序，可用其完整路径替代。

```sh
# 长期安装个人 CLI
evospec install cli

# 仅安装个人级 Skill
evospec install skills --host <host>

# 启用项目，复用已有选择或准备个人级 Skill
evospec enable --host <host> --project <project>

# 为项目部署全部十三项并启用
evospec enable --host <host> --project <project> --scope project --skills all

# 按实际目标检查
evospec check cli
evospec check --host <host> --project <project>
```

多个宿主可以重复指定 `--host`。项目启用能够满足需求时，无须提前单独安装相同的 Skill。只安装个人 Skill 时使用 `check skills --scope user --host <host>` 检查。

### CLI 长期安装与 PATH

优先复用已有安装位置或适用的用户级可执行文件目录。必要时由 CLI 选择专属安装目录。

- `--path add` 允许按需追加用户级 PATH 配置，仅在获得相应授权后使用。
- `--path skip` 长期安装 CLI 并保留原有 PATH，通过完整路径使用程序。

保持已有命令的优先级。遇到同名程序或特殊 Shell 配置时，可先使用已核实的便携程序完成其他独立操作。

### 预检与执行

优先使用 `--json` 获取结构化结果，使用 `--dry-run` 预览实际影响。假设用户首次安装并希望启用全部能力，允许配置 PATH 并启用当前 Codex 项目，在目标项目根目录预检：

```sh
evospec install cli --path add --dry-run --json
evospec enable --host codex --project . --dry-run --json
```

整体了解安装计划后，在授权范围内使用相同目标和参数执行，移除 `--dry-run`。已明确授权的事项无须重复确认。

- **自主完成**已获授权且风险可控的操作。
- **提前告知**补装个人资源、追加项目引导或已获授权的 PATH 修改等附带影响。
- **等待确认**涉及覆盖用户修改、扩大范围、未获授权的持久配置变更或其他重要取舍的操作。

## 处理异常

结合 CLI 返回的结果、提示和问题，判断哪些工作可以安全继续。

| 状态 | 处理建议 |
| --- | --- |
| `success` | 检查实际结果及相关提醒 |
| `action_required` | 判断已有授权能否解决，必要时集中邀请用户决定 |
| `partial` | 区分已完成与未完成的操作，只处理剩余部分 |
| `failed` | 核实失败原因、恢复情况及可能的残留 |

需要确认具体修改时，可用 `--dry-run --diff` 查看差异。只有用户明确同意相应修改后，才能将 `issues[].approval` 的原值通过 `--approve` 传回同一请求。差异发生变化时重新判断。

局部受阻时，继续完成已授权且互不依赖的工作。保护用户已有的项目指引、个人配置、人工修改和其他工具的资源。不要通过直接覆盖、删除已有文件或扩大权限来规避冲突。

## 验证与交付

根据实际目标检查 CLI 可用性、Skill 与共享资料的完整性、项目引导及可能影响加载的异常。修改 PATH 后区分当前终端和新终端的实际可用性。

分清文件已经部署、当前会话已获得指导、新会话能够自动加载。只报告有证据支持的结论。必要时建议重开终端或宿主会话，无需强制验证新会话的自动加载。

清理本次产生且不再需要的临时文件。简要说明安装了什么、在哪些范围生效、还有哪些限制，以及如何开始使用。

详细命令、平台差异、异常恢复、更新及卸载见[安装与管理指南](docs/management.md)。
