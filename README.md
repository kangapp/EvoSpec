<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/handoff-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/handoff.svg">
  <img src="docs/assets/handoff.svg" alt="EvoSpec · 两只飞鸟衔着同一根线">
</picture>

**这次说定的，下次接着做。** EvoSpec 是一套开源的规格驱动开发（SDD）工具。你和 AI 一起明确目标，用实际结果验收。确认过的规则留在项目里，换人或换会话也能接上。

[安装与启用](#setup) · [设计理念](#设计理念) · [找一句话试试](#talk) · [只读检查](#check) · [离线更新](#update) · [停用](#disable) · [卸载](#remove) · [项目知识](#memory)　｜　[官网与手册](https://kangapp.github.io/EvoSpec/) · [English](README.en.md)

<a name="setup"></a>

## 第一次用，先把这段发给 AI

在目标项目中打开 **Codex 桌面应用或 CLI、Claude Code CLI、Cursor 编辑器内的 Agent**，把下面这段话发给 AI。

```text
请按官方指南安装 EvoSpec，先核验来源和 SHA-256。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
问我选个人级还是项目级，是否在当前项目启用。
预览后等我确认再写入。完成后复查，说明如何在新会话中验证。
```

- **安装在哪里？** 个人级装在自己目录，多个项目可复用。项目级用便携程序把 Skill 放进仓库，便于共享，保留个人配置。默认装六项核心，预览时可按需另选装独立工具（日常不装也完全够用）。
- **哪个项目采用？** 启用要单独决定。默认在当前项目的 `AGENTS.md` 追加索引，完整指引在 `evospec/guidance.md`。其他项目需分别启用。
- **怎样算接上了？** 启用后在项目根目录新开会话，[只读检查](#check)文件和实际加载情况，再挑下面一句试试。

[EvoSpec 0.5.4](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4) 没有正式发布者签名。SHA-256 只能帮助检查文件是否变化，遇到系统拦截请停止。Windows AMD64 已通过 GitHub Actions `windows-latest` 全量单测与离线生命周期验证，但尚未在个人 Windows 真机验证下载信誉与宿主加载。[核验来源与平台限制](docs/management.md#获取和核对)

<details>
<summary>偏好手动命令、下载脚本或从源码构建？</summary>

可在[发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4)下载对应系统的单文件程序和 `SHA256SUMS`（或使用 [scripts/install.sh](scripts/install.sh) / [scripts/install.ps1](scripts/install.ps1) 加 `--version v0.5.4` 校验下载便携程序），核对摘要后在项目根目录运行，或执行 `evospec enable --host codex --scope project --dry-run` 预览。源码构建需 Git 和 Go 1.26 及以上版本。完整步骤见[官网手动安装与核验](https://kangapp.github.io/EvoSpec/guide.html#manual)、[INSTALL.md](INSTALL.md) 和[管理指南](docs/management.md)。

</details>

<a name="设计哲学"></a>

## 设计理念

和 AI 协作最容易走偏的不是代码写不出来，而是需求没谈清就开工、或换会话后忘了上次定下的边界。EvoSpec 围绕三条原则展开：

- **给 AI 探索的空间。** 不把需求拆成固定问卷；AI 先查现场、找反例，在授权内自主设计、开发与自测。
- **人只定关键取舍。** 方向、边界和是否接受交付由你拍板。小修直接完成并简记；正式变更跨阶段前确认，也可提前授权到明确终点，例如「按刚才定的范围做到能试用，包括开发、自测和修复。要改变验收标准就先问我。」
- **共识随项目演化。** 验收以真实路径为准，确认交付后的规则才沉淀进项目，下次迭代直接从变化谈起。

| AI 做 | 你定 | 留下什么 |
| --- | --- | --- |
| 在授权内查证、设计、开发和自测 | 方向、关键取舍和是否接受交付 | 经确认的规则、取舍理由和验收办法 |

[完整设计理念](https://kangapp.github.io/EvoSpec/philosophy.html) · [图文案例](https://kangapp.github.io/EvoSpec/cases.html)

<a name="talk"></a>

## 从手头的事开始

启用后直接说目标，AI 按需组合[六个核心 Skill](resources/skills)。你可以只聊一轮，轻量改动也可以让 AI 直接完成、验证并简记。

### 想法还不成形

```text
我还说不清这个想法能帮到谁。先和我聊聊，找出一个最可能让它行不通的条件，
告诉我怎么验证。先别改文件。
```

[探索共创](https://kangapp.github.io/EvoSpec/explore.html)会把猜测和已有证据分开。你看完验证办法，再决定值不值得继续。

### 刚讨论完，怎样算做对

```text
把刚才说定的事写成验收草稿。每条都写清起点、动作和能看到的结果，
再挑一个容易误判的例外。没定的单列，先给我看。
```

[规格演化](https://kangapp.github.io/EvoSpec/evolve.html)会给出能复验的例子。你核对边界，决定哪些可以定稿。

### 换了会话，接着上次做

```text
请从项目记录里找出上次停在哪儿，对照这期间的改动。
哪些决定还能沿用，哪些地方得重新谈？先别动文件。
```

[变更管理](https://kangapp.github.io/EvoSpec/change.html)会核实已有成果、并行改动和授权终点。你只需重新判断受影响的取舍。

### 换种布局，再集中改一轮

```text
用眼前这页的内容，试一版方便快速浏览的布局，再试一版方便逐项核对的。
用同一个任务比较，等我选。
```

[体验设计](https://kangapp.github.io/EvoSpec/design.html)会展示差异。选好一稿，把想保留和想改的地方一起说清楚，比如这样接着说。

```text
保留刚选的布局。操作完我总得回到页首找结果，想在原地看清刚改了什么。
请按这个方向调整，再在手机宽度连续操作两次，给我看前后差别。
```

### 这轮改动能交付了吗

```text
按这轮的验收约定，从用户第一次进入开始，带我走到看见结果。
中途试一次出错再继续。实测、模拟和还没试到的分开说，等我决定是否接受。
```

[成果验收](https://kangapp.github.io/EvoSpec/acceptance.html)会帮你核对实际路径。发现卡点就指出位置和预期，让 AI 修完沿原路复验。

### 规格和实际对得上吗

```text
只读核对这轮涉及的规格、测试和实际行为。哪里对不上？
请标出依据和影响，分清实现偏差、记录过时和证据不足，先别修。
```

[一致性审查](https://kangapp.github.io/EvoSpec/audit.html)给出可追查的差异。你决定先修哪一处，也可以只看结论。

### 卡在具体问题时：五项按需只读工具

[工具包 1.3.0](resources/tools/README.md) 随程序提供，默认都不装（日常只装六项核心就够）。遇到对应场景时可[单独选装](docs/management.md#可选工具)，装好后仅在明确点名时执行且严格只读：

| 现在卡在哪件事 | 点名工具 | 帮你做什么 |
| --- | --- | --- |
| 口语想法说不全、怕 AI 脑补 | `evospec-sharpen` | 对照项目现场翻译成一屏「意图确认稿」，先确认再动手 |
| 拿不准改动会伤到谁或下次读取 | `evospec-impact` | 沿下游使用者和下一次操作追查连带影响，支持可复跑对照 |
| 结论看着对、但不确定证据够不够 | `evospec-challenge` | 找反例压测主张、核对原始证据与适用条件 |
| 网页怕有对比度、溢出或 AI 模板味 | `evospec-design-check` | 零 npm 依赖多视口 DOM 体检，区分硬底线与可保留信号 |
| 合并/验收前怕破约或写出假绿灯测试 | `evospec-review` | 对照决策、AC 与 `git diff` 做三维红队复核与测试真实性审计 |

```text
用 evospec-review 对当前未提交改动做一次只读变更红队复核，
对照 decision.md 和验收标准检查有无破约、假绿灯测试或高危隐患，先别改代码。
```

```text
用 evospec-design-check 体检一下 dist/index.html，
核对桌面和窄屏的对比度、溢出、触屏死角与 AI 模板味信号，先只给报告。
```

## 管理已有环境

在目标项目中，把需要的那一段发给 AI。EvoSpec CLI 只管理环境。[官网安装与管理手册](https://kangapp.github.io/EvoSpec/guide.html) · [安装指南](INSTALL.md) · [手动命令与恢复](docs/management.md)

<a name="check"></a>

### 只读检查

```text
请只读检查当前 AI 工具和当前项目的 EvoSpec，不安装、不修复。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
先保留补读前的加载证据，再核对个人与项目的 CLI、引导、Skill 位置、版本和警告。
分别说明文件是否齐全、当前会话能否使用、新会话是否有自动加载证据。未知就标明。
```

从项目根新开会话，在额外读取前看宿主提供的完整指引和实际选用的 Skill。文件存在、手动补读和 AI 自述均不能证明自动加载。Claude Code 要支持 `AGENTS.md`，已有 `CLAUDE.md` 时注意[入口遮蔽](docs/management.md#哪些入口有证据)。

<a name="update"></a>

### 离线更新

```text
请先识别个人环境与当前项目的 EvoSpec 版本和安装范围，按管理指南离线更新。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
正式 0.1.2～0.5.3 均可一步直升 0.5.4，更早版本（0.1.0、0.1.1）按文档分步。逐步核实官方来源和 SHA-256，
用旧安装目录外的新版程序完整路径检查、预览和更新，配套处理引导与关联 Skill。
列出共享影响，保留手改并展示差异，等我确认范围再执行。每步复查版本和警告，
说明未完成项，提醒我另开会话。不要动其他项目或手动副本。
```

CLI 不在线自更新。个人资源可能供多个项目使用，其他项目的引导要分别核对。从受支持的旧版升级时，已选装的受管工具升至 1.3.0；若跨版引入了旧版未携带的新可选工具，更新预览会给出非阻塞提示与补装命令，但默认不自动安装。只看到 CLI 新版本，还要核对引导和六项核心。

<a name="disable"></a>

### 仅停用当前项目

```text
请只停用当前项目的 EvoSpec 自动引导，保留 Skill、工具、个人配置和项目知识。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
预览将撤下的受管引导和共享入口涉及的宿主，等我确认再操作。
完成后只读复查，说明保留了什么，提醒我新开会话。
```

旧会话可能仍有原指引。新会话中确认该项目不再自动采用，已安装的 Skill 仍可按需点名。

<a name="remove"></a>

### 卸载指定资源

```text
请按管理指南帮我卸载 EvoSpec。先区分个人级和当前项目级，列出共享影响。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
项目完整卸载包含受管工具，只卸核心要保留工具。分开预览，等我选定并确认。
仅移除确认范围内的受管资源，保留项目引导、项目知识、手改和手动副本。
不改其他项目。完成后只读复查移除项和保留项，提醒我新开会话。
```

卸载后项目引导仍在。若要撤下引导，另选[停用](#disable)。个人完整卸载最后才移除自安装 CLI，可用同版便携程序检查。请保留整个项目的知识记录。

<a name="memory"></a>

## 下次从哪里继续

项目根的 `evospec/` 用 Markdown 和代码一起管理，停用和卸载均会保留。换人、换会话或换工具后，先从对应 `change.md` 核实进展、授权和下一步，再对照实际改动。

- `evospec/guidance.md`：项目协作指引与当前采用的发布版本。
- `evospec/changes/`：进行中与搁置的变更；正在讨论的规则和验收依据留在这里。
- [evospec/specs/](evospec/specs/product.md)：只合入已验证且你认可交付的规则和验收标准。
- [evospec/architecture/](evospec/architecture/overview.md)：随实现更新的系统结构与部署差异。
- [evospec/decision.md](evospec/decision.md)：重大取舍和理由，便于判断今天还适不适用。
- [evospec/archive/](evospec/archive/) · [evospec/devlog.md](evospec/devlog.md) · `evospec/backlog.md`：已完成或终止的历史、开发时间线和经同意保留的后续想法。

[协作理念](https://kangapp.github.io/EvoSpec/philosophy.html) · [图文案例](https://kangapp.github.io/EvoSpec/cases.html) · [Apache License 2.0](LICENSE) · [品牌使用规范](TRADEMARKS.md) · [反馈建议](https://github.com/kangapp/EvoSpec/issues)
