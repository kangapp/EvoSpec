<p align="center">
  <img src="docs/assets/flight.svg" width="100%" alt="EvoSpec · 让 AI 自主探索，让人决定关键取舍。">
</p>

<p align="center">
  <strong>EvoSpec · 开源的规格驱动开发工具</strong><br>
  和 AI 一起把想法做成能体验的产品。<br>换个会话，也能沿用上次的共识。
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> · <a href="#设计哲学">设计哲学</a> · <a href="#核心-skill">六项能力</a> · <a href="https://kangapp.github.io/EvoSpec/">项目主页</a>
</p>

## 快速开始

在 **Codex 桌面应用或 CLI、Claude Code CLI、Cursor 编辑器内的 Agent** 中打开目标项目，把这段话发给 AI。

```text
请帮我安装 EvoSpec，并根据以下安装指南引导我完成配置。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

自己在多个项目中使用，选**个人级**。希望团队随仓库共享，选**项目级**。安装和启用可以分开，写入前可以先看预览。

**启用后，在项目里新开会话。** 直接说出你的想法，不用记命令或准备完整需求。比如「报名表经常有人重复报名，先帮我看看怎么回事」。

[下载 v0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0) · [核验与平台支持](docs/management.md#获取和核对) · [从 0.1.2 升级](docs/management.md#从-012-升级)

本版无发布者签名，请核对 SHA-256。

<details>
<summary><strong>安装细节</strong>　多宿主、手动安装与旧版升级</summary>

启用时默认在项目根目录的 `AGENTS.md` 追加简短索引，保留原有约定。完整指引和版本号放在 `evospec/guidance.md`。三个宿主共用这份指引，无需安装 Hook。Claude Code 请使用支持 `AGENTS.md` 的版本。[查看各宿主的接入条件与实测范围](docs/management.md#哪些入口有证据)

**仅在当前项目安装**，适合独立部署或团队共享。

```text
请按以下指南从官方发布页获取并核验 EvoSpec，仅在当前项目中安装并启用，不修改个人配置。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

**同时使用多个 AI 编程工具**，可以一次说清要接入的宿主和权限。

```text
请按以下指南使用官方发布程序为 Codex、Claude Code 和 Cursor 安装 EvoSpec，
在当前项目中启用，允许按需配置用户级 PATH。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

**手动安装**时，从[发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)下载对应程序和 `SHA256SUMS`，按[安装指南](docs/management.md#获取和核对)核验。核验后，在目标项目中用程序完整路径打开交互菜单，可离线操作。

也可从源码构建。以下示例适用于 macOS 和 Linux，需要 Git 和 Go 1.26 或更新的兼容版本。

```sh
git clone --depth 1 --branch v0.2.0 https://github.com/kangapp/EvoSpec.git
cd EvoSpec
go build -mod=readonly -trimpath -buildvcs=false -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

Windows 可将输出文件改为 `./dist/evospec.exe`。构建出的程序已内嵌六个 Skill、共享规范和项目引导。

**从 0.1.2 升级**时，在目标项目中预览更新，核对新增的体验设计能力，让项目引导与关联的 Skill 一起升级。更早的版本请先逐版升级到 0.1.2。更新后建议新开会话。需要保留当前对话时，可以说「请从磁盘重新完整读取 `evospec/guidance.md`，按当前版本继续」。

[AI 安装指南](INSTALL.md) · [手动接入、检查、更新与卸载](docs/management.md)

</details>

## 设计哲学

**让 AI 自主探索，让人决定关键取舍。** 看看同一句「帮我解决重复报名」里，哪一步值得停下来一起想。

> **AI**　小林用同一个手机号给自己和父亲报了名。如果按手机号去重，父亲就没有名额了。这场活动允许代家人报名吗？
>
> **你**　可以。每个人每场只有一个名额，重复提交也要保留原来的备注。

这段[共创示例](evospec/specs/product.md#先看一次真实需求会怎样推进)里，一个反例就能改变设计。你决定谁能报名，AI 在授权内选择实现方式、编写测试、修复问题。验收时再试一次代报名，既核对名额，也看看回执能不能让你一眼认出替谁报了名。

下次增加候补功能时，「家人可以共用手机号」已经有据可查。你们可以直接讨论新的问题，比如有人退出时，谁先补位。

[体验另一项共创示例 · 支付成功率真的跌了 7 个百分点吗？](https://kangapp.github.io/EvoSpec/#start)

## 核心 Skill

直接说你的目标，AI 会按需组合能力。也可以用下面的名称点名调用。

### 探索共创

**「我还没想清楚，先聊聊。」**<br>
[`evospec-explore`](resources/skills/evospec-explore/SKILL.md)　查证假设，找出会改变选择的例子。

### 规格演化

**「把刚才说好的规则写下来。」**<br>
[`evospec-evolve`](resources/skills/evospec-evolve/SKILL.md)　分清决定和建议，写出可验证的预期。

### 变更管理

**「继续上周的需求。」**<br>
[`evospec-change`](resources/skills/evospec-change/SKILL.md)　核对进展、授权和期间发生的变化。

### 体验设计

**「这页用起来有点绕，帮我改一版。」**<br>
[`evospec-design`](resources/skills/evospec-design/SKILL.md)　比较方案，实际试用并精修，也可只给评议。

0.2.0 新增[体验设计与艺术指导](docs/design-cases/README.md)。看看[工单分派后的去向提示](docs/design-cases/tools.md)，或[赠笺上随画而变的题句](docs/design-cases/art.md)。

### 成果验收

**「陪我看看这个版本能不能交付。」**<br>
[`evospec-acceptance`](resources/skills/evospec-acceptance/SKILL.md)　走一遍真实任务，核对证据，处理反馈并复验。

### 一致性审查

**「现在的行为和原来的约定还一致吗？」**<br>
[`evospec-audit`](resources/skills/evospec-audit/SKILL.md)　对照规格、架构与实现，独立审查默认只读。

## Skill 如何协作

只想讨论时，默认不建档。明确的小修复可以直接完成、验证并简记。影响产品规则的正式需求，按需组织共创、技术设计、开发与验收。调用一项能力不会自动改变阶段或授权。

默认在阶段内自主推进，进入下一阶段前由你确认。你也可以提前授权。

> 按照我们确认的方案自主完成开发、测试和修复，完成后邀请我体验。遇到需要我参与的重大决策时再和我讨论，其他工作继续推进。

## 让项目拥有持续演化的记忆

项目知识按需写入 `evospec/`，用 Markdown 维护，和代码一起做版本管理。换会话、换工具或换同事时，都能从同一份记录继续。

```text
evospec/
├── guidance.md        协作指引与版本
├── specs/             已交付规格与验收标准
├── architecture/      实际架构
├── changes/           进行中与搁置的变更
├── archive/           完成或终止的变更
├── decision.md        重大取舍和理由
├── devlog.md          开发时间线
└── backlog.md         经同意保留的想法
```

停用时会移除受管指引，保留项目知识。可以从 EvoSpec 自己的[产品规格](evospec/specs/product.md)、[实际架构](evospec/architecture/overview.md)和[一次已交付的变更](evospec/archive/2026-12-27-0001-design-skill/change.md)看它们怎样配合。

## 开源与品牌

EvoSpec 采用 [Apache License 2.0](LICENSE)。欢迎个人与组织使用、修改、分发并集成到商业或闭源产品中。再分发时请随附许可证，在修改过的文件中显著标明修改，并保留适用的声明。第三方组件沿用各自的许可证。

第三方修改版可沿用 `evospec-*` 和 `evospec/` 等兼容性标识，请说明来源、维护者和主要改动。品牌名称、Logo 与官方身份的使用请参阅[品牌使用规范](TRADEMARKS.md)。

---

<p align="center">
  <a href="#快速开始">开始使用</a> · <a href="docs/management.md">安装管理</a> · <a href="https://github.com/kangapp/EvoSpec/issues">反馈与建议</a>
</p>
