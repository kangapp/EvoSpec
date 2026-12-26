# EvoSpec 首版交付 · 0.1.2

**最后阶段：成果验收　｜　执行状态：已完成　｜　交付与归档日期：2026-12-26**

用户明确认可 EvoSpec 首版以 [0.1.2](https://github.com/kangapp/EvoSpec/releases/tag/v0.1.2) 正式交付，接受已知风险和验证限制，保留现有设计，不追加规则。本次授权随归档结束。

## 交付内容与验收结论

首版让早期用户从实际需求开始，与宿主 AI 一起明确目标、实施、验收并延续已有共识。交付了轻量项目引导、五个 Skill、六份共享规范和内嵌资源的 Go CLI。安装、项目接入、检查、离线更新和安全退出均有正式下载件实测。

验收期间将项目入口精简为索引，让简单正式变更能在一处维护目标与标准，复用关键示例保护后续迭代，并修复引导与关联 Skill 可能拆开升级的问题。发布提交为 `ba78e3a`，发布后复验记录为 `a340d54`。初始和合入前均无长期规格，两项搁置设计未产生并行交付。首版按七个模块建立长期基线。

用户接受的限制包括一次跨宿主误归档及其对后续判断的影响、指引刷新与测试覆盖的局限，以及未充分实测的平台和使用环境。详见[交付结论](verification/report.md#首版交付结论)。[Hook 增强](../../changes/hook-enhancement/change.md)与[CLI 在线更新](../../changes/cli-online-update/change.md)仍暂时搁置。

| 查阅目的 | 入口 |
| --- | --- |
| 继续迭代 | [现行产品规格](../../specs/product.md) · [验收旅程](../../specs/acceptance.md) · [实际架构](../../architecture/overview.md) · [重大决策](../../decision.md) |
| 追溯首版 | [当时的目标快照](specs/product.md) · [验收标准](specs/acceptance.md) · [技术方案](design.md) · [宿主调研](research/host-evidence.md) |
| 核实验证与限制 | [正式下载与升级](verification/report.md#正式版下载与升级复验) · [验收证据索引](verification/final-check.md#验收证据索引) · [跨宿主接续](verification/host-handoff.md) |

## 交付前的历次记录

下文及目标快照保留当时的授权、候选状态和判断，包括尚待确认的事项。最终处置以上方交付结论为准。

**[已发布 0.1.2](https://github.com/kangapp/EvoSpec/releases/tag/v0.1.2)。** 用户认可配套升级修正，授权同步 README 和安装升级说明、提交、发布并复验。标签指向 `ba78e3a`。[正式下载与安装升级验证](verification/report.md#正式版下载与升级复验)已完成。未替换个人安装，未归档，首版整体交付仍待用户确认。

**0.1.2 本地候选。** 用户授权仅修复 CLI 配套升级缺陷、保留自动化反例并准备版本和正式前序基线，止于回归验证和一致性检查。[配套升级复验](verification/report.md#配套升级复验)通过。保留既有协作设计和跨宿主误归档风险，首版交付仍待用户确认。未替换个人安装，未归档、未发布。

**上一轮交付检查。** 用户决定保留当前设计，授权完成工程回归、一致性检查、早期用户使用与升级退出验证、验收覆盖汇总，不追加规则、不归档、不发布。[当时的结果与建议](verification/final-check.md)记录了必须配套时跨版更新被拆开的问题和既有误归档风险。当时仅在隔离副本验证修正方向。

**跨宿主接续。** 用户决定保留现有设计，授权止于实测。[三条路线](verification/host-handoff.md)均恢复原有产品行为和测试预期。一个样例提前归档，下一位接手者沿用了错误的交付结论。仅更新验证记录，首版仍待用户确认。

**简单正式变更与接续实测。** 用户授权验证三个真实宿主的记录、接续和后续迭代。[15 次独立会话](verification/host-continuity.md)中，明确正式管理后均能从单一入口恢复授权和待确认成果。仅更新实测记录，首版交付仍待确认。

**精简正式变更。** 用户确认[目标统一维护的设计（D-0005）](../../decision.md)，授权调整协作正文、同步首版规格与验收标准并验证。已落实[目标组织与整合](specs/knowledge/specifications.md)，保留上轮测试设计。[复验](verification/report.md)覆盖工程检查、隔离部署和资料演练。授权止于验证，未发布或替换个人安装，首版仍待用户确认。

**三宿主实际验证。** 用户授权针对关键示例和持续验证进行一轮真实宿主验证。已完成[正式版对照、两轮开发和只读复测](verification/host-regression.md)。三个宿主均自主补测，批量迭代保留首轮检出的错误。Cursor 仍漏掉原号重复才丢备注的故障，三者接续记录详略差异明显。未调整产品规则或安装，首版交付仍待确认。

**关键示例与持续验证。** 用户确认[精简稿（D-0004）](../../decision.md)，保留探索共创调整，授权落实协作正文、同步目标规格与验收标准，完成一致性检查和验证。已更新轻量引导、四个 Skill 和三份共享规范，变更管理正文沿用。新增 [AC-ACC-003](specs/acceptance/acceptance.md)，补充已有标准和两次迭代的对照场景。[复验记录](verification/report.md)区分工程检查、反例实验和待体验项。本轮授权到验证为止，未发布或替换个人安装，首版整体仍待确认。

**[发布 0.1.1](https://github.com/kangapp/EvoSpec/releases/tag/v0.1.1)。** 用户确认[索引和安装引导调整](../../decision.md)，复验后决定保留当前方案，暂不引入 Hook，授权更新 README、提交并发布 0.1.1。已同步安装规格和设计，在隔离环境完成[安装与升级复验](verification/installation-index.md)。[三宿主实测](verification/host-index.md)覆盖新会话、长会话与原生手动压缩。自动压缩另测 Codex CLI 和 Claude Code，后者在压缩期间变更指引可能沿用旧内容。发布范围沿用五个平台的程序、校验清单和资源基线。保留首版整体验收状态，未替换个人安装。

**发布 0.1.0。** 用户已授权提交并在 [GitHub Releases](https://github.com/kangapp/EvoSpec/releases/tag/v0.1.0) 发布本轮源码、五个平台的程序、校验清单和资源基线。分发范围与验证范围分别见[安装指南](../../../docs/management.md)和[升级复验](verification/upgrade.md)。保留尚未完成的实机、签名和宿主验证记录。

**离线升级机制已按用户确认的三项选择实施。** [更新计划](../../../internal/manage/update.go)核实可信前序、保留管理入口、协调配套资源并按缺项取得补齐决定。已同步[安装规范](specs/installation/cli.md)、[验收标准](specs/installation/acceptance.md)、[跨模块旅程](specs/acceptance.md)、[设计](design/release.md)与[重大决策](../../decision.md)。[复验与审查](verification/upgrade.md)覆盖 17 组隔离场景和同组失败恢复。首发无正式前序，模拟发行依据仅用于验证。尚未替换个人环境、原候选或发布文件，首版仍待用户确认。

**整体精修与审查后的四处调整已落地。** [探索共创](../../../resources/skills/evospec-explore/SKILL.md)、[规格演化](../../../resources/skills/evospec-evolve/SKILL.md)、[变更管理](../../../resources/skills/evospec-change/SKILL.md)、[成果验收](../../../resources/skills/evospec-acceptance/SKILL.md)、[一致性审查](../../../resources/skills/evospec-audit/SKILL.md)、[轻量共享引导](../../../resources/guidance/project.md)和[六份共享资料](../../../resources/references/)共十二份正文先按精修确认稿落地。随后按用户决定补足交付确认后受影响部分的复验与再确认、未建档时独立留稿、重大决定的替代关系与生效范围，澄清独立审查默认只读、留存报告与修正分别授权。同步了[验收](specs/acceptance/spec.md)、[共创](specs/collaboration/spec.md)及相关验收场景。补强交付缺证、记录授权、宿主诊断、技术取舍、收尾恢复与开发验证，收拢重复细则。macOS ARM64 通过 Go 全套测试与静态检查。隔离项目联合指定 Codex、Claude Code 和 Cursor，启用、检查、重复启用与退出后接续通过。两套五个 Skill 的格式、正文、随附资料及引用已核实。

**升级机制调整前的复验。** 同为 `0.1.0` 的上一轮正文在本次构建中预览项目更新时被保留并要求核实来源。模拟旧版本时，仅版本号不同可更新，正文也不同时仍需核实。已在未人工修改的隔离样例中验证由原程序退出再用新程序接入，项目约定与知识保留。未替换个人安装或旧候选包，未验证三宿主实际对话。隔离个人环境还复现了 CLI 已替换、旧 Skill 仍保留且新程序无法直接管理的情形。该发现促成本次离线升级调整。

**探索共创引导更新 · `5339ced0`。** [探索共创](../../../resources/skills/evospec-explore/SKILL.md)和[轻量引导](../../../resources/guidance/project.md)明确主动挖掘增量信息，按潜在价值与探索成本决定是否深入。已同步相关规格，并在[共创验收标准](specs/collaboration/acceptance.md)中补充下单确认的对照场景。Go 测试与静态检查通过。macOS ARM64 隔离项目中，五个 Skill 格式校验通过，项目引导、五份正文及随附资料与源码一致，重复启用无改动。尚未实测新增对照场景，旧候选包不含本次更新。

**核心设计已冻结，正在讨论发布准备。** 用户已确认[首版设计基线 D-0001](../../decision.md)，授权将源码和[项目首页](../../../README.md)推送到 [kangapp/EvoSpec](https://github.com/kangapp/EvoSpec)。本次不加许可证、不创建正式 Release。正式发布前还需讨论授权方式、复核平台与宿主验证范围、完成实际下载与安装验证，并由用户明确确认交付和发布。

**首版协作设计完成最后一轮轻量调整。** 已同步[使用者视角的验证和验收时机](specs/workflow/spec.md)、[体验与证据来源](specs/acceptance/spec.md)，复核五个 Skill 和六份共享规范。首版核心设计在此收束，后续依据实际使用反馈演化。本地候选 `0.1.0` 的内容标识为 `83714ca1`，见[验证与限制](verification/report.md)。独立体验入口为 `dist/skills-candidate-83714ca1/playground/`，同目录有压缩包。未覆盖已有项目或旧包，未对外发布，首版整体交付仍待用户确认。

**隐含设计假设。** 已同步[发现与共创时机](specs/collaboration/spec.md)、[持续维护](specs/knowledge/spec.md)和[正式规格的确认范围](specs/knowledge/specifications.md)，更新轻量引导、五个 Skill 和两份共享规范。暂按假设探索不等于确认范围，当前承诺明确时可以保留有待使用检验的预期。当时的资源集为 `7bbefbab`，见[验证记录](verification/report.md)。

**三组演练后的调整。** 已将渐进展示、初步构想、跨主题启发和重新审视共识的约定同步到[探索共创规格](specs/collaboration/spec.md)、[对照场景](specs/collaboration/acceptance.md)、[轻量引导](../../../resources/guidance/project.md)和[探索共创 Skill](../../../resources/skills/evospec-explore/SKILL.md)。当时的资源集为 `17579cee`，见[隔离验证](verification/report.md)。

**成果验收候选定稿。** 用户确认资源集 `13f6b618` 中的[成果验收 Skill](../../../resources/skills/evospec-acceptance/SKILL.md)（文件 SHA-256 前八位 `98d1a394`）为候选定稿。当样例绕过真实难点且值得进一步判断时，可以邀请用户试自己的例子，允许略过。见[如何从真实任务发现价值](specs/acceptance/spec.md)和[AC-ACC-001、AC-ACC-002](specs/acceptance/acceptance.md)。

**三组完整流程已演练。** 按用户委托，AI 在三个独立 Codex 项目中代演写生清单、自驾分账和排练室值班台，分别完成首次交付和一次迭代。六次样例变更均已复验、同步和归档，另完成清单的独立审查与轻量修复。见[实测画面、反馈和需讨论的差异](verification/three-journeys.md)。样例交付决定仅适用于各自的本机演练范围，EvoSpec 首版仍待用户确认。

**三组演练的历史版本。** 三组演练使用的本地独立副本为 `dist/skills-candidate-13f6b618/playground/`，同目录有压缩包。已做[对照演练、部署与宿主请求核对](verification/report.md)。该副本和既有体验项目不含演练后的调整，发布程序未替换，首版尚未确认交付。

**开发中的持续共创。** 已将用户确认的[进展展示与参与](specs/collaboration/spec.md)、[自主完善的边界](specs/workflow/spec.md)和[提前体验与反馈](specs/acceptance/spec.md)同步到规格、轻量引导、四个相关 Skill 和两份共享规范。[复验](verification/report.md)覆盖部署、引用和规则核对。实际对话中能否把握邀请时机、回应反馈并守住范围，仍待体验。原体验项目和发布程序未改。

**第四轮体验后的其他调整。** 已同步[自主设计与记录时机](specs/collaboration/spec.md)、[成果归属](specs/knowledge/spec.md)和[多项能力共同工作](specs/workflow/skills.md)的约定。新版实际对话中的按需补读、避免重复确认和重复维护仍待体验。

### 此前的候选与体验

**第三轮体验后的候选定稿。** 用户已确认[轻量共享引导](../../../resources/guidance/project.md)（文件 SHA-256 前八位 `39ad2ebd`）和[探索共创 Skill](../../../resources/skills/evospec-explore/SKILL.md)（`c3266fd5`）为候选定稿。保留共创伙伴的定位、少量情境示例和简短的反思提醒。主题衔接看能否准确沿用共识，无需固定复述，见[CO-005](specs/collaboration/acceptance.md)。阶段确认与授权边界不变。本次未替换旧候选或体验项目。

**第四轮体验基于用户确认的五个候选 Skill。** [变更管理](../../../resources/skills/evospec-change/SKILL.md)保留接续依据、阶段、状态和授权边界，执行计划由宿主自主调整。[规格演化](../../../resources/skills/evospec-evolve/SKILL.md)、[成果验收](../../../resources/skills/evospec-acceptance/SKILL.md)和[一致性审查](../../../resources/skills/evospec-audit/SKILL.md)分别围绕承诺、体验证据和差异判断组织。[项目知识](../../../resources/references/knowledge.md)和[证据与复验](../../../resources/references/evidence.md)补足归档中断和旧证据复用的细节。见[候选版本与复验记录](verification/report.md)。首版交付仍待明确确认。

**此前打包的协作候选为 `50f86707`。** 仍属首版 `0.1.0`，不含上述源码调整。见[内容入口与验证结果](verification/skills.md)。本地从 `dist/skills-candidate-50f86707/playground/` 单独打开空白项目即可体验该候选。

**第三轮自由体验所用版本。** 对照前两次知识库体验，用户确认了渐进展示、主导权流动、真实需求探索和共识准确性。当时已同步[探索共创](specs/collaboration/spec.md)、[整份规格确认范围](specs/knowledge/specifications.md)、相关 Skill 和轻量引导，见[复验记录](verification/report.md)。第三轮使用当时确认的探索共创候选稿 `01e7108f`。

该版本在独立项目 `EvoSpec-Playground-3` 启用。Go 回归、项目检查与资源比对通过，Codex 新会话启动时报告可见引导版本和五个 Skill。该会话的体验不能替后续源码调整作证。

- **已有共识。** 用户在“自由体验”中反馈共创体验不错，确认了[命名编号](specs/knowledge/spec.md)、[重大决策](specs/knowledge/decisions.md)、[探索与引导](specs/collaboration/spec.md)、[场景与标准](specs/knowledge/acceptance-criteria.md)、[体验判断](specs/acceptance/spec.md)和探索共创候选稿。详见[用户验收记录](verification/report.md)。旧版体验不可替新版作证。
- **首轮基础。** 管理 CLI、五个目标程序和[实际架构](../../architecture/overview.md)已就绪。已演练两次报名迭代、反馈复验、并行交付与归档中断。见[实施验证](verification/implementation.md)、[快速开始](../../../README.md)与[技术方案](design.md)。
- **仍待验证。** [宿主实验](verification/hosts.md)发现长指引截断、旧会话残留、同名选择差异和早期待决事项可能丢失。[管理机制实验](verification/management.md)覆盖组装、原文保护与局部恢复。此前 Codex 桌面与 Cursor 编辑器已做过旧版真实共创。新版已有本地部署、宿主请求核对和 Codex 桌面三组同会话演练。真人体验、跨宿主接续、Linux 与 Windows 实机、下载分发仍需独立证据。
- **已确认的发布原则。** 逐平台核实早期用户能否独立安装，优先利用现有签名条件。两个 macOS 构建在本机可执行，早期版本的公证检查未通过。新候选未验证公证和下载放行。需在实际分发前核实干净环境下载和首次执行。若系统拦截或需要付费，先与用户共同决定。未因当前实验条件缩减目标范围。
- **此前实测与决定。** 用户允许测试 Cursor，并明确允许临时放置和清理三份个人级标记。已核实清理完毕。用户决定不增加宿主登记，明确一起停用或卸载才移除共享入口。已实现并复核，详见[决策记录](../../decision.md)。另经用户明确要求创建并保留报名样例的只读桌面会话，未替用户回答或推进样例。

## 依据与审阅入口

1. [产品总览](specs/product.md)以报名去重串联七个模块。[验收旅程](specs/acceptance.md)覆盖首次接入、两次迭代、轻量修改、旧项目、会话接续和安全退出。
2. [技术审查与覆盖表](verification/technical.md)保留设计时的 120 条模块标准与 12 条跨模块旅程。[验证记录](verification/report.md)补充此后新增的三项验收协作标准，当前共 123 条模块标准和 12 条跨模块旅程。
3. [验证记录与共创阶段审查](verification/report.md)保留原指南各段去向、跨模块修订理由与[宿主调研](research/host-evidence.md)。查看[重大决策](../../decision.md)和[后续事项](../../backlog.md)。[Hook 增强](../../changes/hook-enhancement/change.md)与[CLI 在线更新](../../changes/cli-online-update/change.md)仍暂时搁置。

## 授权、依据与历史

2026-12-20 建立首次正式变更。用户授权自主补全剩余产品设计、调研、编写规格与验收标准草稿、整理既有决定和长期设计，并作整体一致性审查。一般细节可自行推导，重大取舍先共创，其他已授权工作继续。

首次授权止于草稿与审查。用户随后明确同意原地定稿并进入技术方案设计，授权自主持续推进到技术方案及必要验证完成。重要决定及时共创，其他已授权工作继续。允许隔离的概念验证，**不含正式开发、改动个人环境、发布或确认交付**。本次定稿只变更文档首行和总览状态，规格正文、验收预期和全部 132 个标识不变。

2026-12-20 用户确认按当前技术方案进入实施，授权自主完成首版实现、自测、自检和修复，之后邀请用户体验验收。重大取舍需及时共创，其他已获准工作可以继续。测试环境与用户真实安装分开，未获发布、改变支持范围、启用增强、收费或替用户接受交付的授权。

2026-12-20 用户明确同意进入成果验收，先体验阅读会报名场景的探索共创。此授权不包含对任何验收结果或整体交付的认可。

2026-12-20 用户授权在成果验收阶段持续优化、验证和修复五个核心 Skill、共享规范、轻量引导与相关首版规格。可只读参考「自由体验」的进展，区分用户明确认可的设计和从旧版行为推导的改进。重大决策及时共创，无关工作继续。止于生成可独立复验的候选版本并汇总，不覆盖现有体验环境、发布、代替用户接受交付或归档。

原始基线为 [AGENTS.md](https://github.com/kangapp/EvoSpec/blob/ba78e3aaded44f7515fad04ea17335277f9f243b/AGENTS.md) 和[已有调研](../../../docs/research/sdd-tools-and-methodologies.md)，无 Git 提交、已交付规格、架构或产品代码。原始指南 633 行，SHA-256 为 `03535d0de02b44c0640d46836f617914400c65a9db4ad03e73814ba3b38d77b7`。另纳入后续对话中确认的独立共创、正式共创阶段与局部复用。发布提交保留完整原件，归档时仅更新工作树中指南的首版规格导航。
