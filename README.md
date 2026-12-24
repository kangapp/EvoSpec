<p align="center">
  <img src="docs/assets/banner.png" width="100%" alt="EvoSpec · Agent Skills for Spec-Driven Development">
</p>

<h1 align="center">让 AI 自主探索，让人决定关键取舍</h1>

<p align="center">
  EvoSpec 是一套用于规格驱动开发（SDD）的 Agent Skills，适用于 Codex、Claude Code 和 Cursor。<br>
  你和 AI 一起把关键决定写成产品规则，让开发、验收和下一次迭代都有据可查。
</p>

<p align="center">
  <a href="https://kangapp.github.io/EvoSpec/#start">在线体验</a> · <a href="#快速开始">快速开始</a> · <a href="#八项专业探索">专业探索</a> · <a href="#五个核心-skill">核心 Skill</a> · <a href="#组合使用">组合使用</a> · <a href="docs/development.md">开发与迭代</a> · <a href="docs/faq.md">日常速查</a>
</p>

<a name="能力全景"></a>

从一句描述、一份资料或一个仓库开始。13 项 Skill 都可以独立使用，也可以让 AI 根据任务选择组合。只想弄懂一个问题，随时可以停在讨论阶段。

| 你想做什么 | 从这里开始 |
| --- | --- |
| **深入理解**，沿线索查证，分清事实、推测和未知 | [提炼术语](docs/exploration.md#领域认知) · [读懂仓库](docs/combinations.md#接手陌生项目) · [排查异常](docs/combinations.md#调查指标异常) |
| **共同创造**，你决定关键取舍，AI 在授权内实现和验证 | [从零开始](docs/development.md#新项目) · [给现有项目加功能](docs/development.md#存量项目) · [验收成果](docs/development.md#验收与复验) |
| **持续演化**，把决定和验收依据留在项目里，换会话也能接着用 | [恢复工作](docs/development.md#暂停与恢复) · [复用项目知识](#持续演化) · [开始下一轮迭代](docs/development.md#下一轮迭代) |

## 快速开始

[首次安装](#首次安装) · [更新版本](#更新版本) · [停用与卸载](#停用与卸载)

在 Codex、Claude Code 或 Cursor 中打开目标文件夹，选下面一段请求发给 AI。只想先看效果，可以[打开免安装演示](https://kangapp.github.io/EvoSpec/#start)。演示使用合成数据，可离线下载，不连接 AI。

### 首次安装

默认在个人环境安装管理程序和 13 项 Skill，仅在当前项目写入协作引导。[0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0) 未提供发布者签名，请先查看[核验方法与平台限制](docs/management.md#获取和核对)。只想装几项，见[其他安装方式](docs/getting-started.md#其他安装方式)。

```text
请按以下指南从官方发布页获取并核验 EvoSpec，完成安装，启用当前项目，允许按需配置用户级 PATH。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

**第一次提问。** 安装后确认项目路径和启用结果，在同一文件夹新开会话。可以[按手头的任务选择练习](docs/getting-started.md#选择第一次体验)，也可以直接试这道无需材料的题。

```text
用 evospec-business 解释一笔外卖订单。午餐 30 元，用了 5 元券。
从下单到送达，顾客、商家、骑手和平台分别做了什么？
如果平台出 3 元、商家出 2 元，顾客要多付吗？只讨论，不写文件。
```

你应该能看清四方分工，以及为什么顾客的餐费仍为 25 元，商家实际到账却还要看佣金等条件。[继续练习，换个会话再问部分退款 →](docs/getting-started.md#换个会话试试)

### 更新版本

EvoSpec 0.2.0 需要用新版程序执行更新。下面的请求只更新个人安装，保留已选的 Skill。

```text
请按以下指南检查已安装的 EvoSpec 版本和官方最新正式版。
如有新版，从官方发布页下载并核验，用新版程序先预览再更新个人环境。
保留自定义配置，遇到冲突先停下说明。完成后核对版本和已安装的 Skill。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
```

- **也要更新当前项目**　可追加“同时预览并更新当前项目已有的 Skill 和协作引导”。[查看手动更新方法](docs/management.md#长期安装path-与更新)
- **从 0.1.0 升级**　原五项会保留。想用全部 13 项，可追加“升级后为当前工具的个人环境增装八项专业探索”。[查看按需增装方法](docs/management.md#020-按需接入)

更新后在同一项目新开会话。

### 停用与卸载

**只停用当前项目**，保留已安装的 Skill，其他项目仍可使用。

```text
请按以下指南预览并停用当前项目的 EvoSpec 协作引导。
保留已安装的 Skill、管理程序、项目知识和其他配置。完成后检查停用结果。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
```

**卸载个人安装**会影响共用这些 Skill 的工具和项目。下面的请求会先列出影响范围，等你确认后再移除。

```text
请按以下指南预览卸载个人环境中的 EvoSpec Skill 和管理程序。
列出受影响的工具和共享位置，等我确认范围后再卸载并核对结果。
保留各项目的引导、项目级 Skill、evospec/ 目录和自定义内容。
https://github.com/kangapp/EvoSpec/blob/master/docs/management.md
```

如需一并移除项目级 Skill，见[停用、卸载和恢复](docs/management.md#停用卸载和恢复)。

## 如何使用 EvoSpec

在已启用的项目里直接描述任务即可。在项目外，默认请点名 EvoSpec 或已安装、当前工具可见的 Skill。下面都是可以发给 AI 的自然语言。

| 用法 | 示例 |
| --- | --- |
| 交给 AI 选择 | 用 EvoSpec 查查这笔退款为什么还没到账。 |
| 指定一项 | 用 evospec-domain 解释退款、撤销和冲正，分别举例。 |
| 指定组合 | 结合 evospec-data 和 evospec-metrics，核对退款报表的分母和去重方式。 |
| 调整范围 | 先只看本周的数据，找出最值得核实的一处差异就停。 |
| 授权连续推进 | 按已确认的方案完成设计、开发和测试。权限变化先问我，做到我能验收为止，暂不发布。 |

日常小修改可以直接做。指定 Skill 本身不授权改动项目或发布。[如何确认工具实际用了哪些 Skill](docs/getting-started.md#如何确认用上了-evospec) · [调整深度、只读、导出报告等常用说法](docs/faq.md#常用说法)

<a name="深入理解"></a>

## 八项专业探索

下面的例句适用于已启用的项目。点击名称查看完整请求、可展开的成果示例和常用搭配。

| Skill | 试着这样问 | 你能得到什么 |
| --- | --- | --- |
| [业务全景](docs/exploration.md#业务全景)  `evospec-business` | 订单取消后商家仍收到钱，谁承担这笔费用？ | 角色、资金流与补偿条件 |
| [领域认知](docs/exploration.md#领域认知)  `evospec-domain` | 从这份手册里提炼行业术语，标出团队自己的叫法。 | 附原文和辨析的术语表 |
| [产品全景](docs/exploration.md#产品全景)  `evospec-product` | 根据页面截图，用户离开后怎样找到导出的文件？ | 操作路径、断点和体验风险 |
| [技术架构](docs/exploration.md#技术架构)  `evospec-architecture` | 从仓库找出订单服务依赖谁，哪些调用要同步等待？ | 模块关系、运行方式与设计取舍 |
| [数据全景](docs/exploration.md#数据全景)  `evospec-data` | 订单和商品明细合并后，为什么销售额翻倍了？ | 数据来源、每行含义与重复计数位置 |
| [指标全景](docs/exploration.md#指标全景)  `evospec-metrics` | 两个地区续费率都降了，整体为什么还会涨？ | 计算口径与变化分解 |
| [执行链路](docs/exploration.md#执行链路)  `evospec-trace` | 沿这笔退款的记录查，最后能确认到哪一步？ | 事件时间线、关键耗时与证据缺口 |
| [历史演进](docs/exploration.md#历史演进)  `evospec-history` | 导出上限当初为什么加？哪些理由今天还成立？ | 版本变化、决策依据与适用范围 |

<a name="共同创造"></a>

## 五个核心 Skill

按当前任务挑一项就能开始。已有可用成果时可以直接验收，有待讨论的想法也可以只做共创。[跟着一个功能走完 SDD 开发与迭代 →](docs/development.md)

| Skill | 试着这样说 | 你能得到什么 |
| --- | --- | --- |
| [探索共创](docs/collaboration.md#探索共创)  `evospec-explore` | 帮我比较显示导出进度和保留下载记录两种方案，先讨论。 | 方案取舍、推荐与待决问题 |
| [规格演化](docs/collaboration.md#规格演化)  `evospec-evolve` | 把已确认的下载权限写成规格草稿，补上越权用例。 | 产品规则与可验证的验收标准 |
| [变更管理](docs/collaboration.md#变更管理)  `evospec-change` | 找到上次搁置的导出需求，核对进展和恢复条件。 | 当前状态、授权范围与下一步 |
| [成果验收](docs/collaboration.md#成果验收)  `evospec-acceptance` | 带我试一次隔天下载，说明哪些情况还没验证。 | 实际体验、反馈和复验结果 |
| [一致性审查](docs/collaboration.md#一致性审查)  `evospec-audit` | 只读核对各端下载权限是否符合已交付规格。 | 偏差、证据、影响与修正建议 |

<a name="skill-如何协作"></a>
<a name="从一个问题到一次产品迭代"></a>

## 组合使用

**先提任务，再按需要增加视角。** 下表列出常用搭配。只想查清一个问题时，证据够用就可以停。

| 场景 | 可以这样组合 |
| --- | --- |
| [接手陌生项目](docs/combinations.md#接手陌生项目) | 业务全景理清分工，产品全景还原用户操作，技术架构定位实现 |
| [追查线上问题](docs/combinations.md#追查一次故障) | 执行链路定位中断点，技术架构解释依赖，历史演进核实近期变化 |
| [评估功能改造](docs/combinations.md#评估改造影响) | 产品全景找受影响的入口，业务全景核对规则，技术架构检查依赖 |
| [把共识写成规格](docs/combinations.md#把共识写成规格) | 探索共创解决分歧，规格演化把已确认的决定写成验收用例 |
| [从需求到交付](docs/combinations.md#从需求到交付) | 变更管理接续进展，按需共创和修订规格，成果验收组织体验与复验 |

例如，把调查发现带回产品设计，可以这样提问。

```text
用 EvoSpec 帮我改进对账看板。看板和结算各有 9,500 笔成功订单，
但双方各有 100 笔只出现在自己的名单里。
先算清有多少笔待核对，再和我比较两种提示方式。
我选定方案后，在对话里整理验收标准。先不写文件或代码。
```

数据全景能核实两组差异合计 200 笔。探索共创帮你决定首页展示什么，规格演化把“总数相同但名单不同”保留为验收用例。[查看 12 种场景的组合用法 →](docs/combinations.md)

<a name="让项目拥有持续演化的记忆"></a>

## 持续演化

独立探索默认留在对话里。要让团队或下次会话复用，可以明确选择留存范围。正式变更会记录进展，确认交付后同步长期规格并归档。

| 什么时候 | 可以这样说 |
| --- | --- |
| 只想下次接着查 | 把这次对账的依据、未解问题和下一步留在 `evospec/explorations/`，不保存订单明细。 |
| 需要长期复用 | 在 `evospec/metrics/` 维护支付成功率的口径和来源。试算结果单独标明。 |
| 换会话或工具 | 读取已有支付对账规格和决定，评估哪些能用于退款。先核实一笔支付能否分次退款。 |

新会话需要能读取这些资料。[查看项目知识目录与接续示例](docs/knowledge.md)

<a name="亲手试一次"></a>
<a name="evospec-自己也在使用-evospec"></a>

## 实际成果与完整案例

| [综合探索成果](https://kangapp.github.io/EvoSpec/) | [共创看板原型](https://kangapp.github.io/EvoSpec/prototype.html) |
| --- | --- |
| [![调查演示截图，结算下降一个百分点，看板下降七个百分点](docs/assets/payment-investigation.png)](https://kangapp.github.io/EvoSpec/) | [![原型截图，展开两个 95% 背后的 200 笔差异](docs/assets/payment-prototype.png)](https://kangapp.github.io/EvoSpec/prototype.html) |
| [试算补记 600 笔](https://kangapp.github.io/EvoSpec/#trial)，检查总数和名单是否都一致。 | 展开「200 笔待核对」，查看两组订单各查什么。 |

- **真实开发记录** · [我们如何使用 EvoSpec 开发 EvoSpec](docs/building-evospec.md)，从用户反馈追到产品决定、规格和复验。
- **合成练习** · [支付调查与产品设计](docs/payment.md) · [星帆巡演与排班推演](docs/exploration.md#换一个陌生项目)。

## 更多文档

- **开始与维护** · [首次使用](docs/getting-started.md) · [日常速查与常见问题](docs/faq.md) · [安装、更新与卸载](docs/management.md)
- **查找用法** · [专业探索](docs/exploration.md) · [核心 Skill](docs/collaboration.md) · [组合使用](docs/combinations.md)
- **推进项目** · [SDD 开发与持续迭代](docs/development.md) · [项目知识与接续](docs/knowledge.md)

## 开源与品牌

EvoSpec 采用 [Apache License 2.0](LICENSE)。欢迎个人与组织使用、修改、分发并集成到商业或闭源产品中。再分发时请随附许可证，在修改过的文件中显著标明修改，并保留适用的声明。第三方组件沿用各自的许可证。

第三方修改版可沿用 `evospec-*` 和 `evospec/` 等兼容性标识，请说明来源、维护者和主要改动。品牌名称、Logo 与官方身份的使用请参阅[品牌使用规范](TRADEMARKS.md)。

---

<p align="center">
  <img src="docs/assets/logo.png" width="64" alt="EvoSpec 折纸 E"><br>
  <strong>让 AI 充分发挥创造力，让人始终参与创造。</strong>
</p>

<p align="center">
  <a href="#快速开始">开始使用 EvoSpec</a>　·　<a href="docs/combinations.md">组合使用</a>　·　<a href="docs/management.md">安装管理</a>　·　<a href="https://github.com/kangapp/EvoSpec/issues">反馈与建议</a>
</p>
