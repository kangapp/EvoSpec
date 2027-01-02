<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/handoff-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/handoff.svg">
  <img src="docs/assets/handoff.svg" alt="EvoSpec · 两只飞鸟衔着同一根线">
</picture>

**这次说定的，下次接着做。** EvoSpec 是一套开源的规格驱动开发（SDD）工具（`v0.5.4`，含工具包 `1.3.0`）。日常先按任务轻重走**最短有效路径**，推进、只读安检与机械保底三层权限分明——AI 在授权内查证、设计、开发与自测，方向、取舍和交付由你拍板；确认过的规则留在 `evospec/` 中，换人、换会话或换工具也能无缝接续。

[安装与启用](#setup) · [四层闭环与最短路径](#workflow) · [三层权限与能力速查](#capabilities) · [5 个高频场景与口诀](#talk) · [只读检查](#check) · [离线更新](#update) · [停用](#disable) · [卸载](#remove) · [项目知识](#memory)　｜　[官网与手册](https://kangapp.github.io/EvoSpec/) · [English](README.en.md)

---

<a name="setup"></a>

## 第一次用，先把这段发给 AI

在目标项目中打开 **Codex 桌面应用或 CLI、Claude Code CLI、Cursor 编辑器内的 Agent**（CLI 另支持 `--host agents` 预设），把下面这段话发给 AI。

```text
请按官方指南安装 EvoSpec，先核验来源和 SHA-256。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
问我选个人级还是项目级，是否在当前项目启用。
预览后等我确认再写入。完成后复查，说明如何在新会话中验证。
```

- **安装在哪里？** 个人级装在自己目录，多个项目可复用；项目级用便携程序把 Skill 放进仓库，便于团队共享且保留个人配置。默认只装 **6 项核心 Skill**（日常已完全够用），预览时可按需另选装工具包 `1.3.0` 的 **5 项独立只读工具**。
- **哪个项目采用？** 启用需要单独决定。默认在当前项目的 `AGENTS.md` 追加轻量索引，完整指引写入 `evospec/guidance.md`（唯一启用标志；未启用项目自动隔离、零打扰）。其他项目需分别启用。
- **怎样算接上了？** 启用后在项目根目录新开会话，先做[只读检查](#check)核实文件与自动加载证据，再挑下方任一[高频场景](#talk)直接试一句。

[EvoSpec 0.5.4](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4) 没有正式发布者签名。SHA-256 只能帮助检查文件是否变化，遇到系统拦截请停止。macOS ARM64 已实测三大宿主；Windows AMD64 已通过 GitHub Actions `windows-latest` 全量单测与离线 CLI 生命周期验证，但尚未在个人 Windows 真机验证下载信誉与宿主加载。[核验来源与平台限制](docs/management.md#获取和核对)

<details>
<summary>偏好手动命令、下载脚本或从源码构建？</summary>

可在[发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4)下载对应系统的单文件程序和 `SHA256SUMS`（或使用 [scripts/install.sh](scripts/install.sh) / [scripts/install.ps1](scripts/install.ps1) 加 `--version v0.5.4` 校验下载便携程序），核对摘要后在项目根目录运行，或执行 `evospec enable --host codex --scope project --dry-run` 预览（亦支持 `--host agents` 预设）。源码构建需 Git 和 Go 1.26 及以上版本。完整步骤见[官网手动安装与核验](https://kangapp.github.io/EvoSpec/guide.html#manual)、[INSTALL.md](INSTALL.md) 和[管理指南](docs/management.md)。

</details>

---

<a name="workflow"></a>

## 设计理念

和 AI 协作最容易走偏的不是代码写不出来，而是需求没谈清就动工、小事被套重流程，或换会话后忘了上次定下的红线。EvoSpec 用四层结构把分工与权限边界划清：

### 四层协作闭环与最短有效路径

```text
第 0 层 · 启用底座
  AGENTS.md（轻量索引）──▶ evospec/guidance.md（唯一启用标志；未启用项目自动隔离零打扰）
                                    │
第 1 层 · 最短有效路径（先按轻重分流，不杀鸡用牛刀）
  ├── 咨询      ──▶ 直接查证回答（不改任何记录）
  ├── 纯探索    ──▶ 只聊不落盘、找反例做小推演（经明确同意才记 backlog.md 或搁置变更）
  ├── 轻量修改  ──▶ 普通小修/明确缺陷：直接改 ──▶ 补测验证 ──▶ evospec/devlog.md 简记一行
  └── 正式变更（阶段内自主，跨阶段先确认；支持一句提前授权到终点）
        ① 共创 ──▶ ② 技术方案设计(可选·核五红线) ──▶ ③ 开发实施 ──▶ ④ 成果验收 ──▶ ⑤ 归档
            │                      │                     │              │            │
第 2 层 · 推进层（默认安装）  6 项核心 Skill 按缺口动态组合（不绑阶段，调用本身不改阶段或授权）＋ 6 份幕后共享规范
第 3 层 · 只读安检层（选装）  5 项独立工具（工具包 1.3.0，仅点名触发，严格只读零副作用）
                                    │
第 4 层 · 机械保底层（CLI）   evospec check knowledge │ check changes │ hook reminder（确定性扫描，不调模型、不改知识库）
```

### 怎么分流：最短有效路径一览

| 路径 / 环节 | 适用情况与目标 | 常用能力（按缺口组合） | 读写什么（代码与 `evospec/`） | 何时需你拍板 |
| --- | --- | --- | --- | --- |
| **咨询** | 查现状、读规则、问概念 | 日常指引直接回答（可点名 `challenge`） | 只读查证，**不改任何记录** | 无需审批 |
| **纯探索** | 想法未成形，找反例做小推演 | `explore`（可点名 `sharpen` / `challenge`） | **默认只聊不落盘**；明确同意留存才记 `backlog.md` 或建搁置变更 | 是否值得继续、要不要留存 |
| **轻量修改** | 普通小修、明确缺陷 | 仅靠 `guidance.md` 直改验证；撞旧决定即停 | 改代码与回归测试，在 `devlog.md` 简记一行；**不建正式变更** | 常规零打扰；**撞 `decision.md` 红线先停手问你** |
| **正式变更 · ① 共创** | 对齐目标、原型与验收草稿 | `explore`、`design`、`evolve`、`change`（可选 `sharpen`） | 草稿留在 `evospec/changes/`，**暂不动长期 `specs/`** | 旅程预览确认后原地定稿（**定稿不授权实施**） |
| **正式变更 · ② 技术方案设计** | 实现路径有取舍或涉高风险 | `change`、`evolve`（可选 `impact`、`challenge`） | 记方案与取舍；长期重大决定记入 `decision.md`（`D-xxxx`） | 路径清晰可经同意跳过，但**跳过前仍须核对五类不可逆红线**¹ |
| **正式变更 · ③ 开发实施** | 授权内编码、补测、自检与修复 | `change`、`design`（合前可选 `impact` / `design-check` / `review`） | 改代码与回归测试，按切片刷新 `change.md`；安全独立部分可提前试用 | 改变承诺或范围前先获准；**支持一句提前授权到终点**² |
| **正式变更 · ④ 成果验收** | 沿真实用户旅程核验交付质量 | `acceptance`（可配 `audit` / `design-check` / `review`） | **只读评价不改文件**；严分 AI 实测 / 替代模拟 / 用户感受 / 交付决定 | 决定哪些阻断项先修、是否明确认可交付 |
| **正式变更 · ⑤ 归档** | 沉淀已验证共识，闭合本次变更 | `evolve`、`change`（收口跑 `check knowledge`） | 语义三方合入 `specs/`、更新 `architecture/`、`change.md` 摘录认可原话移入 `archive/`、追加 `devlog.md` | **仅在你明确认可交付后归档**；未经授权不自动 `git commit` |

> ¹ **五类不可逆红线**（跳过技术设计前仍须核对）：不可逆数据迁移、契约/兼容破坏、新增外部服务或持续费用、隐私安全与用户控制权变化、显著推高维护或回退成本。  
> ² **提前授权示例**：*「按定稿范围做到能试用，包括开发、补回归测试和自修；要改验收标准或触及不可逆红线再停下问我。」* 换会话或换宿主不撤销授权，新限制立即生效。

### 三条核心原则

- **给 AI 探索的空间**：不把需求拆成固定问卷；AI 先查现场、找反例，在授权内自主设计、开发与自测。
- **人只定关键取舍**：方向、边界、红线例外和是否接受交付由你拍板；小修直接完成并简记，正式变更按授权推进。
- **共识随项目演化**：验收以真实路径为准，确认交付后的规则才经三方合并沉淀进 `evospec/specs/`，下次迭代直接从变化谈起。

[完整设计理念](https://kangapp.github.io/EvoSpec/philosophy.html) · [图文案例](https://kangapp.github.io/EvoSpec/cases.html)

---

<a name="capabilities"></a>

## 三层权限边界与能力速查

### 01 推进层 · 6 项核心 Skill（默认安装，按缺口动态组合）

[六个核心 Skill](resources/skills) 不与变更阶段一对一绑定；**调用本身不改变阶段、状态或授权**，局部复用后自然接回原流程。

| 核心 Skill | 解决什么缺口 | 核心效果 | 读写影响与边界 |
| --- | --- | --- | --- |
| [`evospec-explore`](https://kangapp.github.io/EvoSpec/explore.html) 探索共创 | 想法模糊、前提存疑或方案代价高 | 拆穿隐含前提，只抛 1～2 个改方向的分歧与互斥方案，用一手材料与反例推演 | **独立探索只聊不落盘**；正式共创按授权维护 `changes/` 草稿 |
| [`evospec-design`](https://kangapp.github.io/EvoSpec/design.html) 体验设计 | 新建页面、存量改造、局部调稿或交互选型 | 按 5 类设计委托分流，先验预设交互与局部试排，做三帧实证（桌面/375px/操作后）与模板病灶快查（含 8 篇专题） | **只请评议时只读**；试排与改稿仅在授权范围内写入 |
| [`evospec-evolve`](https://kangapp.github.io/EvoSpec/evolve.html) 规格演化 | 共识难复验、老代码补规格或并行合入冲突 | 写成可检验规则与带编号/最低可信验证边界的 AC，支持存量局部实证补建与交付三方合入（保并行、剔未验、清旧腐） | 在途只写 `changes/`，**仅合入已验证且获认可部分**进 `specs/` |
| [`evospec-change`](https://kangapp.github.io/EvoSpec/change.html) 变更管理 | 建档、跨会话接续、并行协调、搁置恢复或归档 | 接续必做三方快速核对（`change.md` × Git 实测 × 有效授权终点），统筹生命周期与归档 | **只问进展时严格只读**；归档未经授权不自动 `git commit` |
| [`evospec-acceptance`](https://kangapp.github.io/EvoSpec/acceptance.html) 成果验收 | “单测全绿但真实旅程卡死”的交付错觉 | 亲跑端到端与出错恢复反例、设交付硬闸门、不剧透难点，严分实测/模拟/感受/决定 | **只读评价不改文件**；由你决定先修哪些缺口或认可交付 |
| [`evospec-audit`](https://kangapp.github.io/EvoSpec/audit.html) 一致性审查 | 规格、架构、测试与实际行为长期漂移 | 系统核对承诺与实际差异，分清代码 Bug、文档过时与证据不足 | **默认严格只读**，先交报告；获批后只修选定范围并复核 |

### 02 只读安检层 · 5 项独立工具（工具包 `1.3.0`，选装 · 点名触发 · 严格只读）

[工具包 1.3.0](resources/tools/README.md) 随 CLI 携带但**默认不装**，遇到具体卡点可[按需单独选装](docs/management.md#可选工具)。装好后**仅在明确点名时执行，全程严格只读——不改源码、不改 `evospec/`、不推进阶段或扩大授权**。

| 独立工具 | 什么时候点名它 | 介入效果与输出 | 运行前提与降级 |
| --- | --- | --- | --- |
| `evospec-sharpen` 想法翻译 | 口语想法说不全、怕 AI 脑补偏题 | 结合当前项目现场翻成一屏「意图确认稿」（换框对比 + 2～4 关键边界 + 1～3 待确认点） | 纯文本零依赖 |
| `evospec-impact` 影响分析 | 拿不准改动会伤到谁、旧数据或下次读取 | 沿下游使用者与下一次操作追查连带影响，支持可复跑对照与回归断言 | 常规对话可用；增强脚本需 Python 3 |
| `evospec-challenge` 检验判断 | 结论听着顺但怀疑证据不够或有盲区 | 专找「现有证据全过但用户目标仍失败」的最小反例，界定结论成立条件 | 常规对话可用；增强脚本需 Python 3 |
| `evospec-design-check` 界面体检 | 网页改完怕有对比度、溢出、触屏死角或 AI 模板味 | 零 npm 依赖多视口 DOM/CSS 体检（`1280×800` / `375×812` / `320×568` + `--click`），严分 `errors` 硬底线与可保留 `signals` | 需 Node.js 22+ 与 Chrome/Chromium/Edge；缺环境诚实降级静态核查 |
| `evospec-review` 变更红队复核 | 合并/验收前怕破约、扩围或假绿灯测试 | 对照 `decision.md`、`specs/`、`change.md` 与 `git diff`，做历史红线 / 测试真实性（反假绿灯） / 工程高危边界三维核查并附文件行号 | 纯文本零依赖，复跑测试后零残留 |

### 03 机械保底层 · 3 个 CLI 只读命令 + 6 份幕后共享规范

以下 CLI 命令纯确定性本地扫描，**不调用模型、不修改知识库**：

| CLI 命令 | 做什么 | 常见时机 |
| --- | --- | --- |
| `evospec check knowledge` | 检查 `evospec/` 相对链接与锚点断链、AC 与 `D-xxxx` 全局撞号（兼容分卷）、归档时间线覆盖与软链/FIFO 安全 | 归档交付前后、大改文档后 |
| `evospec check changes` | 一屏汇总 `evospec/changes/*/change.md` 所有在途变更的阶段与状态态势 | 隔周复工、多变更并行排期时 |
| `evospec hook reminder` | 已启用项目输出一行轻量恢复提醒，未启用静默退出 `0` | 供用户自配宿主 Hook，防新会话漏读指引 |

<details>
<summary>展开：幕后 6 份共享规范（references/shared/，由核心 Skill 按需直查，无需手动调用）</summary>

同版 6 项核心 Skill 共用 `references/shared/` 下 6 份底层规范，复杂判断按需查阅：

- `authority.md`：定稿、提前授权边界与跨阶段推进判定
- `knowledge.md`：知识归属、切片架构与归档落位
- `criteria.md`：可复验验收标准写法、AC 编号与最低可信验证边界
- `evidence.md`：实测/模拟/感受区分、反假绿灯与复验有效性
- `decisions.md`：`D-xxxx` 重大决策记录、补充与替代关联
- `consistency.md`：差异核对、并行变更语义三方合并与撞号处理

</details>

---

<a name="talk"></a>

## 5 个高频场景最佳体验（直接抄作业）

### 一张口诀表：你此刻什么感觉 → 怎么开口

| 你此刻什么感觉 | 直接这样开口 | 谁来接手 |
| --- | --- | --- |
| 话到嘴边说不全、怕 AI 脑补 | “用 `evospec-sharpen` 结合项目现场帮我翻成一屏意图确认稿，先别改文件。” | `sharpen`（选装只读） |
| 想法还散、拿不准值不值得做 | “先和我聊聊，找出最可能行不通的条件和验证办法，别改文件。” | `explore`（核心） |
| 刚聊完，怕落地走样 | “把说定的写成带编号和反例的验收草稿，没定的单列，先给我看。” | `evolve`（核心） |
| 界面看着别扭或想比方案 | “用眼前内容试两版布局，用同一项任务对比，等我选完再调。” | `design`（核心） |
| 网页改完了怕有硬伤或模板味 | “用 `evospec-design-check` 体检 `dist/index.html`，先只给报告。” | `design-check`（选装只读） |
| 动大规则、改完怕伤下游或假绿灯 | “用 `evospec-impact` 查下游读取，再用 `evospec-review` 做红队复核，先别改代码。” | `impact` + `review`（选装只读） |
| 隔周换会话、多线并行接续 | “核对 `change.md`、Git 现场和这期间并行改动，授权停在哪？先别动文件。” | `check changes` → `change`（核心） |
| 结论听着顺但心里发毛 | “用 `evospec-challenge` 找测试全过但目标仍失败的最小反例。” | `challenge`（选装只读） |
| 老模块文档、测试和代码对不上 | “只读核对规格、架构和实际行为，分清代码偏差、文档过时和盲区，先别修。” | `audit`（核心默认只读） |
| 准备验收、判断是否能交付 | “沿真实用户路径走一遍并试一次出错恢复，分开报实测、模拟和未测项。” | `acceptance`（核心） |

### 场景 1 · 模糊前端改版（`sharpen` → `design` → `design-check` → `acceptance`）· [完整图文案例](https://kangapp.github.io/EvoSpec/cases.html#schedule)

> 后台值班排班页想改「拖拽调班」，怕直接让 AI 写代码既漏边界又做歪成窄屏灾难或 AI 模板脸。

```text
用 evospec-sharpen 先帮我翻译和补全一下想法：后台值班排班页想改成拖拽调班，
不想跳走也别用大弹窗挡死名单，改完还能一眼看出动过哪条。先结合现有代码给我一屏意图确认稿，别改文件。
```

- **接力与避坑**：意图确认后由 `evospec-design` 验出窄屏拖拽摩擦并试排同屏主从工作台、做桌面/375px/操作后三帧实证；改完点名 `evospec-design-check` 抓出肉眼易漏的对比度与窄屏缩放硬伤，最后经 `evospec-acceptance` 走真旅程验收。

### 场景 2 · 核心规则变更 + 一句提前授权 + 双红队兜底（`explore` → `evolve` → `change` → `impact` + `review` → `acceptance` → `check knowledge`）· [完整图文案例](https://kangapp.github.io/EvoSpec/cases.html#club)

> 活动报名支持「家人共用手机号代报」，既不想每步被打断，又怕伤下游旧脚本或写出 mock 假绿灯测试。

```text
活动报名想支持家人共用手机号代报。先别改代码，帮我拆出最容易翻车的 1～2 个前提和反例，
写成带编号和最低可信验证边界的验收草稿；等我定稿后，我再一句授权做到可试用。
```

- **接力与避坑**：定稿后一句提前授权（*「按定稿范围做到可试用，含开发、补回归测试和自修；合并前用 `evospec-impact` 和 `evospec-review` 只读复核，要改验收标准或触及不可逆红线先问我」*），提前拦下旧统计脚本静默覆盖与浅断言测试；认可交付后三方合入归档，再跑 `evospec check knowledge` 扫清断链与撞号。

### 场景 3 · 隔周换会话 + 多变更并行接续（`check changes` + `hook reminder` → `change` → `evolve`）· [完整图文案例](https://kangapp.github.io/EvoSpec/cases.html#resume)

> 功能做了一半放了一周，换了新会话且同事合并了并行改动，本地还有未提交的半成品。

先在终端跑 `evospec check changes` 1 秒看全局在途态势，再在新会话发给 AI：

```text
请从 evospec/ 记录里找出上次停在哪儿，对照当前 Git 现场和这期间其他已交付改动，
做一次只读三方核对：哪些决定还能沿用、未提交改动怎么处置、有效授权停在哪儿？先别动文件。
```

- **接力与避坑**：`evospec-change` 只读对账 `change.md` × Git 脏现场 × 授权终点并给出未提交代码的去留选项；后续归档由 `evospec-evolve` 做语义三方合入，保住同事并行已交付的规则。

### 场景 4 · 心里发毛单点打假 / 老模块系统排雷（`challenge` 或 `audit`）· [完整图文案例](https://kangapp.github.io/EvoSpec/cases.html#audit)

> 怀疑“单测全绿=彻底解决并发覆盖”太乐观，或接手老模块前想摸清规格与代码到底偏了多少。

```text
用 evospec-challenge 检验「单测全绿说明并发覆盖已彻底解决」这个判断。
专找现有测试全过但用户目标仍失败的最小反例，标清原始证据和成立条件，先别改代码。
```

- **接力与避坑**：单点压测用 `evospec-challenge` 找最小反例；老模块系统排查用 `evospec-audit` 先拿只读偏差报告（分清代码 Bug、文档过时与证据不足），你圈定范围后再定向修正并复核。

### 场景 5 · 紧急小修起步 + 撞红线自动刹车（轻量修改 → 必要时升级正式变更）· [完整图文案例](https://kangapp.github.io/EvoSpec/cases.html#export)

> 报障“导出按钮连点会重复发请求”，只想直接修好简记，但怕不知不觉破坏旧决定。

```text
修一下导出按钮重复点击发两次请求的问题，补上回归测试并在 evospec/devlog.md 简记一行即可，不用建正式变更；
如果发现和已有 decision.md 或规格承诺冲突，先停手告诉我旧理由和后果。
```

- **接力与避坑**：普通小修仅靠 `guidance.md` 零摩擦直达；若查出冲突既有决策（如旧决定明确允许不同筛选条件并行导出），AI 自动刹车报后果，绝不擅自折中硬改。

<details>
<summary>展开：11 项单点起手话术速取（6 核心 Skill + 5 独立只读工具）</summary>

- **理清想法（`evospec-explore`）**：`我还说不清这个想法能帮到谁。先和我聊聊，找出一个最可能让它行不通的条件，告诉我怎么验证。先别改文件。`
- **整理规则（`evospec-evolve`）**：`把刚才说定的事写成验收草稿。每条都写清起点、动作和能看到的结果，再挑一个容易误判的例外。没定的单列，先给我看。`
- **接着上次做（`evospec-change`）**：`请从项目记录里找出上次停在哪儿，对照这期间的改动。哪些决定还能沿用，哪些地方得重新谈？先别动文件。`
- **对比界面（`evospec-design`）**：`用眼前这页的内容，试一版方便快速浏览的布局，再试一版方便逐项核对的。用同一个任务比较，等我选。`
- **走一遍验收（`evospec-acceptance`）**：`按这轮的验收约定，从用户第一次进入开始，带我走到看见结果。中途试一次出错再继续。实测、模拟和还没试到的分开说，等我决定是否接受。`
- **只读查差异（`evospec-audit`）**：`只读核对这轮涉及的规格、测试和实际行为。哪里对不上？请标出依据和影响，分清实现偏差、记录过时和证据不足，先别修。`
- **翻译想法（`evospec-sharpen`）**：`用 evospec-sharpen 帮我翻译和补全一下想法：列表里点一项想直接看和改详情，不想跳走也不想弹窗挡死列表，改完关掉还要能一眼看出刚动过哪条。`
- **分析影响（`evospec-impact`）**：`用 evospec-impact 看看这轮改动会影响哪些现有用法。对照改前改后，尤其看下一次打开时会有什么不同，先别改项目。`
- **挑战判断（`evospec-challenge`）**：`用 evospec-challenge 检验刚才的结论。找一个能推翻它的反例，对照原始证据，告诉我在哪些条件下还能相信这个判断。`
- **体检界面（`evospec-design-check`）**：`用 evospec-design-check 体检一下 dist/index.html，核对桌面和窄屏的对比度、溢出、触屏死角与 AI 模板味信号，先只给报告。`
- **红队复核（`evospec-review`）**：`用 evospec-review 对当前未提交改动做一次只读变更红队复核，对照 decision.md 和验收标准检查有无破约、假绿灯测试或高危隐患，先别改代码。`

</details>

---

<a name="manage"></a>

## 管理已有环境

在目标项目中，把需要的那一段发给 AI。EvoSpec CLI 只管理环境与只读检查。[官网安装与管理手册](https://kangapp.github.io/EvoSpec/guide.html) · [安装指南](INSTALL.md) · [手动命令与恢复](docs/management.md)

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

CLI 不在线自更新。个人资源可能供多个项目使用，其他项目的引导要分别核对。从受支持的旧版升级时，已选装的受管工具升至 `1.3.0`；若跨版引入了旧版未携带的新可选工具，更新预览会给出非阻塞提示与补装命令，但默认不自动安装。只看到 CLI 新版本，还要核对引导和六项核心。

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

---

<a name="memory"></a>

## 下次从哪里继续：`evospec/` 项目知识

项目根的 `evospec/` 用纯 Markdown 与代码一起做版本管理，停用和卸载均会保留。换人、换会话或换工具后，先从对应 `change.md` 核实进展、授权和下一步，再对照实际改动。

- `evospec/guidance.md`：项目协作指引与当前采用的发布版本（唯一启用标志）。
- `evospec/changes/`：进行中与搁置的变更；正在讨论的规则、原型与验收依据留在这里。
- [evospec/specs/](evospec/specs/product.md)：只合入已验证且你认可交付的长期规则与验收标准。
- [evospec/architecture/](evospec/architecture/overview.md)：随实现更新的系统结构与部署差异。
- [evospec/decision.md](evospec/decision.md)：重大取舍、背景和理由（`D-xxxx`），便于判断今天是否仍适用。
- [evospec/archive/](evospec/archive/) · [evospec/devlog.md](evospec/devlog.md) · `evospec/backlog.md`：已完成或终止的历史、开发时间线（含轻量修改简记）和经同意保留的后续想法。

[协作理念](https://kangapp.github.io/EvoSpec/philosophy.html) · [图文案例](https://kangapp.github.io/EvoSpec/cases.html) · [Apache License 2.0](LICENSE) · [品牌使用规范](TRADEMARKS.md) · [反馈建议](https://github.com/kangapp/EvoSpec/issues)
