# Data 调研 · 从一行代表什么到结论能用在哪里

2026-12-22 查阅。围绕[数据全景探索草稿](../specs/data/spec.md)，从仓库的 [SDD 工具清单](../../../../docs/research/sdd-tools-and-methodologies.md)出发，补查数据类 Skill、数据管理和探索性分析实践。公开工具按原文与官方示例研究，未安装第三方 Skill，也未接入用户的数据源。文末用本项目记录和自拟数据检验设计。

## 已有实践，哪些值得借鉴

| 资料 | 来源提供的做法 | 本次产品取舍 |
| --- | --- | --- |
| [OpenSpec Explore](https://github.com/Fission-AI/OpenSpec/blob/main/docs/explore.md) 与 [Matt Pocock 的 research](https://www.aihero.dev/skills-research) | 从疑问探索，追到能回答问题的一手来源。两者对记录成果的默认做法有差异 | 沿用 EvoSpec 的留存选择。即使只给一句答案，也能指出依据和限度。查资料、写查询和画图由宿主完成 |
| Anthropic 的 [explore-data](https://github.com/anthropics/knowledge-work-plugins/blob/main/data/skills/explore-data/SKILL.md) 与 [analyze](https://github.com/anthropics/knowledge-work-plugins/blob/main/data/skills/analyze/SKILL.md) | 从文件或表识别粒度、主键和时间范围，按任务深度组织分析与反馈 | 接受只给结构的情况，说明能还原什么。用户只想知道某个编码的含义时，不扩展成全表扫描 |
| Anthropic 的 [validate-data](https://github.com/anthropics/knowledge-work-plugins/blob/main/data/skills/validate-data/SKILL.md) | 核对连接后数据膨胀、样本选择、分母、时区、未结束周期及比较基线 | 把可能推翻判断的检查放进探索过程。让用户看到哪几条记录改变了结论，无需另走审批或出固定检查单 |
| [DataHub 的 datahub-search](https://github.com/datahub-project/datahub-skills/blob/main/skills/datahub-search/SKILL.md) 与 [dbt 的自然语言数据问答](https://github.com/dbt-labs/dbt-agent-skills/blob/main/skills/dbt/skills/answering-natural-language-questions-with-dbt/SKILL.md) | 前者区分找表、看血缘和修改元数据，后者优先复用已有指标语义 | 先找系统中已经解释过这件事的材料。接入目录或指标服务是可选条件。找到表不代表可以查看明细，临时计算也不会自动成为组织口径 |

## 从资产到使用关系

- **一个对象有几份表示。** [W3C DCAT 3](https://www.w3.org/TR/vocab-dcat-3/)区分数据集、分发形式和数据服务，并描述版本与系列。Data 需要辨别源数据、派生数据、导出副本与可访问入口。同一批数据的两个格式不能当作两份独立证据，不要求部署目录服务。
- **字段为什么不能只看名字。** [UK Data Service 的数据级文档指南](https://ukdataservice.ac.uk/learning-hub/data-producer-support/preparing-data-for-sharing-and-reuse/documenting-and-describing-data/data-leveldocumentation/)讨论变量、编码、缺失及多类资料的结构。[Microsoft 的 Excel 说明](https://support.microsoft.com/en-us/office/keeping-leading-zeros-and-large-numbers-1bf7b935-36e1-4985-842f-5dfa51f85fe7)展示了前导零和长数字在导入时的风险。先查字段怎样生成和在何处转换。编号看起来像数字，不能据此认定适合求和，已经失去的原始位数也不能靠猜恢复。
- **一行和一个人未必一一对应。** Kimball 的[粒度声明](https://www.kimballgroup.com/2003/03/declaring-the-grain/)、[周期快照](https://www.kimballgroup.com/data-warehouse-business-intelligence-resources/kimball-techniques/dimensional-modeling-techniques/periodic-snapshot-fact-table/)及[保留历史属性的示例](https://www.kimballgroup.com/data-warehouse-business-intelligence-resources/kimball-techniques/dimensional-modeling-techniques/type-2/)分别回答一行代表什么、记录哪个期间和属性何时生效。问某笔订单下单时所在区域，不能直接套用客户今天的地址。是否采用这种历史模型需要另查实际材料。
- **哪些字段影响结果。** [OpenLineage 对作业与运行的区分](https://openlineage.io/docs/spec/object-model/)提醒我们，已有转换规则不能证明昨天那次处理成功。[字段血缘说明](https://openlineage.io/docs/1.52.0/spec/facets/dataset-facets/column_lineage_facet/)区分直接取值、聚合与连接、过滤等间接影响。报表没有展示支付状态，仍可能因为“只统计成功”而依赖该字段。
- **让用户能从结果走回来源。** [OpenMetadata 的血缘视图](https://docs.open-metadata.org/v2.1.x/how-to-guides/data-lineage/explore)支持展开上下游、查看字段和转换依据。[DataHub 影响分析](https://docs.datahub.com/docs/act-on-metadata/impact-analysis)提供下游变动与上游排查视角。可借鉴这两种查阅方向，保留范围和未接入的手工环节，避免把当前视图的终点误当成数据的终点。
- **何时发生，何时被看见。** [Apache Beam 对事件时间和迟到数据的说明](https://beam.apache.org/documentation/programming-guide/)展示了事件发生和处理时点的差异。月底报表应能解释跨日到账、迟到记录和重算，不据文档假定目标系统一定会补算。

## 质量与探索性分析

| 依据 | 影响设计的判断 |
| --- | --- |
| [英国政府数据质量框架](https://www.gov.uk/government/publications/the-government-data-quality-framework/the-government-data-quality-framework)区分完整、唯一、一致、及时、有效和准确。[dbt 数据测试](https://docs.getdbt.com/docs/build/data-tests)展示通过反例检查非空、唯一和引用关系 | 质量应当针对用途。每个字段都有值，也可能漏了整家门店。编码格式正确不保证地址真实。候选规则先查反例，不能把样本中碰巧没出现的值写成禁止项 |
| [NIST 的 EDA 目标](https://itl.nist.gov/div898/handbook/eda/section1/eda14.htm)、[图形的作用](https://itl.nist.gov/div898/handbook/eda/section1/eda15.htm)与[离群值说明](https://itl.nist.gov/div898/handbook/eda/section3/eda35h.htm)强调理解内部结构、识别异常并核实原因 | 允许用户没有预设问题。结合分布、图和明细回看结构，尝试改变分组、窗口或异常处理。极端观测可能是真实事件，保留原值，说明有无该点时结果怎样变化 |
| [Stanford Encyclopedia of Philosophy 关于辛普森悖论的讨论](https://plato.stanford.edu/entries/paradox-simpson/)展示合并与分组后关系可能逆转 | 比例要保留分子、分母和样本构成。分组不自动揭示原因。后文用两渠道任务完成情况构造反例 |
| [Hugging Face 数据集卡](https://huggingface.co/docs/hub/main/datasets-cards)提示保留用途和潜在偏差。[Qdrant 模型迁移示例](https://qdrant.tech/documentation/tutorials-operations/embedding-model-migration/)说明更换嵌入模型涉及原始资料与重新生成向量 | 文档数、文本片段数、向量数不能混计。遇到同维度向量先确认生成模型和版本。训练与评测若来自同一原文的不同片段，应调查样本重叠，不能仅凭行号不同宣布相互独立 |
| [BigQuery 成本说明](https://docs.cloud.google.com/bigquery/docs/best-practices-costs)提示非聚簇表限制返回行数不一定降低扫描成本。[NIST 去标识化指引](https://www.nist.gov/publications/de-identifying-government-datasets-techniques-and-governance)要求结合分享方式和披露风险判断 | 区分查询范围、实际读取量、返回结果和对外留存。不同环境按实际能力评估成本。独立报告要检查切片和组合筛选后能否识别个人，不把删除姓名当作充分保证 |

## 三个能复算的案例

### 三笔订单，为什么报表会有四个答案

[Looker 的订单与商品示例](https://docs.cloud.google.com/looker/docs/best-practices/understanding-symmetric-aggregates)展示明细连接会重复带出订单金额。以下增加支付尝试和未支付订单，数据为本次自拟。三张表分别按订单、订单明细行和支付尝试记录。为了阅读方便，按订单并列如下。单位均为元。

| 订单 | 订单金额 | 明细金额 | 每次支付尝试 |
| --- | ---: | --- | --- |
| 甲 | 100 | 60、40 | 100 失败，100 成功 |
| 乙 | 100 | 100 | 100 成功 |
| 丙 | 50 | 50 | 没有记录 |

只问**有过成功支付的订单，其订单金额合计多少**，每笔符合条件的订单只计一次。

| 算法 | 可回查的结果 | 问题 |
| --- | --- | --- |
| 三表仅按订单号做内连接，再加订单金额 | 甲有 2 × 2 行，乙 1 行，丙 0 行，共 5 行，得 500 | 甲被放大，丙消失。若问题换成所有下单金额，丙也必须计入 |
| 同样连接后只留成功尝试 | 甲仍有 2 行，乙 1 行，得 300 | 去掉失败尝试没有消除明细造成的重复 |
| 再按金额值去重 | 只剩 100 这一个值，得 100 | 两个不同订单恰好同额 |
| 先确认符合条件的订单身份，再计各自的金额 | 甲 100 加乙 100，得 200 | 符合本题。若问全部订单，合计 250 |

把甲唯一的成功尝试改成只付 30 元，其余条件不变。题目若仍问“有过成功支付的订单金额”，结果仍为 200。若问“成功支付流水合计”，结果变为 130。若按本例累计成功支付等于应付才算付清，付清订单金额为 100。尚无退款、冲正或结算资料，不能从本表确认净到账。

### 总体改善，两个渠道却都下降

自拟两周数据，每周各有 100 个独立任务，每个任务仅属一个渠道，观察窗口相同且已结束。单元格为完成数除以任务数。

| 渠道 | 上周 | 本周 | 同渠道变化 |
| --- | --- | --- | --- |
| 甲 | 9 / 10 = 90% | 72 / 90 = 80% | 下降 10 个百分点 |
| 乙 | 27 / 90 = 30% | 2 / 10 = 20% | 下降 10 个百分点 |
| 合计 | 36 / 100 = 36% | 74 / 100 = 74% | 上升 38 个百分点 |

甲渠道的任务占比从 10% 升至 90%。若只为比较，把本周两组的完成比例按上周的占比重新加权，会得到 10% × 80% + 90% × 20% = 26%。这说明总体结果对构成敏感。26% 是假设下的对照值，实际本周仍是 74%。两周材料不能证明某次改版有效、无效或导致渠道变化。

### 项目中的成功率指什么

[首版离线升级复验](../../../changes/v0.1/verification/upgrade.md)记录 17 组样本、75 次命令调用，包含准备与恢复。57 次成功、15 次需决定和 3 次部分完成共计 75 次。57 / 75 = 76% 描述这组调用里返回成功的比例。另有 8 次预览或检查，是从操作类型描述同一批调用，不能再加到总次数上。

这些是模拟前序发行的验证样本，按预期要求决定也可能正是要验证的行为。无法从汇总数还原有多少组最终完成，更不能将 76% 解释为真实用户升级成功率。若要回答后者，需要另定统计单位、起止条件、重试归并和有效观察范围，再找相应数据。
