<p align="center">
  <img src="docs/assets/flight.svg" width="100%" alt="EvoSpec · 让 AI 自主探索，让人决定关键取舍。">
</p>

<p align="center">
  <strong>和 AI 一起做产品，从一个还没想清楚的问题开始。</strong>
</p>

<p align="center">
  <a href="#设计理念">设计理念</a> · <a href="#快速开始">安装</a> · <a href="#更新">更新</a> · <a href="#停用与卸载">卸载</a> · <a href="#核心-skill">六项能力</a> · <a href="#使用案例">图文案例</a>
</p>

EvoSpec 是一套开源的规格驱动开发（SDD）工具。它把协作指引和六个 Skill 带进 **Codex、Claude Code 和 Cursor**。你和 AI 一起明确目标，用实际体验检验成果，确认过的规则留在项目里。换会话、换工具或换人，都能接着做。

[官网与使用手册](https://kangapp.github.io/EvoSpec/) · [下载 v0.4.2](https://github.com/kangapp/EvoSpec/releases/tag/v0.4.2) · [安装管理参考](docs/management.md) · [产品规格](evospec/specs/product.md)

<a name="设计哲学"></a>

## 设计理念

**当 AI 能够独立完成越来越多的工作，人应该在哪些时刻参与？**

试想一位图书馆员说「有人重复报名，帮我处理一下」。按借阅卡拦截很容易。可林青和林雨共用家庭卡 032，谁该失去座位？这件事值得先讨论。至于如何找到旧记录、怎样编写回归测试，AI 可以自己判断。

![人提出困难、决定每人每场一席、体验回执并决定交付。AI 在关键决定之间查证、实现和复验。](docs/assets/decisions.svg)

**充分信任 AI。** 给它查看现场、挑战假设和提出新方案的空间。你可以直接委托它选一版，也可以指定实现路径，让它先验证风险。

**渐进式共创。** 一次只讨论会改变选择的问题。看不出区别时，用同一组数据试两种设计。只想聊聊，可以随时停下，默认不建档。

**人决定关键取舍。** 你决定产品方向、重要风险和是否接受交付。正式变更默认在阶段内自主推进，跨阶段前先确认。也可以提前授权到某个明确的终点。

> 按照我们确认的规则完成开发、测试和修复，做到可以试用为止。若要新增读者身份信息，先和我讨论。

**让共识持续演化。** 「每人每场一席」连同家庭卡反例和验收办法一起保存。下次要加候补，直接从「同一人能否既有座位又排候补」谈起。

[深入了解设计理念](https://kangapp.github.io/EvoSpec/philosophy.html) · [直接看读书会案例](#使用案例)

## 快速开始

### 把这段话发给 AI

在 Codex 桌面应用或 CLI、Claude Code CLI、Cursor 编辑器内的 Agent 中打开目标项目。

```text
请帮我安装 EvoSpec，并根据以下安装指南引导我完成配置。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

| 你的选择 | 会发生什么 |
| --- | --- |
| **个人级** · 自己跨项目使用 | Skill 放在个人目录，项目分别启用，其他项目不会自动采用 |
| **项目级** · 团队共享 | Skill 随仓库管理，使用便携程序，不修改个人配置 |
| **同时启用当前项目** | 默认向根目录 `AGENTS.md` 追加索引，把完整指引和版本写入 `evospec/guidance.md` |

可以先装后启用。确认预览中的目录、宿主和文件范围，再决定是否写入。项目启用后新开会话，试着说「我有一个还没想清楚的需求，我们先聊聊，暂时不要改文件」。

### 手动安装与检查

从[发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.4.2)取得适合系统和处理器的单文件程序与 `SHA256SUMS`。**本版未提供发布者签名。** 核实来源并[核对 SHA-256](docs/management.md#获取和核对)，遇到系统阻止先停止。Windows AMD64 仅有编译和静态检查，尚未真机验证。

在目标项目根目录运行程序，可离线使用。菜单选「安装与启用」。也可以按下面的例子为 Codex 安装项目级资源并启用。本文命令里的 `evospec` 代表核验过的程序，未配置 PATH 时换成它的完整路径。

```sh
evospec --version
evospec enable --host codex --scope project --dry-run
```

确认范围后执行，再做只读检查。

```sh
evospec enable --host codex --scope project
evospec check --host codex
```

**可选工具**　默认安装六项核心。在预览中按 `t` 选装影响分析或检验判断，也可以之后从「8 可选工具」单独安装、更新或移除。只装工具无需启用项目。比如只为当前项目安装影响分析，先预览，确认后去掉 `--dry-run` 执行。

```sh
evospec install tools --host codex --scope project --tool impact --dry-run
```

换宿主时将 `codex` 替换为 `claude-code` 或 `cursor`。个人级接入用 `--scope user`。只安装个人 Skill 可用 `evospec install --host codex`。管理 CLI 单独长期安装可用 `evospec install cli --path skip`，不改 PATH。

**怎样知道接入成功？** 先看 `check` 中的引导、Skill 位置、版本和警告。再用目标宿主从项目根开新会话，核对实际加载的指引和使用的能力。手动补读只说明本次会话能用。Claude Code 需支持 `AGENTS.md`，已有 `CLAUDE.md` 时尤其要检查入口。[分宿主排查](docs/management.md#哪些入口有证据)

<details>
<summary>只装在当前项目、多宿主接入与源码构建</summary>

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

**从源码构建**　以下示例适用于 macOS 和 Linux，需要 Git 和 Go 1.26 或更新的兼容版本。

```sh
git clone --depth 1 --branch v0.4.2 https://github.com/kangapp/EvoSpec.git
cd EvoSpec
go build -mod=readonly -trimpath -buildvcs=false -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

Windows 可将输出文件改为 `./dist/evospec.exe`。构建出的程序已内嵌六个核心 Skill、共享规范、项目引导和两项可选工具。

</details>

## 更新

> 请检查当前项目和个人环境的 EvoSpec 版本。用核验过的 0.4.2 程序预览升级，列出受影响的引导、Skill 和手改文件，先不要写入。

**0.4.2 使用离线更新。** 先把新版程序放到旧安装目录之外，用新版完整路径运行 `check` 和下面的命令。直接调用 PATH 中的旧程序或重新安装都不能完成升级。正式 0.4.1 可直接升级，更早版本先[逐版升级](docs/management.md#更早版本)。

按实际情况**选一条**预览。项目引导与关联 Skill 需要配套更新。

| 想更新哪里 | 预览命令 |
| --- | --- |
| 仅个人环境，不动项目 | `evospec update --dry-run` |
| 项目引导与项目内的 Skill | `evospec update --scope project --dry-run` |
| 项目用个人 Skill 或两级都有，且同意更新两边 | `evospec update --scope user --scope project --dry-run` |

从 0.4.1 升级时，六项核心、引导和随附资料一起更新，已选装的受管工具升级到 1.0.1，不自动添加工具或接管手动副本。出现手改或冲突，保留原件，加 `--diff` 查看差异。确认后去掉同一条命令里的 `--dry-run` 执行。再运行 `evospec check`，核对六项能力与引导版本，另开会话。其他项目的引导需分别核对。[处理部分成功和依赖阻塞](docs/management.md#根据结果处理问题)

## 停用与卸载

> 请先只预览停用当前项目的 EvoSpec。再单独列出卸载项目级 Skill 会影响哪些共享入口，保留个人配置和项目知识，等我确认后再执行。

下面是独立操作。先选需要的一项预览，确认影响后去掉 `--dry-run` 执行，再用 `evospec check` 核对。卸载管理程序后可用同版便携程序检查。

| 目的 | 预览命令 |
| --- | --- |
| 当前项目停止自动采用指引，保留 Skill | `evospec disable --dry-run` |
| 移除当前项目的核心与受管工具 | `evospec uninstall --scope project --dry-run` |
| 只移除当前项目的核心，保留工具 | `evospec uninstall skills --scope project --dry-run` |
| 移除个人核心，保留工具和管理程序 | `evospec uninstall skills --scope user --dry-run` |
| 完整退出个人安装，最后移除自安装 CLI | `evospec uninstall --dry-run` |

**升级前检查卸载脚本。** 从 0.4.0 起，`uninstall --scope project` 会同时移除项目受管工具。只卸核心请改用 `uninstall skills --scope project`。两者都保留手动副本和项目引导。彻底退出项目还需停用引导。个人资源可能被多个项目使用，共享索引也可能服务多个宿主。**以上操作都保留项目知识**，请勿直接删除 `evospec/`。停用后旧会话可能仍有指引，请新开会话。[退出与恢复](docs/management.md#停用卸载和恢复)

## 核心 Skill

0.4.2 延续六项核心能力。启用后，直接说目标即可。也可以说「用 EvoSpec 帮我……」或像下文一样点名。未启用时，已安装且能被宿主发现的 Skill 可以按明确委托单独使用。你没有点名时，AI 即使读到 Skill，也应按普通任务处理。

[探索共创](#探索共创) · [规格演化](#规格演化) · [变更管理](#变更管理) · [体验设计](#体验设计) · [成果验收](#成果验收) · [一致性审查](#一致性审查)

![六项能力围绕人与 AI 的共创按需组合](docs/assets/skills.svg)

### 探索共创

**场景**　问题还很模糊，或者已有解法可能挡住正常用户。

> 用 evospec-explore 看看读书会为什么会重复占座。先找能改变判断的例子，只讨论。

AI 查报名记录和实际操作，区分重复点击与家人代报。你决定按人还是按卡分配名额，也可以暂时不做。[用法与示例](https://kangapp.github.io/EvoSpec/explore.html) · [Skill 原文](resources/skills/evospec-explore/SKILL.md)

### 规格演化

**场景**　讨论有了结论，需要让后来的人也能核对条件与例外。

> 用 evospec-evolve 把每人每场一席写进这次变更草稿，附上家庭卡的验收例子。候补还没定。

AI 区分决定、建议和假设，给出可验证的预期。你核对规则边界。交付后再把已验证并获认可的部分合入长期规格。[用法与示例](https://kangapp.github.io/EvoSpec/evolve.html) · [Skill 原文](resources/skills/evospec-evolve/SKILL.md)

### 变更管理

**场景**　换了会话、项目里还有并行修改，或者需求曾经暂停。

> 用 evospec-change 接着做上次的报名改动。先核实当前进展、其他人改了什么，以及我授权到了哪里。

AI 读取变更入口并对照实际成果，列清已完成、待验证与待决定的事。若另一项改动新增了会场，先核实名额按场次还是按会场计算。[用法与示例](https://kangapp.github.io/EvoSpec/change.html) · [Skill 原文](resources/skills/evospec-change/SKILL.md)

### 体验设计

**场景**　功能能用，却让人难以判断结果，或需要从零确定视觉方向。

> 用 evospec-design 改一版重复报名回执，让馆员能确认两位家人的座位。请用手机宽度试排，给我推荐稿。

AI 比较布局和交互，用实际内容渲染、对照并精修。你可以边看边改，也可以限定「只评议，先不要改文件」。[用法与示例](https://kangapp.github.io/EvoSpec/design.html) · [Skill 原文](resources/skills/evospec-design/SKILL.md)

### 成果验收

**场景**　测试通过了，还想知道用户能否完成任务。

> 用 evospec-acceptance 陪我试一次代报名和重复提交。请把已经验证的结果、还要我体验的部分分开。

AI 组织试用、核对覆盖、处理反馈并复验。名额正确而回执仍让人犹豫，这个差距也要保留。是否接受交付由你决定。[用法与示例](https://kangapp.github.io/EvoSpec/acceptance.html) · [Skill 原文](resources/skills/evospec-acceptance/SKILL.md)

### 一致性审查

**场景**　文档说按人去重，第二位使用同一张家庭卡的读者却被拦下。

> 用 evospec-audit 只读核对报名规格、架构、测试和实现。列出证据与影响，暂不修复。

AI 追查差异的来源，区分实现问题、过时记录和证据不足。你选定要修正的范围后，再改动并复核。[用法与示例](https://kangapp.github.io/EvoSpec/audit.html) · [Skill 原文](resources/skills/evospec-audit/SKILL.md)

## Skill 如何协作

小修复可以直接完成、验证并简记。正式需求可以从探索进入规格与设计，再由宿主 AI 自主开发、自测和修复。验收中一旦发现回执不清楚，设计能力可以就地参与。调用新的 Skill 会沿用当前阶段、已有共识和授权。

想单独问「改了会影响谁」或「这个判断可靠吗」，可以选用[两个主动调用的工具](resources/tools/README.md)。[工具包 v1.0.1](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.0.1) 独立分发，默认安装仍为六个 Skill。主程序已内嵌同版工具，支持[离线选装与单独管理](docs/management.md#可选工具)。安装后仍需明确点名使用。

## 使用案例

### 读书会 · 三次提交应该占几席？

**先看原样例。** 馆员依次为林青、林雨、林青报名。两位读者共用家庭卡 032，第一位读者重复占了第三席。

![读书会原样例实拍，林青同时出现在第 1 和第 3 席，林雨在第 2 席](docs/assets/reading-club.png)

**共创对话示意**

> **馆员**　能不能让每张卡只报一次？
>
> **AI**　林青已经报过名，林雨拿同一张家庭卡来报名，也要拦下吗？
>
> **馆员**　林雨可以报。同一位读者在同一场只占一个座位，重复提交时告诉我原座位。

**把决定写成验收例子。** 对相同的三次提交，首版[对照验证记录](evospec/archive/2026-12-26-v0.1/verification/skills.md#用读书会检验验收依据)里有四种结果。

| 方案 | 总席位变化 | 馆员能确认什么 |
| --- | --- | --- |
| 原样例 | 1、2、3 | 林青占了两席 |
| 按卡号去重 | 1、1、1 | 林雨也被误拦 |
| 按人去重，只说失败 | 1、2、2 | 数量正确，原报名是否保留仍不清楚 |
| 按人去重，显示原座位与名单 | 1、2、2 | 林青仍在第 1 席，林雨在第 2 席 |

**继续演化。** 假设下次加候补，先沿用一人一席的规则，再讨论已入座者能否候补。审查时检查去重条件是否仍误用卡号。这部分是后续推演，仓库的[原样例](examples/reading-club/index.html)保留了重复占位行为。

[动手切换四种方案](https://kangapp.github.io/EvoSpec/cases.html#compare)

### 工单交接 · 能撤销，能看出去向吗？

把「分派做得清楚些」交给体验设计时，记得一起看分派后的页面。下面是同一份练习的原稿和试排。

<p align="center">
  <img width="46%" src="docs/design-cases/images/action-1.png" alt="原稿仅有撤销，缺少工单号和接手人">
  <img width="46%" src="docs/design-cases/images/action-2.png" alt="试排保留工单 6726、接手人何悠和撤销操作">
</p>

左图的工单已离开队列，右图保留了单号和接手人。再试一次撤销和搜索，确认新回执没有挤走手头的操作。[看设计取舍](docs/design-cases/action.md) · [图文案例](docs/design-cases/README.md)

### 支付调查 · 两边都是 95%，为什么还差 200 笔？

可以这样委托 AI 探索「先别归因于收银台改版，比较看板和结算的成功订单名单」。在这个合成案例里，模拟补回 600 笔后，两边总数相同，仍各有 100 笔只在一侧出现。

<p align="center"><img src="docs/assets/payment-trial.png" width="540" alt="模拟补记 600 笔，成功率相同，但仍漏记 100 笔并多记 100 笔"></p>

试算只能解释假设。查看原始订单和回执，再决定还有哪些交易需要核对。[从第一条线索开始](https://kangapp.github.io/EvoSpec/investigation.html#start) · [直接试算](https://kangapp.github.io/EvoSpec/investigation.html#trial)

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
