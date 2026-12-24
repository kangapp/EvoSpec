# Architecture 调研 · 怎么知道系统实际怎样工作

2026-12-22 查阅。围绕[目标规格草稿](../specs/architecture/spec.md)，从项目的 [SDD 工具清单](../../../../docs/research/sdd-tools-and-methodologies.md)出发，补查架构还原、质量评价、技术债和运行证据。以下记录来源能说明的问题及本次取舍。公开 Skill 按查阅时的说明和正文分析，未安装、运行或评选工具优劣。

## 现有 Skill 提供了哪些互补经验

| 参考实践 | 最有用的做法 | 对 Architecture 的影响 |
| --- | --- | --- |
| [OpenSpec Explore](https://github.com/Fission-AI/OpenSpec/blob/main/docs/explore.md) | 用问题引导仓库阅读、比较和图解，征得同意后再保存 | 允许从疑问进入，给出能用的局部答案即可停下。架构调查不附带建档或修改授权 |
| [Matt Pocock 的 improve-codebase-architecture](https://github.com/mattpocock/skills/blob/main/skills/engineering/improve-codebase-architecture/SKILL.md) | 从用户指定的困难或近期频繁改动处寻找模块边界问题，结合术语和已有决策解释 | 历史热点能帮忙找线索。一次批量格式化也会让很多文件同时变化，仍需核实改变一个行为到底要协调哪些部分 |
| [c4-codebase-architecture](https://github.com/lmammino/c4-codebase-architecture-skill/blob/main/skills/c4-codebase-architecture/SKILL.md) 与 [arc42-skill](https://github.com/MonsieurBon/arc42-skill/blob/main/SKILL.md) | 从仓库推断边界时保留无法靠源码回答的问题。按读者与质量目标取舍视图 | 开场可以先给一条有依据的路径。用户只问系统边界时，无需补齐所有层次和章节 |
| [cdvel 的 architecture-skills](https://github.com/cdvel/architecture-skills) | 重要结论回到代码位置，区分直接依据、推断和缺口 | 保留可回查性，同时允许文档、设备、部署和运行资料独立提供依据。实现位置不能代替生效范围 |
| [Understand-Anything](https://github.com/KnowifyLab/Understand-Anything/blob/main/understand-anything-plugin/skills/understand/SKILL.md) 与 [architect-codebase-review](https://github.com/sirius-zuo/architect-skills/blob/main/architect-codebase-review/SKILL.md) | 前者用交互关系图支持理解，后者把只读审查做成独立报告 | 用户可以先看关系，再问某条连线为什么成立。视窗、单次报告与长期记录分别选择，不要求项目生成固定图谱或安装查看工具 |

## 怎样从零散证据得到可读的架构

- **从实现还原。** CMU SEI 的 [Architecture Reconstruction Guidelines](https://www.sei.cmu.edu/library/architecture-reconstruction-guidelines-third-edition/)讨论怎样从已建系统抽取信息，逐步形成更高层的表示。对 EvoSpec 的启发是先用多个可核实的细节支撑“谁承担什么责任”。目录可以帮助定位，不能凭目录名决定边界。
- **为不同问题选视图。** [C4 视图](https://c4model.com/diagrams)允许选择有价值的缩放层次，[图示约定](https://c4model.com/diagrams/notation)强调范围、职责和关系含义。[arc42 运行视图](https://docs.arc42.org/section-6/)用有代表性的行为和异常解释协作，[部署视图](https://docs.arc42.org/section-7/)说明构件和基础设施的对应。由此分开回答“由什么组成”“这次怎么走”“在哪里运行”。同一标识在不同视图里应能相互定位。
- **保留选择的历史。** [AWS 的架构决策记录说明](https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html)把背景、决定、后果和状态连在一起。EvoSpec 已有[重大决策规则](../../../changes/v0.1/specs/knowledge/decisions.md)，沿用项目规则判断补充和替代。决定被接受、代码已改和旧部署已退出要分别求证。

## 怎样让质量评价可以被推翻

- [SEI 的 ATAM 介绍](https://www.sei.cmu.edu/library/the-architecture-tradeoff-analysis-method/)讨论多个质量属性之间的取舍。[arc42 质量场景](https://docs.arc42.org/section-10/)区分使用时和变更时的表现。评价可从“只带一个 Skill 去另一台机器，能否读到随附规范”和“改一条规范，几处必须人工修改”两个问题起步。借用场景对比，未实施整套 ATAM 评估。
- [SEI 的技术债识别说明](https://www.sei.cmu.edu/library/managing-technical-debt-identify-technical-debt-items/)关注短期收益和长期代价，[架构层测量研究](https://www.sei.cmu.edu/blog/developing-an-architecture-focused-measurement-framework-for-managing-technical-debt/)将传播成本作为一种观察指标。对本次设计，先找使改动反复扩散的机制和后果，再判断是否有债务。耦合数、重复率和提交次数无法单独给出答案。
- Google SRE 的[过载分析](https://sre.google/sre-book/handling-overload/)指出每次请求消耗的资源可能差别很大，[级联故障案例](https://sre.google/sre-book/addressing-cascading-failures/)展示重试如何加剧过载。面对“规模翻十倍”，先区分读写、峰值和请求成本，再看排队、失败、重试与恢复。案例不能用来预测陌生项目的容量。

## 实例拆解 · 扩展装好了，为什么这次没用上

问题限定在**扩展如何从候选变为参与一次工作**。这两套系统的目的不同，适合比较扩展机制，无法据此评价整个产品的优劣。

| 要核对的关系 | pytest 第三方插件 | VS Code 命令型扩展 |
| --- | --- | --- |
| 谁提供入口 | [pytest 9.0.x 插件说明](https://docs.pytest.org/en/9.0.x/how-to/writing_plugins.html)介绍通过包元数据的 `pytest11` 入口发现插件，另有内置插件和测试目录中的本地插件 | [扩展示例](https://code.visualstudio.com/api/get-started/extension-anatomy)区分清单声明、激活和命令处理。声明可以让命令出现在面板上 |
| 哪个条件会改变判断 | [9.0.0 的启动源码](https://github.com/pytest-dev/pytest/blob/9.0.0/src/_pytest/config/__init__.py#L1385-L1395)在读取外部入口前检查环境和选项。禁用自动加载会影响这条路径，显式加载另查 | 示例中自 1.74.0 起，已声明命令可在调用时激活扩展，无须显式写出对应的激活事件。不能因为少一项声明就断言不会执行 |
| 还缺什么证据 | 即使确认加载，还要看当次任务是否触发了对应的钩子、观察到了什么后果 | [扩展宿主说明](https://code.visualstudio.com/api/advanced-topics/extension-host)列出本地、网页和远程宿主。还需对齐安装位置、运行环境和实际的命令结果 |

**借回 EvoSpec 的经验。** 调查“装了 Skill 怎么没效果”时，可以分别核对资源是否到位、宿主是否发现、当次是否选用以及实际行为。pytest 的加载顺序和编辑器的激活事件都不能直接推断 AI 宿主的选择方式。如果某个工具把能力固定编入同一程序，现场没有独立发现机制，就不值得强加一套插件查找步骤。本次未运行这两个外部产品。

## 三类容易把局部证据读成全貌的场景

| 一手依据 | 能说明什么 | 仍要补什么 |
| --- | --- | --- |
| [Kubernetes Deployment](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/) 与 [OpenTelemetry 采样](https://opentelemetry.io/docs/concepts/sampling/) | 滚动升级期间新旧实例可能并存。采样只保留部分运行记录 | 配置目标不能证明全量切换。单条新路径也不能排除另一地区还有旧消费者。需要实例、流量范围、时间窗口及采集覆盖 |
| Anthropic 的[工作流与 Agent](https://www.anthropic.com/research/building-effective-agents)和[评测中的过程与结果](https://www.anthropic.com/research/demystifying-evals-for-ai-agents) | 预设编排和动态选择要看控制权。过程记录和外部环境的结果可分开核实 | 相同对话可来自不同控制方式。要核对可用工具、谁决定调用、确认点及外部状态，避免从对话猜内部实现 |
| [Azure IoT Edge 断网说明](https://learn.microsoft.com/en-us/azure/iot-edge/offline-capabilities) | 完成首次同步后，设备可离线工作，上行消息的本地保存受有效期和磁盘空间限制 | 一张设备正常运行的照片无法证明云端已收到所有记录。断网时长、缓存条件和重连后的实际接收结果会改变判断 |

## 本地对照 · 一份规范为什么会出现五次

以 EvoSpec 0.1.0 仓库和已有验证记录为依据。这里复查的是当时的实现与样本，未检查用户机器的实际安装，未重跑宿主。

1. **还原从哪里来。** [资源组装](../../../../resources/bundle.go)中 `Build` 遍历五个入口，把同一套 `references` 放到每个入口自己的 `references/shared`。[组装测试](../../../../resources/bundle_test.go)逐个展开目录并检查内部引用。可说明源码集中与成品独立怎样同时成立。
2. **追问为什么。** [当时的取舍](../../../decision.md#一套来源多宿主可用)明确接受磁盘重复以换取可独立携带。[实际架构](../../../architecture/overview.md)还说明多个宿主可以发现同一部署目录。一个 Skill 一个随附副本与多个宿主共用一个入口是两个不同问题。
3. **核对使用到哪里。** [首版的宿主验证](../../../changes/v0.1/verification/implementation.md)记录 Codex CLI 样本初始带入描述，显式选用时带入对应正文。五份资源都在磁盘上，不能推出每次会话加载了五套正文。该样本也不能预测其他版本自动选择的先后。
4. **用反例检查评价。** [升级复验](../../../changes/v0.1/verification/upgrade.md)明确指出只改标题未覆盖共享资料变化，后来用模拟旧版改变正文和共享资料复验。独立安装的好处和更新波及多份成品的代价可以同时成立。若将来需要人工逐份修补并反复出错，才有新理由怀疑这里形成了持续负担。不能把模拟升级写成正式前序发行实绩。
