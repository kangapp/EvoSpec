# EvoSpec · 产品规格

**当前交付版本为 [0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)。** 用户于 2026-12-24 确认交付。查看[开发时间线](../devlog.md)可追溯当次验收、归档和验证限制。EvoSpec 自身的实现见[技术架构](../architecture/overview.md)。

EvoSpec 让技术和非技术用户按需要理解一个对象、澄清想法并交付需求。接手陌生项目的人可以弄清它怎样运行，专业人员可以只核实一个术语或指标，跨职能团队可以共同调查一个问题。没有开发需求、代码仓库或既有项目的用户也能独立探索。用户决定是否继续、留存、做出承诺或走入开发。

## 如何使用

- “我们行业把这个叫什么？”直接给候选、区别和适用条件，信息够时给出结论。无需初始化项目。
- “带我接手这个系统。”用已有资料先连起目标、代表性场景和关键关系。暴露影响判断的未知，用户选一处下钻，随时回到全貌。
- “昨天的支付成功率为什么跌了？”对齐数字指的是什么，沿有辨别力的线索解释计量偏差和真实变化。保留能复核的范围和反例，回答一个问题。
- “如果取消这个字段呢？”分别说明确定影响、依赖条件、风险与验证途径。只有当用户要共同决定未来做法时才转入共创。已有工作仍按原阶段和授权继续。

## 八项独立探索与组合使用

用户可直接指定正式名、提 EvoSpec 或在已启用项目自然提出需求。主动放开时专业能力还可在其他环境按意图触发。默认隔离、单项安装与更新见[安装与接入](installation/spec.md)。无独立的综合探索命令、应用或调度 Skill。

同一个问题可以先自主查证、途中由用户带路、最后按读者重新组织。探索地图按理解需要出现，收束后仍可从某项发现查依据、换条件或继续调查。能否自然接上，以用户能否找到原对象、辨清条件和理解结论变化为准。各专业共同遵循[连续探索](exploration/spec.md)，不要求选模式、固定版式或特定宿主。

| 专业能力 | 何时使用 | 验收标准 |
| --- | --- | --- |
| [业务全景探索](business/spec.md) · `evospec-business` | 还原业务如何运转，区分影响推演和已发生结果的归因 | [19 项](business/acceptance.md) |
| [领域认知](domain/spec.md) · `evospec-domain` | 从术语、语境和实例辨析概念，按需逐步深入专业知识 | [24 项](domain/acceptance.md) |
| [产品全景探索](product/spec.md) · `evospec-product` | 还原用户旅程和产品行为，评价设计、意图及使用影响 | [33 项](product/acceptance.md) |
| [技术架构探索](architecture/spec.md) · `evospec-architecture` | 解释系统结构、运行机制、约束和技术演进取舍 | [34 项](architecture/acceptance.md) |
| [数据全景探索](data/spec.md) · `evospec-data` | 查清记录粒度、来源、血缘和质量，复算差异与探索数据 | [37 项](data/acceptance.md) |
| [指标全景探索](metrics/spec.md) · `evospec-metrics` | 核对度量目标、口径、分母与可比性，分解变化及未知 | [42 项](metrics/acceptance.md) |
| [执行链路探索](trace/spec.md) · `evospec-trace` | 追踪一次执行、重试和分支，分清局部完成与最终结果 | [44 项](trace/acceptance.md) |
| [历史演进探索](history/spec.md) · `evospec-history` | 用时序和版本证据还原演进，区分公告、试点与实际生效 | [50 项](history/acceptance.md) |

[综合探索](exploration/spec.md)定义全体专业能力共用的体验、沟通和与五个核心 Skill 的关系。[知识维护](knowledge/spec.md)定义结果归属和复用。[综合验收](acceptance.md)检验单项验收很难发现的组合问题。案例和视角帮助判断，用户无需走固定流程。八份专业规格中的相同原则按此共用约定理解，专业细节独立演化。

## 从理解问题到交付需求

已有资料足够时直接回答。用户要共同决定未来做法时可进入共创。要修改产品时，先结合已有依据、影响和授权，区分轻量工作与正式变更。正式变更按需经历共创、技术方案设计、开发实施和成果验收。用户可提前授权连续推进，重大决策与最终交付仍由用户确认。已确认的成果按实际影响同步长期知识，再归档。下一次迭代可直接沿用。

五项核心能力按职责引入。下表引用首版沿用的规则和标准。

| 核心 Skill | 负责什么 | 沿用的验收依据 |
| --- | --- | --- |
| `evospec-explore` | [探索需求、比较取舍、形成共识](../changes/v0.1/specs/collaboration/spec.md) | [交流与共识](../changes/v0.1/specs/collaboration/acceptance.md) |
| `evospec-evolve` | [维护规格与验收标准](../changes/v0.1/specs/knowledge/spec.md)，结合[知识维护](knowledge/spec.md)区分事实与约定 | [知识演化](../changes/v0.1/specs/knowledge/acceptance.md) |
| `evospec-change` | [协调正式变更、授权、接续和归档](../changes/v0.1/specs/change-management/spec.md) | [状态与接续](../changes/v0.1/specs/change-management/acceptance.md) |
| `evospec-acceptance` | [组织体验、反馈、复验和交付确认](../changes/v0.1/specs/acceptance/spec.md) | [反馈与交付](../changes/v0.1/specs/acceptance/acceptance.md) |
| `evospec-audit` | [受托审查一致性，按授权处理偏差](../changes/v0.1/specs/audit/spec.md) | [偏差处置](../changes/v0.1/specs/audit/acceptance.md) |

[协作流程](../changes/v0.1/specs/workflow/spec.md)与[任务选择及授权](../changes/v0.1/specs/workflow/acceptance.md)贯穿各项工作。只想了解现状时可以独立探索。评价、建议或专业能力的使用均不自动改变原任务的阶段和授权。

## 版本与适用范围

沿用 `v0.1.0` 的[产品定位与范围](../changes/v0.1/specs/product.md)、[跨模块验收](../changes/v0.1/specs/acceptance.md)和各模块未变的规则。首版链接仅引用该基线，首版变更的交付确认独立保留。以下调整以本目录的规格为准。

- 能力选择、沟通、证据融合与展示按[综合探索](exploration/spec.md)执行。实际架构、正式规格、验收标准、决策、开发时间线和归档保留原有职责，另可按需维护[专业认知](knowledge/spec.md)。
- [安装与接入](installation/spec.md)支持十三项能力按需选择。未启用项目默认隔离，用户主动放开自然使用的例外限于所选专业探索。个人更新不替项目更改接入。
- 依赖宿主提供的对话、工具、上下文和权限。无强制数据连接、固定问卷、自动执行实务或线上服务。没有外部访问、视窗或其他 Skill 时仍交付可据实完成的部分。平台与模型的实际表现按实测说明。
