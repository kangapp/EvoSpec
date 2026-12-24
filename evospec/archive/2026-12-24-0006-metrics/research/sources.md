# Metrics 调研 · 这个数能帮谁做什么决定

2026-12-22 查阅。围绕[指标全景探索草稿](../specs/metrics/spec.md)，从项目的 [SDD 工具清单](../../../../docs/research/sdd-tools-and-methodologies.md)追到公开 Skill、指标平台和度量方法。以下是从原文、产品说明与示例中提炼的取舍。未安装第三方 Skill、连接外部业务系统或评测各产品的运行效果。文末给出可复算的案例。

## 各类工具解决的不同问题

| 调研材料 | 可借鉴的做法 | 对 Metrics 的影响 |
| --- | --- | --- |
| [OpenSpec Explore](https://github.com/Fission-AI/OpenSpec/blob/main/docs/explore.md) 与 [Matt Pocock 的 research](https://www.aihero.dev/skills-research) | 前者可以边探查边澄清，接受建议后保留成果。后者强调一手资料和可回查的出处 | 可以只回答一个数字的来历，重要判断保留定位依据。是否落盘按用户选择 |
| Anthropic 的 [metrics-review](https://github.com/anthropics/knowledge-work-plugins/blob/main/product-management/skills/metrics-review/SKILL.md) 与 pm-skills 的 [metrics-dashboard](https://github.com/phuryn/pm-skills/blob/main/pm-product-discovery/skills/metrics-dashboard/SKILL.md) | 复盘时从关键结果看趋势、目标与异常。设计看板时关注指标、数据源、展示和提醒条件 | 允许从复盘或从零设计进入。没有经营目标也能先查一个报表差异。没有基线不编造合理阈值 |
| dbt 的[数据问答](https://github.com/dbt-labs/dbt-agent-skills/blob/main/skills/dbt/skills/answering-natural-language-questions-with-dbt/SKILL.md)和[语义层建设](https://github.com/dbt-labs/dbt-agent-skills/blob/main/skills/dbt/skills/building-dbt-semantic-layer/SKILL.md)两个 Skill | 区分查询现有定义与创建、修改定义。模型中实体与维度决定怎样关联、分组 | 优先沿用适用定义。自行推算、推荐组织口径、实际修改平台各有边界。没有语义层也能交付认知和设计 |
| [dbt 指标类型](https://docs.getdbt.com/docs/build/metrics-overview)及[转化指标](https://docs.getdbt.com/docs/build/conversion) | 区分基础、累计、比率、派生及转化。转化还涉及前后事件、同一主体和窗口 | “购买人数除以访问人数”只有在分子确实来自这一批访问者且顺序和期限符合要求时，才适合回答这批人的转化问题 |
| Lightdash 的[指标目录](https://docs.lightdash.com/explore/metrics-catalog)和[关系图](https://docs.lightdash.com/explore/metrics-catalog/build-saved-trees)，Statsig 的[指标认证](https://docs.statsig.com/metrics/verified) | 目录可结合已有定义、分类、负责人及筛选。关系可以来自配置或人工连接。组织可以授权特定角色认证指标 | 保留从地图查口径、反查用途的体验。画一条线、得到一次相符结果或看到认证标记，均不足以说明存在因果关系或所有场景都适用 |
| Power BI 的[筛选上下文](https://learn.microsoft.com/en-us/power-bi/transform-model/desktop-quickstart-learn-dax-basics)、[去重总计](https://learn.microsoft.com/en-us/dax/distinctcount-function-dax)与[分解树](https://learn.microsoft.com/en-us/power-bi/visuals/power-bi-visualization-decomposition-tree) | 切片影响计算，同一订单可以进入多个分类，分解树允许按不同维度展开 | 保留当前范围和比较基准。按渠道和按产品展开是同一总体的两种解释，不能把两棵树的贡献相加 |
| [Looker 的订单关联示例](https://docs.cloud.google.com/looker/docs/best-practices/understanding-symmetric-aggregates)与 [Stripe 订阅指标设置](https://docs.stripe.com/billing/subscriptions/analytics) | 前者展示连接后同一金额可能重复出现。后者允许按开始计费或首次收款判断活跃订阅者，也可调整部分折扣的处理 | 先分清差异来自计算错误还是用途不同。分别寻找一笔多明细订单、一位已开始计费但未付款的用户，检验两套解释 |
| [Mixpanel 漏斗](https://docs.mixpanel.com/docs/reports/funnels/funnels-advanced)与 [Amplitude 留存](https://amplitude.com/docs/analytics/charts/retention-analysis/retention-analysis-calculation) | 再次进入、步骤顺序和转化期限会改变计数。指定日返回与从该日起返回含义不同，观察未满时分母也会变化 | 说明起点、回访条件、截止时点和可比人群。优先展示哪几个人会因规则切换而改变归属 |

## 方法的适用条件

同一产品可以同时有用户、经营、可靠性和成本目标。根据当前要做的决定选取视角，不把下表串成必经流程。

| 方法与资料 | 何时有帮助 | 容易误用的地方 |
| --- | --- | --- |
| [GQM](https://www.cs.umd.edu/~mvz/handouts/gqm.pdf)，目标、问题、度量 | 从谁想改善什么、需要回答什么问题，推到可观测证据和解释办法。适合从零设计和清理无用途指标 | 仓库里某个数容易取到，仍须说明它能怎样改变决定 |
| [北极星指标](https://amplitude.com/blog/good-bad-north-star-metric) | 当团队希望围绕一种核心用户价值协作时，寻找能体现该价值的结果及可影响的输入 | 输入与结果之间可能只有假设。多个角色的利益冲突时保留独立结果和约束，避免强求一个总分 |
| [AARRR](https://www.slideshare.net/slideshow/startup-metrics-for-pirates-long-version/89026)，获取、激活、留存、推荐、收入 | 适合找增长过程的观察空白，例如只有注册量，看不到首次获得价值和再次使用 | 付费可以先于使用，企业采购者也可能从不登录。阶段顺序和统计单位须服从业务事实 |
| [HEART 原文](https://storage.googleapis.com/gweb-research2023-media/pubtools/pdf/36299.pdf)，满意度、参与、采用、留存与任务成功 | 从体验目标找到信号和度量。可以同时看主观感受和行为结果 | 缩短办事时间可能很有价值。停留更久、使用更频繁也可能来自操作困难 |
| [DORA 软件交付度量](https://dora.dev/guides/dora-metrics/) | 结合具体应用或服务，看交付吞吐和不稳定性怎样共同变化 | 指标定义有演进。核对失败部署与恢复的范围，不直接比较不同条件的团队或给个人排位 |
| [Google SRE 的 SLI 与 SLO](https://sre.google/workbook/implementing-slos/) | 把用户在意的服务表现、测量位置、合格事件占比与一定窗口内的目标分开 | 服务端只看到到达的请求，不能代表所有用户体验。一个告警阈值也不自动构成服务承诺 |
| [微软实验前的度量选择](https://www.microsoft.com/en-us/research/articles/patterns-of-trustworthy-experimentation-pre-experiment-stage/)与[实验期间的检查](https://www.microsoft.com/en-us/research/articles/patterns-of-trustworthy-experimentation-during-experiment-stage/) | 结合分配单位和可检测的变化，区分主要结果、局部诊断、护栏及数据质量 | 分组异常、漏采或事后挑选人群会动摇解释。功能点击上升仍需检查留存、崩溃等相关结果 |
| [Anthropic 的 Agent 评测](https://www.anthropic.com/research/demystifying-evals-for-ai-agents)与 [FinOps 单位经济性](https://www.finops.org/framework/capabilities/unit-economics/) | 区分任务、尝试、评判和最终状态。按所要改善的结果选择单位成本分母 | 多次中至少成功一次与每次都成功回答不同问题。单次尝试更便宜时，仍要检查每个解决任务花费多少 |

技术指标还有额外限制。[OpenTelemetry 度量模型](https://opentelemetry.io/docs/specs/otel/metrics/data-model/)区分累计与增量，[Prometheus 查询函数](https://prometheus.io/docs/prometheus/latest/querying/functions/)解释计数器重置和区间估算，[直方图与摘要](https://prometheus.io/docs/practices/histograms/)解释为什么难以合并已算好的分位数。指标字典应保留测量位置、时间含义和可聚合条件，不能靠名称相同便拼接序列。

## 四组案例

### 助手说完成了多少次，用户解决了多少件事

自拟 AI 编程助手样例。截至同一观察时点，甲至戊的首次委托已满 14 天，己才 3 天。任务身份以用户原始委托为准，每次尝试至多自报完成一次。所有委托在开始时都符合条件。示例成本为每项任务截至观察时点产生的直接推理费，含失败和重试，单位为元。未计人工及其他成本。

| 委托 | 尝试 | 自报完成 | 可核实的结果 | 推理费 |
| --- | ---: | ---: | --- | ---: |
| 甲 | 1 | 1 | 第 2 天独立交付，验证通过，随后 7 天确认无同问题返工 | 4 |
| 乙 | 2 | 1 | 重试仍未解决，第 3 天由用户接手写完 | 7 |
| 丙 | 1 | 1 | 第 2 天独立交付并通过验证，第 5 天因同一问题返工 | 5 |
| 丁 | 1 | 1 | 只有自报，缺验证和返工证据 | 2 |
| 戊 | 1 | 0 | 明确失败，期限内没有解决 | 2 |
| 己 | 2 | 2 | 两次都说完成，已验证交付，观察期未满 | 3 |

假设要评估**在限定时间内独立解决、短期不用返工**。此处选择从首次委托起 7 天内通过约定验证，期间无实质人工接手，并在首次通过后 7 天内无同问题返工。普通评审不算接手。统一等满 14 天再计入。时间、验证和接手标准仅用于本例。

- 按尝试，6 次自报除以 8 次尝试是 75%，含己的两次。按原始委托，共有 6 件事。改看成熟任务，分母是 5，己单列。
- 甲符合，乙、丙、戊各有明确的不符合原因，丁未知。已证实独立解决占比 1/5 = 20%，结果可判定的占比 4/5 = 80%。若丁也符合，解决占比可到 2/5 = 40%。20% 到 40% 只刻画这一项缺证的影响。4 件结果已知的任务中有 1 件符合，25% 不能代表全部 5 件。
- 已知在期内首次独立通过验证的甲和丙中，1 件返工，观察到 1/2。丁若补证，相关分母也要复查。成熟任务共花 20 元推理费，按已确认解决数分摊为 20 元/件。若补证确认丁也符合且费用不变，降为 10 元/件。不能把己的 3 元只加到分子。
- 换问题为“AI 协助后任务有没有完成”，应重新考虑乙，保留人工付出。仅凭这些记录无法判断与完全不用 AI 相比节省了多少时间。

### 总体上升，组内下降

沿用 [Data 的两渠道样例](../../2026-12-24-0005-data/research/sources.md#总体改善两个渠道却都下降)。甲、乙是互斥且穷尽的任务来源。两周的统计口径相同，观察窗口都已结束。

| 渠道 | 上周完成数 / 任务数 | 本周完成数 / 任务数 |
| --- | ---: | ---: |
| 甲 | 9 / 10 | 72 / 90 |
| 乙 | 27 / 90 | 2 / 10 |
| 总体 | 36 / 100 | 74 / 100 |

两组各降 10 个百分点。先换各组完成率、保持上周的任务构成，对照为 10% × 80% + 90% × 20% = 26%。从 36% 到 26% 是组内变化贡献的 −10 个百分点。从 26% 到 74% 是在本周各组完成率下，构成变化贡献的 +48 个百分点。两项合计 +38 个百分点。26% 只是对照。样例并未记录任务为何流向甲，也没有给出改版的因果证据。

### 多出的四十四位付费用户

自拟两期数据，访问者按人去重。每期只统计这批访问者在约定期限内转化的不同付费用户，两期都已观察完整。上期 1,000 人 × 10% = 100 人，本期 1,200 人 × 12% = 144 人。绝对增加 44 人，相对上期增加 44%。转化率增加 2 个百分点，相对上期增加 20%。

| 推演约定 | 中间值 | 访问人数贡献 | 转化率贡献 |
| --- | --- | ---: | ---: |
| 先换人数，再换转化率 | 1,200 × 10% = 120 | +20 | +24 |
| 先换转化率，再换人数 | 1,000 × 12% = 120 | +24 | +20 |
| 两种顺序等权平均 | 沿用上面两次推演 | +22 | +22 |

也可单列两者共同变化的 200 × 2% = 4 人，得到 20 + 20 + 4 = 44。最后一项只计一次。三种分摊都能对上总数，选择哪种会影响“谁贡献最大”的说法。没有证据能将新增的 44 人分别归功于两个团队。

### 项目中的升级成功率

[首版升级复验](../../../changes/v0.1/verification/upgrade.md)的 17 组隔离样例含 75 次命令调用，57 次成功、15 次需决定、3 次部分完成。57 / 75 = 76% 只表示这批命令返回成功的比例。8 次预览或检查属于同一批调用的操作分类。安全中止可能恰好符合验证预期。

仅从仓库也能追查这个分母。[CLI 约定](../../../changes/v0.1/specs/installation/cli.md)区分预览、检查与实际修改。[命令报告及结果汇总](../../../../internal/manage/plan.go)中的 `Report` 记录一次调用的模式、状态和是否发生变更，下面可以有多项对象结果。一次预览能成功且没有改动，部分完成也可能已有改动。按对象数或 `changed` 计数，都不能代替命令成功次数。若问“剔除那 8 次预览或检查后，成功比例是多少”，仅凭汇总能得到分母 67，却不知道这 8 次里有几次成功。还要按模式和状态交叉核对，不能直接拿 57 除以 67。

如果用户关心真实升级体验，可以另拟“符合条件的升级意图中，在约定时间内到达目标版本且能继续维护的比例”。需明确一次意图如何跨重试识别、哪些范围应更新、怎样核实可继续维护、何时算观察结束。还应留意误覆盖和恢复成本。现有汇总无法计算这个指标，建立这样的度量也未获准采集用户操作。
