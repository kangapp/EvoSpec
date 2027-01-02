# 安装 EvoSpec

本文面向协助用户完成**首次安装与项目启用**的 AI Agent。

EvoSpec 包含一组核心 Skill、共享规范、项目引导和本地管理 CLI。你的目标是让用户在期望的项目中顺畅地装好并启用 EvoSpec：根据用户意图与当前环境自主完成检查、获取、预览、安装与验证，只在需要用户做选择或确认写入的地方停下来。

> **EvoSpec `v0.5.4`**（内嵌工具包 `1.3.0`）：优先复用来源可信、版本兼容的已有程序。本版暂无正式发布者签名，SHA-256 仅用于校验文件完整性；macOS ARM64 已实测三大宿主，Windows 与 Linux 已通过 CI 测试与离线 CLI 生命周期验证，但个人真机下载信誉与宿主加载待实测。

## 理解安装需求

首次安装时，用一句话说明 EvoSpec 的作用：帮人和 AI 把目标、取舍和验收标准沉淀在项目 `evospec/` 中，下次迭代直接接着做。说明当前 AI 工具和目标项目，避免一上来贴一长串命令。

按实际版本介绍能力范围：`v0.5.4` 默认安装 6 项核心 Skill，并自带知识库只读体检（`check knowledge`）、在途变更态势总览（`check changes`）与轻量只读提醒（`hook reminder`）。AI 按需自动组合 6 项核心，用户无需逐个勾选。

| 核心 Skill | 可以怎样帮你 |
| --- | --- |
| 探索共创 `evospec-explore` | 一起理清目标、需求和重要取舍 |
| 规格演化 `evospec-evolve` | 持续维护产品规格和验收标准 |
| 变更管理 `evospec-change` | 跟踪开发进度，换会话也能接着做 |
| 体验设计 `evospec-design` | 自主设计或边看边改，提供艺术指导、界面精修和评议 |
| 成果验收 `evospec-acceptance` | 引导体验、整理反馈并复验 |
| 一致性审查 `evospec-audit` | 检查实际实现与规格的差异 |

**可选只读工具按需选装。** 程序另内嵌 5 项严格只读工具（`impact`、`challenge`、`sharpen`、`design-check`、`review`），普通安装默认不装，不为普通用户增加必答步骤。只有用户明确要求顺便安装时，才在 `enable` 或 `install` 后分别附加对应 `--tool <name>`；只装工具用 `install tools`，不要顺带启用项目或安装个人 CLI。装完用 `check tools --json` 核实归属，安装本身不授权调用。

**只问尚未确定的选择。** 用户直接说“帮我安装”时，把安装范围和是否启用放在一次交流里确认：

> 你希望在哪里使用 EvoSpec？
>
> 1. **个人级（推荐）**：安装个人管理程序和 Skill，多个项目可复用，其他项目不会自动启用。
> 2. **项目级**：用便携程序把 Skill 放在项目中，方便随仓库共享，不改个人配置。
>
> 需要同时在当前项目启用吗？启用后，AI 会默认遵循项目协作指引。也可以先只安装，以后再启用。

若用户意图已明确，直接进入预检：

| 用户意图 | 推荐处理方式 |
| --- | --- |
| 仅安装，暂不启用 | 按所选范围安装，跳过项目引导 |
| 安装并在当前项目中使用 | 确认安装范围，安装并启用该项目 |
| 在已有项目中启用 | 复用已有资源，必要时告知并补齐缺少的 Skill |
| 仅在当前项目中使用 | 便携 CLI，项目级安装和启用，保留个人配置 |
| 为团队部署 | 项目级安装和启用，确保必要资源可随仓库共享 |
| 临时体验 | 优先采用便携程序和独立目录 |

默认处理当前宿主，用户指定多个宿主时一并处理。仅安装不代表允许修改当前项目，启用当前项目也不代表允许修改其他项目。

## 识别运行环境

按需确认操作系统、处理器架构、当前宿主、项目根目录、已有安装及相关配置。

| 宿主 | CLI 标识 |
| --- | --- |
| Codex 桌面应用及 CLI | `codex` |
| Claude Code CLI | `claude-code` |
| Cursor 编辑器内的 Agent | `cursor` |
| 开放目录约定（`.agents/skills/` + 根 `AGENTS.md`，须显式指定） | `agents` |

根据宿主实际读取 Skill 和项目引导的位置确认部署环境，区分本地、远程工作区和容器。只检查本次涉及的范围；发现可信且版本兼容的资源时优先复用，未经授权不覆盖已有安装。

## 遇到已有旧版安装

若检查发现目标范围已安装旧版 EvoSpec，**不要直接覆盖、重装或删除原有目录**。先用目标版本程序在项目根目录执行 `check --json` 核对个人与项目的 CLI、Skill 和引导版本，再按文末《环境管理与 CLI 手册》中的离线升级流程预览并经用户确认后配套升级（`0.1.2`～`0.5.3` 支持一步离线直升 `0.5.4`，`0.1.0`～`0.1.1` 需分步迁移）。

## 获取安装程序

### 使用正式发布程序（默认）

从 [kangapp/EvoSpec GitHub Releases](https://github.com/kangapp/EvoSpec/releases) 获取主程序稳定版（标签形如 `v0.5.4`，排除 `tools-v` 开头的独立工具包）及对应 `SHA256SUMS`，或使用仓库提供的校验下载脚本 `scripts/install.sh --version v0.5.4`（macOS / Linux）或 `scripts/install.ps1 --version v0.5.4`（Windows）自动下载并校验便携程序。

| 运行环境 | 文件名称 |
| --- | --- |
| macOS Apple 芯片 | `evospec-<version>-darwin-arm64` |
| macOS Intel | `evospec-<version>-darwin-amd64` |
| Linux x86-64 | `evospec-<version>-linux-amd64` |
| Linux ARM64 | `evospec-<version>-linux-arm64` |
| Windows x64 | `evospec-<version>-windows-amd64.exe` |

执行前核对发布仓库、版本、平台和 SHA-256 摘要（macOS 用 `shasum -a 256`，Linux 用 `sha256sum`，Windows 用 `Get-FileHash -Algorithm SHA256`）。macOS 或 Linux 上缺执行权限时，仅对已核实的文件执行 `chmod u+x`，再用 `--version` 核实版本和平台。来源无法确认、校验失败或系统拦截时立即停止，不关闭系统防护。

### 从官方源码构建（按需）

仅在用户明确选择源码构建，或了解环境要求（Git 与 Go 1.26 及以上）并同意后执行；未经授权不安装开发环境。在独立临时目录执行（Windows 输出改为 `./dist/evospec.exe`）：

```sh
git clone --depth 1 --branch v0.5.4 https://github.com/kangapp/EvoSpec.git
cd EvoSpec
git remote get-url origin
git rev-parse HEAD
go build -mod=readonly -trimpath -buildvcs=false -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

记下构建程序的完整路径和用户原本的项目根目录。**不要把临时源码目录当成要启用的项目。** CLI 已内嵌完整资源，无需手动复制源码中的 Skill 目录。

## 安装与启用

执行前简述整体计划：按个人环境和项目列出将新增、复用或更新的路径、项目现有约定如何保留，以及是否需要调整 PATH，等用户确认后再写入。

启用默认在 `AGENTS.md` 追加轻量索引，完整指引和发布版本写入 `evospec/guidance.md`。Claude Code 依赖原生支持 `AGENTS.md` 的版本，不新建 rules、不自动配置 Hook；若项目已有根 `CLAUDE.md` 可能遮蔽共享入口，默认保留原件并说明影响，用户可在 `/config` 设为同时读取两者，或在明确同意后通过 `--approve import-agents=<digest>` 追加可对称撤回的 `@AGENTS.md` 导入块。

以下示例中的 `evospec` 可替换为已核实程序的完整路径：

```sh
# 长期安装个人 CLI
evospec install cli

# 仅安装个人级 Skill
evospec install skills --host <host>

# 只为当前项目安装 Skill，暂不启用
evospec install skills --host <host> --project <project> --scope project

# 个人级安装并启用该项目
evospec enable --host <host> --project <project> --scope user

# 只要求启用（复用已有资源，必要时补齐个人级 Skill）
evospec enable --host <host> --project <project>

# 为项目部署完整资源并启用（团队共享）
evospec enable --host <host> --project <project> --scope project

# 仅在项目中按需补装单个只读工具
evospec install tools --host <host> --scope project --tool review

# 按实际目标核对结果
evospec check cli
evospec check --host <host> --project <project>
```

多个宿主可重复传入 `--host`。仅安装个人 Skill 时用 `check skills --scope user --host <host>` 检查。

### CLI 长期安装与 PATH

优先复用已有安装位置或用户级可执行目录，必要时由 CLI 选择专属目录：

- `--path add`：按需追加用户级 PATH 配置，仅在获得相应授权后使用。
- `--path skip`：长期安装 CLI 并保留原有 PATH，继续用完整路径调用。

### 预检与执行

优先加 `--dry-run --json` 预览实际影响，再在确认范围内去掉 `--dry-run` 执行。例如个人安装、允许配置 PATH 并启用当前 Codex 项目：

```sh
evospec install cli --path add --dry-run --json
evospec enable --host codex --project . --scope user --dry-run --json
```

- **自主完成**已获授权且风险可控的操作。
- **提前告知**补装个人资源、追加项目引导或已获授权的 PATH 修改等附带影响。
- **等待确认**覆盖用户修改、扩大范围、未获授权的持久配置变更或其他重要取舍。

## 处理异常

结合 CLI 返回的 `status`、`results`、`issues` 和 `warnings` 判断下一步：

| 状态 | 处理建议 |
| --- | --- |
| `success` | 检查实际结果及相关提醒 |
| `action_required` | 判断已有授权能否解决，必要时集中请用户决定 |
| `partial` | 区分已完成与未完成项，只处理剩余部分 |
| `failed` | 核实失败原因、恢复情况及可能的残留 |

需要确认受管区块差异时，用 `--dry-run --diff` 查看；仅在用户明确同意具体差异后，把对应 `issues[].approval` 原值通过 `--approve` 传回同一请求。局部受阻时继续完成互不依赖的已授权操作，不覆盖或删除用户已有配置来绕过冲突。

## 验证与交付

根据本次目标核对 CLI 可用性、Skill 与资料完整性、项目引导及潜在加载异常。选装工具时核对版本、目录及配套记录（团队共享需连同记录一起提交）。修改 PATH 后区分当前终端与新终端的可用性。

分清三件事并只报告有证据的结论：**文件已部署**、**当前会话已获指导**、**新会话能自动加载**。清理不需要的临时文件，保留用户需要的便携程序。简要汇报实际安装或复用的 Skill、范围、启用状态、验证结果及限制。

启用后建议在项目根目录**新开会话**；继续当前会话时请从磁盘完整重读 `evospec/guidance.md`。完成后可邀请用户直接提一个日常需求开始体验。

---

## 相关文档

- [产品总览与快速上手](README.md)
- [环境管理与 CLI 手册](docs/management.md)（只读检查、离线升级、停用、卸载、可选工具管理与异常排查）
