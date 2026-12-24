# Trace 调研 · 如何从线索还原一件事的经过

2026-12-23 查阅。围绕[执行链路探索草稿](../specs/trace/spec.md)，从本项目的 [SDD 工具清单](../../../../docs/research/sdd-tools-and-methodologies.md)补查代码探索、分布式追踪、应用性能管理（APM）、流程挖掘和智能体追踪。以下依据公开原文和项目已有材料，未安装第三方 Skill、接入生产环境或运行示例工具。文末提供一个仓库案例和四个自拟案例，供审查和未来验收使用。

## 代码和执行记录怎样相互印证

| 资料 | 借鉴的做法 | 在 Trace 中怎样取舍 |
| --- | --- | --- |
| [OpenSpec Explore](https://github.com/Fission-AI/OpenSpec/blob/main/docs/explore.md) 和 Superpowers 的[系统化调试](https://github.com/obra/superpowers/blob/main/skills/systematic-debugging/SKILL.md)、[反向追查](https://github.com/obra/superpowers/blob/main/skills/systematic-debugging/root-cause-tracing.md) | 可以先探索和澄清。排查时沿调用往回找触发点，在组件交接处找证据 | 允许只解释一次成功路径。遇到异常可以追查到足以判断原因的位置，复现、取数和修复各自依照授权 |
| Anthropic 的 [code-explorer](https://github.com/anthropics/claude-plugins-official/blob/main/plugins/feature-dev/agents/code-explorer.md) 与 [GitNexus debugging](https://github.com/abhigyanpatwari/GitNexus/blob/main/gitnexus-claude-plugin/skills/gitnexus-debugging/SKILL.md) | 从界面、接口、命令入口追到输出和数据变化。核实仓库和索引，反查谁调用、谁接收 | 给出可定位的关键步骤，留意同名符号、版本和运行环境。静态调用关系不能证明某次进入了这个分支 |
| [Trace Flow](https://github.com/LiXin1229/trace-flow) | 从功能描述或局部代码起步，沿前后端追查，折叠调用树并查看细节 | 借鉴按需展开。允许从返回值和副作用反查，也能表达一对多、多对一和循环。不强求遍历全部下游或固定渲染器 |
| [Perfetto 的分析 Skill 模板](https://github.com/google/perfetto/blob/main/ai/skills/perfetto/SKILL-template.md) 与 [LangChain 的 Agent 追踪 Skill](https://github.com/langchain-ai/langchain-skills/blob/main/skills/langchain-agent-tracing/SKILL.md) | 前者从性能记录回答具体问题，区分实测与解释。后者关注运行归属、会话关联、采样与敏感内容 | 复核现有记录能回答什么，关键数字要能追到时间范围和计算依据。没有平台也可用日志、界面、口述和业务单据 |
| [Google SRE 故障排查](https://sre.google/sre-book/effective-troubleshooting/) | 根据症状提出可能解释，寻找能确认或推翻它们的观察 | 对照成功与失败实例，先查最能区分解释的证据。修复建议和实际操作分开，避免把最后一个报错点当成原因 |

## 分布式追踪与可视化

- **一件事可能有多个编号。** [W3C Trace Context](https://www.w3.org/TR/trace-context/)说明一次追踪和上游请求的标识。[OpenTelemetry 链路概念](https://opentelemetry.io/docs/concepts/signals/traces/)展示父子关系以及跨异步工作的关联。[消息约定](https://opentelemetry.io/docs/specs/semconv/messaging/messaging-spans/)中一次接收或处理可以关联多条消息。保留业务对象、尝试、投递、批次与操作之间的关系。相同订单号不足以证明是同一次付款，一条调用树也未必涵盖整个订单。
- **记录的顺序可能改变。** [OpenTelemetry 日志模型](https://opentelemetry.io/docs/specs/otel/logs/data-model/)区分事件发生和被观察的时刻。[Jaeger 时钟偏差说明](https://www.jaegertracing.io/docs/2.23/deployment/configuration/)举例说明不同主机时钟可让先后次序看似颠倒。有直接交接依据时优先用它判断先后。校正过的时间与原值分开，跨机器耗时缺依据时保持未知。
- **可见样本有选择性。** [采样说明](https://opentelemetry.io/docs/concepts/sampling/)展示了按错误、耗时等条件保留追踪的做法。[敏感数据指引](https://opentelemetry.io/docs/security/handling-sensitive-data/)建议减少不必要的采集。先问哪些执行能留下记录。异常样例可以解释机制，不能单凭入选比例估算线上故障率。缺一段记录也不意味着步骤没有发生。
- **看服务关系和看耗时各有用途。** [AWS X-Ray](https://docs.aws.amazon.com/xray/latest/devguide/xray-console-traces.html)从单条追踪查看服务地图和时间线，[Datadog Trace View](https://docs.datadoghq.com/tracing/trace_explorer/trace_view/)提供列表、瀑布和地图等视角，[Grafana Explore](https://grafana.com/docs/grafana/latest/visualizations/explore/trace-integration/)支持突出关键路径并回看相关日志。让读者可以切换视角，仍能找到原来的实例、选中步骤和证据。
- **谁决定了完成时刻。** [Uber 的 CRISP 分析](https://www.uber.com/us/en/blog/crisp-critical-path-analysis-for-microservice-architectures/)区分并行工作总量与影响整体延迟的依赖路径。需要知道后续到底等谁、等到什么时候。按用户收到响应、后台全部完成等不同终点重判，不能把跨度相加或先挑最长的一段。
- **回看不必重新执行。** [Playwright Trace Viewer](https://playwright.dev/docs/trace-viewer)可查看动作前后的快照和网络记录。[Temporal 的事件历史](https://docs.temporal.io/workflow-execution/event)可按工作流执行查看进展。借鉴从时间线切到同一时刻的状态。Trace 中的交互回放仅展示已经取得的材料，未显示的中间步骤不补演成事实。

## 从真实流程和智能体行为辨认结果

| 调研材料 | 影响设计的判断 |
| --- | --- |
| Power Automate 的[实例与事件资料](https://learn.microsoft.com/en-us/power-automate/process-mining-processes-and-data)、[流程变体](https://learn.microsoft.com/en-us/power-automate/minit/variants)和[流程地图](https://learn.microsoft.com/en-us/power-automate/minit/process-map) | 用同一实例的一系列活动比较不同走法，说明筛选后的计数与时间。事件次数、实例数和不同路径数分别给出，展开地图时保留例外与未结束实例 |
| [OCEL 2.0](https://www.ocel-standard.org/)与 [PM4Py 一致性比较](https://processintelligence.solutions/pm4py/examples/conformance-checking) | 一次活动可能关联多个对象。对照模型和记录时，可以指出只在一侧出现的步骤。后续还要核实版本、并发、可选条件和记录覆盖，避免把缺证直接判成违规 |
| [Stripe 事件投递](https://docs.stripe.com/webhooks)与[请求重试的示例](https://docs.stripe.com/api/idempotent_requests) | 同一事件可能重复投递，接收顺序也有不确定性。请求重试能否复用结果取决于服务端实际规则。将发起、受理、业务生效和调用方获知结果分别核实 |
| [AWS 的超时与重试](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter/)和 [Azure 的补偿事务](https://learn.microsoft.com/en-us/azure/architecture/patterns/compensating-transaction) | 未及时收到响应仍可能产生副作用。补偿可能失败、重试、与其他更新并存或需要人介入。要检查补偿后的具体对象和剩余影响 |
| [OpenAI Agents SDK 追踪](https://openai.github.io/openai-agents-python/tracing/)、[LangSmith 会话](https://docs.langchain.com/langsmith/use-threads)与 [Anthropic 的智能体评测](https://www.anthropic.com/research/demystifying-evals-for-ai-agents) | 会话可包含多次运行。区分任务、模型调用、工具、交接与环境结果。能看见工具受理，仍可能无法确定是否完成。报告以获准的可见行为为依据，不推测隐藏的内部思考 |

## 五组对照案例

### 一次升级，为什么两次都说没有改动

本项目 `0.1.0`，Git `4e9f59c3d1802eeecbd1a7c31470333d0e68dd20`。[升级复验](../../../changes/v0.1/verification/upgrade.md)记录了模拟前序版本下的配套更新、注入复核失败、恢复和重试。回查 [TestPairedFailureRestoresBoth](../../../../internal/manage/update_test.go) 中同一隔离现场的三次操作，可以读出下面的差别。

| 操作 | 测试要求看到的结果 | 为什么会得到这个结果 |
| --- | --- | --- |
| 只请求更新项目 Skill，未包含必须配套的引导 | `action_required`、`DEPENDENCY_BLOCKED`、`changed=false` | 所选范围不能独立完成。该组在写入前受阻 |
| 改为配套更新，在复核处注入失败 | `failed`、`VERIFY_FAILED`、`changed=false`，项目引导内容与原先一致 | 先完成文件切换，后复核失败。已切换的内容得到恢复，操作仍然失败 |
| 重新准备配套更新，没有注入失败 | `success`、`changed=true` | 重试是另一次尝试，成功不改写前一次失败 |

[配套处理](../../../../internal/manage/update.go)将相关改动一起交给[文件操作](../../../../internal/platform/write.go)。后者在切换后复核，出错时尝试逆序恢复。[操作报告](../../../../internal/manage/plan.go)区分结果状态、是否留下改动和各对象结果。[测试的通用断言](../../../../internal/manage/plan_test.go)核对状态、改动标记、退出码和指定的问题标识。恢复无法确认时可能保留材料并标出需核实的状态。由此可见，单独一个 `changed=false` 无法还原经过。

这里有三种依据。源码说明可能路径，测试说明构造条件和直接断言，已有复验说明当时验证的结果。该测试直接逐字节核对的是引导文件，不能把测试名当成对每个文件都做过同一断言的证据。本轮只阅读材料，未重跑升级，也没有真实用户更新现场。

### 支付超时，为什么回调了两次

自拟案例。追查租户甲的订单 O17 及其支付 P1。各方时钟在本例已对齐。规则要求关闭后收到成功通知时转人工核对。下列证据分批提供。

| 时刻 | 证据 | 能说明什么 |
| --- | --- | --- |
| 12:00:00 | 用户提交一次，订单系统创建支付 P1 | 有一次已知的付款意图 |
| 12:00:02 | 页面停止等待并提示超时 | 用户没有在等待期限内得到结果 |
| 12:00:03 | 渠道流水把 P1 关联到成功交易 G9 | 渠道已有成功结果。仅此一行不能排除其他交易 |
| 12:05:00 | 关单记录显示仍为待支付，定时规则将 O17 关闭 | 订单系统当时使用了什么状态，哪条规则使它关闭 |
| 12:06:00 | 成功事件 E9 对应 G9，接收方确认已入队 | 已收到这次投递，不能据此确认订单已修改 |
| 12:06:01 | 处理记录关联 E9、P1 与 O17，读到已关闭，按当前分支跳过，未发起人工核对 | 本次处理与约定在这一处发生了可证实的分歧 |
| 12:06:03 | 又收到 E9，第二次投递被识别为重复并跳过 | 确认两次投递，同一事件。不能据此确认两次扣款 |

若只给页面与两次投递，尚不能推断渠道扣款次数或发生延迟的环节。逐步补齐其余材料，再给渠道针对 P1 的完整交易清单，截至 12:10 只有 G9 一笔成功。可以限定范围回答“这次支付有一笔成功交易，订单已关闭，已查到的两次处理都未发起核对”。是否另有人工处置、实际到账和其他支付意图需另有证据。

**推翻初步解释。** 后来发现一个 12:00:04 的入口记录也写着 O17。先查租户与事件。若属于租户乙，不能串进来。若确认是甲的 E9 且当时已入队，则已知投递至少三次，能排除“关单前没有收到”的解释，转查早期入队后的处理、状态可见性与重复判定。原先两次晚到的记录仍然成立。

### 用户等了八秒，后台何时完成

自拟案例，单位为秒。时间来自同一时钟，区间右端是结束时刻。两路完成后立即汇合，返回页面和后台通知同时开始，互不等待。

| 片段 | 起止 | 历时 | 约束 |
| --- | --- | ---: | --- |
| 准备 | 0 到 1 | 1 | 结束后同时启动甲和乙 |
| 甲 | 1 到 4 | 3 | 汇合要等甲 |
| 乙 | 1 到 6 | 5 | 汇合也要等乙，内含 2 秒排队和 3 秒处理 |
| 返回页面 | 6 到 8 | 2 | 页面到此可用 |
| 后台通知 | 6 到 13 | 7 | 不阻塞页面 |

页面用时 1 + max(3, 5) + 2 = 8 秒。所有工作结束是第 13 秒。五段历时相加为 18 秒，既没有扣除重叠，也不能当作处理器用时。乙内部的两段时间不能再加一次。

保持其他条件和依赖不变，甲单独缩短 2 秒，页面仍需 8 秒。乙缩短 3 秒后，甲成为最后到达的一路，页面需 1 + max(3, 2) + 2 = 6 秒，节省 2 秒。若改成任一路成功即可返回，且甲成功、无其他阻塞，原始两路耗时下页面只需 1 + 3 + 2 = 6 秒。这些都是推演，原始观测仍是 8 秒。

### 八份申请有几种走法

自拟案例。只有审批台账、办理手册和人工说明。每行一份申请，编号在同一机构本期内唯一。手册与办理人都确认，加签类的甲审、乙审可并行，放行前必须两者都通过。表中先后仅表示记录到的完成顺序。

| 申请 | 可见记录 | 结论 |
| --- | --- | --- |
| 1、2 | 提交 → 初审通过 → 发放 | 两份正常办结 |
| 3 | 提交 → 退回 → 补件 → 初审通过 → 发放 | 同一申请经历一次补件 |
| 4 | 提交 → 甲审通过 → 乙审通过 → 发放 | 加签办结 |
| 5 | 提交 → 乙审通过 → 甲审通过 → 发放 | 加签办结，另一完成顺序 |
| 6 | 提交 → 记录缺口 → 发放 | 终态已知，审批过程不全 |
| 7 | 提交 → 等待补件 | 截止时未结束 |
| 8 | 提交 → 撤回 | 已结束，未发放 |

八份中七份已结束，其中六份发放、一份撤回。七份中只有六份具备从开始到结束的连续记录，即 1、2、3、4、5、8。按这六份的**可见顺序**数，有五种序列。按已知业务分支合并 4、5 的并行次序，有四种走法。若只看记录完整且发放的五份，按同样的分支归类只剩三种。不要把两组恰好都是“六份”的资料混用。

若后来证实 5 在不同版本下要求甲审通过后才能开始乙审，则不能再合并。先核对生效时间和记录时点，再判断是否偏离。申请 6 仍需补证，申请 7 不能按失败处理。

### 助手说已保存，实际到哪一步

自拟案例。同一会话中，用户只要求“准备周报并保存为草稿”，未要求发布。两次尝试关联同一个任务，工具返回的作业号不同。

| 尝试 | 获准查看的记录 | 当时能下的判断 |
| --- | --- | --- |
| 第一次 | 助手把整理结果交给写入工具，工具回执 J1 已受理。查进度时权限不足，助手回复“已保存” | 交接和受理可确认，保存结果未知。助手的说法超出了证据。没有权限查看进度，不能推出没有权限保存 |
| 后补 | 目标系统对 J1 的最终记录为写入失败，原因是目标已只读，未创建草稿 | 有了失败原因与结果。保留此前只知道受理的时间点 |
| 第二次 | 用户换到可写位置后，工具返回 J2。任务完成记录与目标区中的草稿 W42 对应 | 这次保存有依据，第一次仍失败。没有发布证据，也无须为了验证而发布 |

可以从 W42 反查 J2 和用户原始委托，也可以从最初委托正查两次尝试。回放到第一次受理时，不提前展示成已知失败。工具记录、助手表述和环境结果分别保留，不能凭对话猜出不可见的中间过程。
