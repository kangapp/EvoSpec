# 安装 EvoSpec

本文面向协助用户安装 EvoSpec 的 AI Agent。

EvoSpec 包含一组核心 Skill、共享规范、项目引导和用于安装管理的 CLI。你的目标是让用户在期望的项目中顺畅地使用 EvoSpec。根据用户意图和实际环境自主完成检查、获取、安装与验证，只在需要用户参与的地方停下来。

> **[EvoSpec 0.5.4](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4)**　优先复用来源可信、版本兼容的程序。需要下载时按[使用正式发布程序](#使用正式发布程序)核验。本版未提供发布者签名，平台实测范围见[安装与管理](docs/management.md#获取和核对)。

## 理解安装需求

首次安装时，先用一句话说明 EvoSpec 可以帮用户从想法走到交付，并在下一次开发中沿用已有共识。说清当前 AI 工具和目标项目，避免直接展示一长串命令。

按实际版本介绍整组能力。0.5.4 延续六项核心能力并支持知识库只读体检（`check knowledge`）、在途变更态势总览（`check changes`）与轻量只读提醒（`hook reminder`）。AI 按需选用六项核心，用户无需逐个勾选。程序另内嵌工具包 1.3.0（含影响分析、检验判断、想法翻译、界面体检、变更复核），允许离线选装。

**按需选装。** 普通安装不选工具，也不用增加必答步骤。明确要求顺便安装独立工具时，在 `enable` 或 `install` 后分别附加 `--tool impact`、`--tool challenge`、`--tool sharpen`、`--tool design-check` 或 `--tool review`。只装工具用 `install tools`，不要顺带启用项目或安装个人 CLI。按[可选工具说明](docs/management.md#可选工具)预览、执行并用 `check tools --json` 核实归属。安装不授权调用。

| Skill | 可以怎样帮你 |
| --- | --- |
| 探索共创 `evospec-explore` | 一起理清目标、需求和重要取舍 |
| 规格演化 `evospec-evolve` | 持续维护产品规格和验收标准 |
| 变更管理 `evospec-change` | 跟踪开发进度，换会话也能接着做 |
| 体验设计 `evospec-design` | 自主设计或边看边改，提供艺术指导、界面精修和评议 |
| 成果验收 `evospec-acceptance` | 引导体验、整理反馈并复验 |
| 一致性审查 `evospec-audit` | 检查实际实现与规格的差异 |

**只问尚未确定的选择。** 用户直接说“帮我安装”时，先说明两种范围，等用户选择，再确认是否启用。可以把两个选择放在一次交流里。

> 你希望在哪里使用 EvoSpec？
>
> 1. **个人级（推荐）**。安装个人管理程序和 Skill，多个项目可以复用，其他项目不会自动启用。
> 2. **项目级**。用便携程序将 Skill 放在项目中，方便随仓库共享，不改个人配置。
>
> 需要同时在当前项目启用吗？启用后，AI 会默认遵循项目协作指引。也可以先只安装，以后再启用。

若目标已明确，直接预览相应操作。没有确定项目时，不为了个人安装强行指定项目。项目级安装即使暂不启用，也会写入项目的 Skill 目录。

| 用户意图 | 推荐处理方式 |
| --- | --- |
| 仅安装，暂不启用 | 按所选范围安装，跳过项目引导 |
| 安装并在当前项目中使用 | 确认安装范围，安装并启用该项目 |
| 在已有项目中启用 | 复用已有资源，必要时告知并补齐缺少的 Skill |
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
| 开放目录约定（`.agents/skills/` + 根 `AGENTS.md`，须显式指定） | `agents` |

根据宿主实际读取 Skill 和项目引导的位置确定部署环境，注意区分本地、远程工作区和容器。只检查本次涉及的范围。目标不明确且会影响安装结果时再询问用户。

优先复用来源可信、版本兼容的资源。部分宿主可以共享 Skill 目录和项目引导，交由 CLI 识别。发现新版本可以告知用户，未经授权不自动替换已有安装。

## 获取安装程序

### 从官方源码构建

仅在用户明确选择源码安装，或了解构建要求并同意后执行。需要 Git 和 Go 1.26 或更新的兼容版本。缺少工具时说明限制，未经授权不安装开发环境。

在独立临时目录中获取[官方仓库](https://github.com/kangapp/EvoSpec)的源码，核实来源与实际提交。示例固定到本版，用户指定其他版本时改用相应标签。首次构建需要下载依赖，保留模块校验。以下命令适用于 macOS 和 Linux，Windows 将输出文件改为 `./dist/evospec.exe`。

```sh
git clone --depth 1 --branch v0.5.4 https://github.com/kangapp/EvoSpec.git
cd EvoSpec
git remote get-url origin
git rev-parse HEAD
go build -mod=readonly -trimpath -buildvcs=false -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

记下构建程序的完整路径和用户原本的项目根目录。**不要把临时源码目录当成要启用的项目。** CLI 已内嵌完整资源，无需手动复制源码中的 Skill 目录。

### 使用正式发布程序

默认从 [kangapp/EvoSpec 的 GitHub Releases](https://github.com/kangapp/EvoSpec/releases) 选择主程序的最新稳定版（标签形如 `v0.5.4`，排除 `tools-v` 开头的独立工具包），或遵循用户指定的版本。也可使用仓库提供的校验下载脚本 `scripts/install.sh --version v0.5.4`（macOS/Linux）或 `scripts/install.ps1 --version v0.5.4`（Windows）下载并校验便携程序。

| 运行环境 | 文件名称 |
| --- | --- |
| macOS Apple 芯片 | `evospec-<version>-darwin-arm64` |
| macOS Intel | `evospec-<version>-darwin-amd64` |
| Linux x86-64 | `evospec-<version>-linux-amd64` |
| Linux ARM64 | `evospec-<version>-linux-arm64` |
| Windows x64 | `evospec-<version>-windows-amd64.exe` |

执行前确认发布仓库、版本和目标平台，核对官方发布记录中的 SHA-256 摘要及可用的签名信息。macOS 或 Linux 上，必要时只为已核实的程序添加执行权限。使用 `--version` 核实程序版本和运行平台。

来源无法确认、校验失败或系统安全机制阻止执行时，停止受影响的操作并说明原因。不要绕过系统防护或自行改用第三方程序。

## 升级已有安装

先用核验过的目标程序在项目根目录运行 `check --json`，分别核对 CLI、Skill 和引导。0.5.4 内嵌 `0.1.2`～`0.5.3` 历代正式前序基线表，支持从表中任一正式版一步离线配套直升（从 `0.1.2` 升级会自动预告并补齐第六项 `evospec-design`）。更早版本（`0.1.0`、`0.1.1`）仍先按[分步升级说明](docs/management.md#更早版本)迁移。未收录旧稿、同号异稿或来源不明的资源保留原件。

从受支持的完整旧版升级后具备六项核心能力。已选装的受管工具（`1.0.0`～`1.2.0`）升级到 `1.3.0`；若跨版新增了旧版未携带的可选工具且目标范围尚未安装，更新预览会给出非阻塞提示与补装命令，但升级不会自动补装，也不接管手动副本。0.3.0 及更早版本的旧脚本若只卸项目核心，请将 `uninstall --scope project` 改为 `uninstall skills --scope project`。如果原版应有的能力缺失，需单独确认是否恢复。按[已授权范围](docs/management.md#从-012053-升级)预览，确认后用相同参数去掉 `--dry-run` 执行。

- 只更新个人环境用 `update --dry-run --json`，只更新当前项目用 `update --scope project --dry-run --json`。
- 0.1.2～0.5.3 的项目引导和关联 Skill 需配套升级（正文缺损或未知时单侧更新会被拦截）。项目使用个人 Skill 时，只有用户同意同时更新个人和项目，才用 `update --scope user --scope project --dry-run --json`。说明个人 Skill 也供其他项目使用。
- 遇到 `DEPENDENCY_BLOCKED`，先核实保留项与授权，不能自行扩大范围。`partial` 可能仅更新了个人 CLI。执行后再次运行 `check --json`，按实际结果说明哪些资源仍是旧版。

## 安装与启用

执行前简述整体计划，按个人环境和项目列出将新增、复用或更新的内容，包括实际路径、项目现有约定如何保留，以及是否需要调整 PATH。让用户可以调整或取消。明确授权过的选择不重问。

从 0.1.1 开始，启用通常在 `AGENTS.md` 增加简短索引，把唯一完整指引及版本放在 `evospec/guidance.md`。Claude Code 使用支持原生读取 `AGENTS.md` 的版本，不另建 rules，不自动部署 Hook。检测到已有根 `CLAUDE.md` 等可能遮蔽入口时，默认保留原件并说明影响，提示可在 `/config` 的 Project instructions 选择同时读取两者，或在用户明确同意后通过 `--approve import-agents=<digest>` 为根 `CLAUDE.md` 追加可对称撤回的受管 `@AGENTS.md` 导入块。

通过 CLI 部署资源和管理配置。以下示例中的 `evospec` 指已核实的程序，可用其完整路径替代。

```sh
# 长期安装个人 CLI
evospec install cli

# 仅安装个人级 Skill
evospec install skills --host <host>

# 只为当前项目安装 Skill，暂不启用
evospec install skills --host <host> --project <project> --scope project

# 个人级安装并启用该项目时，明确指定个人范围
evospec enable --host <host> --project <project> --scope user

# 只要求启用时，优先复用，必要时补齐个人级 Skill
evospec enable --host <host> --project <project>

# 为项目部署完整资源并启用
evospec enable --host <host> --project <project> --scope project

# 仅在项目中补装影响分析
evospec install tools --host <host> --scope project --tool impact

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

优先使用 `--json` 获取结构化结果，使用 `--dry-run` 预览实际影响。假设用户希望完整安装、允许配置 PATH 并启用当前 Codex 项目，在目标项目根目录预检：

```sh
evospec install cli --path add --dry-run --json
evospec enable --host codex --project . --scope user --dry-run --json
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

根据实际目标检查 CLI 可用性、Skill 与共享资料的完整性、项目引导及可能影响加载的异常。选装工具时核对版本、目录及配套记录。团队共享时须连同目录外的记录一起提交。修改 PATH 后区分当前终端和新终端的实际可用性。

分清文件已经部署、当前会话已获得指导、新会话能够自动加载。只报告有证据支持的结论。必要时建议重开终端或宿主会话，无需强制验证新会话的自动加载。

清理不再需要的临时文件，保留用户需要的便携程序。简要说明实际安装或复用的 Skill、安装范围、项目是否启用、实际验证结果及限制。仅装核心时，说明以后可请 AI “在这个项目启用 EvoSpec”。仅装工具时说明显式调用方式，无需启用项目。

启用或更新项目后建议新开会话。继续使用当前会话时，在授权内主动重读磁盘上的有效指引。已启用的新版项目读取 `evospec/guidance.md`。不要依赖旧会话摘要。可以邀请用户从一句话开始，例如“我有个产品想法，想和你一起理清需求。”

详细命令、平台差异、异常恢复、更新及卸载见[安装与管理指南](docs/management.md)。
