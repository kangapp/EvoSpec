<p align="center">
  <img src="docs/assets/evospec.svg" width="100%" alt="EvoSpec · Agent Skills for Spec-Driven Development">
</p>

<h1 align="center">让 AI 自主探索，让人决定关键取舍</h1>

<p align="center">
  EvoSpec 是一套用于规格驱动开发（SDD）的 Agent Skills。<br>
  和 AI 一起把想法变成可体验的产品，把重要决定留在项目里，让下一次迭代接得上。
</p>

<p align="center">
  <a href="#设计哲学">设计哲学</a>　·　<a href="#五个-skill-如何协作">五个 Skill</a>　·　<a href="#快速开始">快速开始</a>　·　<a href="#用到自己的项目">安装与接入</a>　·　<a href="docs/management.md">管理指南</a>　·　<a href="#开源与品牌">开源与品牌</a>
</p>

> **0.1.0 · 源码预览**　首版核心设计已冻结。当前可从源码构建，尚未发布正式安装包。目标宿主为 Codex 桌面与 CLI、Claude Code CLI 和 Cursor 编辑器内的 Agent。查看[各平台验证进展](docs/management.md#获取和核对)。

## 从一句「别让人重复报名」开始

你正在给图书馆做一个读书会报名工具。

> **你**　总有人重复报名。要不一张卡只能报一次？先聊聊，别改文件。
>
> **AI**　我看了样例，林青和林雨共用家庭卡 032。按卡限制，林青报完，林雨就不能参加了。你们想限制每个家庭的名额，还是担心同一个人重复占座？
>
> **你**　两个人都能来。别让林青重复占座就好，提示也别让人以为原来的报名被取消了。

这段示例对话里，一个反例改变了产品规则。等你决定推进，AI 就能把这份共识整理成开发和验收都看得懂的依据。

| 你想试的事 | 这次应该看到什么 |
| --- | --- |
| 先给林青报名，再给林雨报名 | 两人共用一张卡，各占一个座位 |
| 再给林青报一次 | 仍是两个座位。提示说清林青已报名，原记录保留 |

下一次加候补功能时，AI 可以从项目里的规格和决定接着做。你们只需要讨论新问题，比如满员后，同一个人能否同时出现在正式名单和候补队列。

**[亲手试试这个例子 ↓](#快速开始)**

## 设计哲学

**充分探索，渐进共创。** AI 可以查资料、读代码、推演完整方案，也可以挑战原先的设想。对话聚焦眼下最值得一起弄清的问题。能用一条真实记录讲清的，就从那条记录讲起。复杂交互可以先试原型。

**给 AI 执行空间，把重要决定留给人。** 目标明确后，AI 自主安排开发、测试、自检和修复。遇到影响产品范围、核心体验、隐私或成本的取舍，先让你看清后果。你可以提前试用、改变想法，也可以让 AI 继续推进不受影响的工作。

**让规格跟着产品走。** 共创时逐步形成草稿，确认后成为本次目标。交付后只把已验证、已认可的变化合入长期规格。换一个会话，依然能找回依据、限制和未解决的问题。

## 五个 Skill 如何协作

日常直接说你想做什么。需要时也可以说「用 EvoSpec 帮我……」，或点名其中一个 Skill。

| 能力 | 可以这样开始 | AI 负责什么 |
| --- | --- | --- |
| [探索共创](resources/skills/evospec-explore/SKILL.md) · `evospec-explore` | “我还没想好，先看看大家为什么重复报名。” | 探索真实场景，用反例或原型澄清重要假设 |
| [规格演化](resources/skills/evospec-evolve/SKILL.md) · `evospec-evolve` | “把刚才确认的规则和例外整理下来。” | 维护完整目标、变更差异和可验证的验收标准 |
| [变更管理](resources/skills/evospec-change/SKILL.md) · `evospec-change` | “接着上次的候补需求，先说说还差什么。” | 恢复进展与授权，协调依赖、并行变化和归档 |
| [成果验收](resources/skills/evospec-acceptance/SKILL.md) · `evospec-acceptance` | “陪我试一下，看看家长能不能读懂提示。” | 围绕任务组织体验，跟踪反馈、验证与复验 |
| [一致性审查](resources/skills/evospec-audit/SKILL.md) · `evospec-audit` | “查一下实际行为和约定哪里不同，先别改。” | 核对规格、架构与代码，先报告，获准再修正 |

### 一次正式需求怎样推进

**探索共创 → 技术方案设计（按需） → 开发实施 → 成果验收**

阶段决定当前要达成什么，Skill 可以独立使用，也可以按需组合。比如验收时发现家长看不懂提示，AI 可以就地澄清、更新预期、修复并复验。只改一个错别字，直接修正、验证并简记即可。

阶段内由 AI 自主推进，跨阶段默认先说明计划和原因，等你确认。也可以提前说清授权终点。

> 按确认的规则实现并自测，完成后给我体验入口。遇到需要额外收集个人信息的设计，先和我讨论。

收到体验入口后，你可以自由试用，或请 AI 带你走一遍。是否接受最终交付，由你决定。

## 快速开始

用仓库里的[读书会样例](examples/reading-club/index.html)体验一次。样例故意保留了重复占座的问题，数据均为虚构，刷新页面即可重来。

### 1. 构建本地程序

准备 Git 和 Go 1.26 或更新的兼容版本。首次构建需要下载依赖。以下命令适用于 macOS 和 Linux。

```sh
git clone https://github.com/kangapp/EvoSpec.git
cd EvoSpec
go build -trimpath -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

CLI 内嵌五个 Skill、项目引导和共享资料。构建后可以离线管理，无需把 Go 安装到每个使用项目的环境里。请使用 CLI 组装资源，单独复制源码中的 Skill 目录会缺少共享资料。

### 2. 用独立目录试用

在仓库根目录执行。以下示例选用 Codex，所有接入文件都放在临时样例目录里。

```sh
demo=$(mktemp -d)
cp examples/reading-club/index.html "$demo/"
./dist/evospec enable --project "$demo" --scope project --host codex
./dist/evospec check --project "$demo" --host codex
printf '%s\n' "$demo"
```

<details>
<summary><strong>Windows PowerShell 构建与试用</strong> · 尚待 Windows 真机验证</summary>

同样需要 Git 和 Go 1.26 或更新的兼容版本。

```powershell
git clone https://github.com/kangapp/EvoSpec.git
Set-Location EvoSpec
go build -trimpath -o .\dist\evospec.exe .\cmd\evospec
.\dist\evospec.exe --version
$demo = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $demo | Out-Null
Copy-Item .\examples\reading-club\index.html $demo
.\dist\evospec.exe enable --project $demo --scope project --host codex
.\dist\evospec.exe check --project $demo --host codex
Write-Output $demo
```

</details>

| 你使用的宿主 | 替换示例中的宿主参数 |
| --- | --- |
| Codex 桌面应用或 CLI | `--host codex` |
| Claude Code CLI | `--host claude-code` |
| Cursor 编辑器内的 Agent | `--host cursor` |

### 3. 开始共创

用浏览器打开**输出目录里的 `index.html`**，连续给林青报名两次。再把这个目录作为独立项目在宿主中打开，新建会话，用下面这句话开始讨论。

> 这个读书会总有人重复报名，我想改成一张卡只能报一次。结合项目里的例子陪我想想，先别改文件。

看看 AI 是否发现共用家庭卡的情况，给你留出决定规则的空间。`check` 核对的是部署情况。实际加载还取决于宿主、项目权限和会话环境。

## 用到自己的项目

在上面的源码目录运行，将路径换成**已有项目的根目录**。首行只预览影响，确认范围合适后再启用。

```sh
project="/path/to/your-project"
./dist/evospec enable --project "$project" --host codex --dry-run
./dist/evospec enable --project "$project" --host codex
./dist/evospec check --project "$project" --host codex
```

| 你的用法 | 如何选择 |
| --- | --- |
| 个人在多个项目使用 | 默认复用适用的 Skill，缺少时补装到个人目录。分别启用想接入的项目 |
| 团队希望克隆后就能使用 | 在 `enable` 后加 `--scope project`，检查并提交生成的项目引导和 Skill 目录 |
| 同一个项目使用多种宿主 | 重复传入 `--host`，例如 `--host codex --host claude-code --host cursor`。可共用的入口会复用 |
| 希望长期使用命令行 | 运行 `./dist/evospec install cli --path skip --dry-run` 预览安装位置。用 `./dist/evospec install cli` 安装，按提示选择是否配置 PATH |

直接运行 `./dist/evospec` 可以打开交互菜单。日常共创不需要反复调用 CLI。未启用的项目默认沿用原工作方式，已安装且宿主能发现的 Skill 仍可显式使用。

<details>
<summary><strong>换会话后，从哪里接着做？</strong></summary>

正式需求从 `evospec/changes/<编号>-<英文短名>/change.md` 接续。项目知识按需产生，无需提前建好目录。

| 位置 | 保留的内容 |
| --- | --- |
| `evospec/specs/` | 已确认交付的产品行为和验收标准 |
| `evospec/changes/` | 进行中或暂时搁置的需求、目标规格和验证结果 |
| `evospec/architecture/` | 当前技术架构 |
| `evospec/decision.md` | 值得长期追溯的重大决定与依据 |
| `evospec/devlog.md` · `evospec/backlog.md` | 开发时间线与获准留存的后续想法 |
| `evospec/archive/` | 已完成或终止的变更快照 |

</details>

<details>
<summary><strong>如何更新、停用或卸载？</strong></summary>

当前通过已核实的新版程序执行本地更新，不提供在线自更新。停用项目引导和移除 Skill 是两项独立操作，都保留项目知识。

```sh
./dist/evospec disable --project "$project" --dry-run
./dist/evospec uninstall skills --scope project --project "$project" --dry-run
```

以上仅预览指定项目的影响。确认涉及的宿主和共享入口后，再选择需要的操作去掉 `--dry-run`。个人资源、PATH 和冲突处理见[安装与管理指南](docs/management.md)。

</details>

## 开源与品牌

EvoSpec 采用 [Apache License 2.0](LICENSE)。除另有说明外，许可覆盖本项目的 CLI 源码、五个 Skill、轻量引导、共享规范、文档、模板和示例。欢迎个人与组织自由使用、修改、分发并集成到商业或闭源产品中。无需公开自己的源码。再分发时请随附许可证，在修改过的文件中显著标明修改，并保留适用的声明。第三方组件沿用各自的许可证。

**技术名称可以沿用，产品来源要清楚。** 第三方修改版可保留 `evospec-*` 和 `evospec/` 等兼容性标识，请说明来源、维护者及主要改动。可如实标注「基于 EvoSpec」或「兼容 EvoSpec」。将 EvoSpec 用作产品主品牌、用 Logo 作为应用图标或宣称官方认证，须先获得授权。详见[品牌使用规范](TRADEMARKS.md)。

## 深入了解

- **看一次真实的开发过程**　[三组 AI 代演记录与实测画面](evospec/changes/v0.1/verification/three-journeys.md) · [最新验证与限制](evospec/changes/v0.1/verification/report.md)
- **了解 EvoSpec 自己如何使用规格**　[产品总览](evospec/changes/v0.1/specs/product.md) · [实际架构](evospec/architecture/overview.md) · [重大决定](evospec/decision.md)
- **参与开发**　在仓库根运行 `go test ./...`。macOS 或 Linux 可在干净工作副本运行 [`./scripts/build.sh`](scripts/build.sh)，生成五个目标程序与 `dist/SHA256SUMS`。

<p align="center">
  <a href="#快速开始">试用 EvoSpec</a>　·　<a href="docs/management.md">管理指南</a>　·　<a href="https://github.com/kangapp/EvoSpec/issues">反馈使用体验</a>
</p>
