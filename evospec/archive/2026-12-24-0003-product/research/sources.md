# Product 调研 · 怎样从可见功能读懂一个产品

2026-12-22 查阅，服务于[产品全景探索草稿](../specs/product/spec.md)。从项目的 [SDD 工具清单](../../../../docs/research/sdd-tools-and-methodologies.md)出发，对照公开 Skill、产品研究方法和几种差异较大的使用体验。下文把来源能说明的内容与本次设计选择分开。未安装或运行第三方 Skill，未招募用户，也未据此评定工具优劣。

## 哪些工作值得单独做成 Product

| 参考实践 | 可以借鉴的做法 | 本次取舍 |
| --- | --- | --- |
| [oil-research](https://github.com/oil-oil/oil-dev-skills/blob/main/skills/oil-research/SKILL.md) 与 [Matt Pocock 的 research](https://www.aihero.dev/skills-research) | 回到本地语境和能直接回答问题的一手资料，保留可追溯的依据 | “能否使用”“为何这样设计”“使用后效果如何”要找的依据不同。查资料本身由宿主完成，单次咨询不要求留存报告 |
| [Superpowers 的 brainstorming](https://github.com/obra/superpowers/blob/main/skills/brainstorming/SKILL.md) | 讨论做什么时，优先澄清会改变设计的取舍，让用户参与判断 | Product 可以独立回答现状和机会。只有用户转向决定下一版时，才按需接续共创，沿用 EvoSpec 既有授权边界 |
| [Anthropic 的 competitive-brief](https://github.com/anthropics/knowledge-work-plugins/blob/main/product-management/skills/competitive-brief/SKILL.md) | 先弄清比较服务的决定，考虑同类竞品和替代做法，使用公开与已有研究资料 | 同一任务可以拿人工办法来比。价格、套餐和定位影响可用范围时纳入，不把市场规模、销售策略或商业成败归因附加给每次产品比较 |
| [pm-skills 的 customer-journey-map](https://github.com/phuryn/pm-skills/blob/main/pm-market-research/skills/customer-journey-map/SKILL.md) | 从具体角色和任务出发，沿接触点寻找疑问、困难和机会 | 旅程可以从半途恢复开始。没有访谈就把担忧写成待证解释，不给虚构人物填写真实情绪分数 |
| [CometWeb 的 product-teardown](https://github.com/CometWeb-io/agent-skills/blob/main/skills/product-teardown/SKILL.md) | 分开看原产品证据、可能起作用的原因和目标产品是否具备同样条件 | 允许只研究一个设计。迁移时问目标用户是否真遇到这个问题，也允许结论是保留现状。到可验证的机会为止 |
| [AI 产品逆向拆解的公开说明](https://github.com/yhdupup/ai-product-reverse-engineering-skill) 与 [AI 产品竞品分析](https://github.com/dayu-66666/ai-product-competitive-analysis-skill/blob/main/SKILL.md) | 前者核对对话、页面和产物的矛盾，后者区分不同程度的辅助和代办 | 核实人交出了什么控制权、怎样看见结果、出错怎样收回。界面线索不够还原隐藏指令、模型架构或真实使用规模 |

## 怎样还原、理解和评价

- **谁想改变什么处境。** [Christensen Institute 的 Jobs to Be Done](https://www.christenseninstitute.org/theory/jobs-to-be-done/)关注特定处境下想取得的进展，包含功能、社会和情感因素。分账人想让朋友知道该用哪一份账单，这比“有分享需求”更能解释为什么需要核对原文。未经研究的顾虑仍是推断。
- **结构与过程分开看。** [NN/g 对信息架构和导航的区分](https://www.nngroup.com/articles/ia-vs-navigation/)提示我们从内容、命名和关系理解结构。[GOV.UK 的经验地图](https://www.gov.uk/service-manual/user-research/creating-an-experience-map)和[完整任务分析](https://www.gov.uk/service-manual/design/map-a-users-whole-problem)把不同地点、团队和环节放在同一段经历里。功能图解释候选账单与当前账本的关系，旅程解释为什么离开应用再回来还要辨认它。两张图按需取用。
- **什么才算完成。** [GOV.UK 可用性基准研究](https://www.gov.uk/service-manual/measuring-success/usability-benchmarking-a-website-or-whole-service)建议使用可信、可判定的任务，并关注误以为完成、放弃和信心。[主持式测试指南](https://www.gov.uk/service-manual/user-research/using-moderated-usability-testing)讨论真实与模拟资料的差异。由此保留“系统显示什么、用户以为什么、实际发生什么”之间的差别，未观察到的部分不代填。
- **评价有哪种依据。** [NN/g 启发式评价](https://www.nngroup.com/articles/how-to-conduct-a-heuristic-evaluation/)说明专家检查与用户研究的互补关系，[竞品可用性评价](https://www.nngroup.com/articles/competitive-usability-evaluations/)区分专业评议和组织参与者试用。AI 可独立指出反馈冲突，若要判断多少人会误解，仍要查看相应样本。没有共同口径时不比较完成率。
- **谁被排除在外。** [Design Council 的以人为本设计](https://www.designcouncil.org.uk/resources/seven-tenets-of-human-centred-design/)提醒关注主要用户之外的参与者。[Microsoft Inclusive Design](https://inclusive.microsoft.design/)把排除与人和环境的不匹配联系起来。[W3C WAI 评价概览](https://www.w3.org/WAI/test-evaluate/)区分初查与符合性评价。可指出只靠颜色区分候选的风险，单张截图无法证明键盘可达或读屏可用。

## 用不同形态检验同一个问题

| 产品形态与原始依据 | 使用者需要判断的事 | 探索边界 |
| --- | --- | --- |
| [命令行设计指南](https://clig.dev/)讨论人的发现路径和脚本组合。EvoSpec 的[安装说明](../../../../INSTALL.md)与 [CLI 文案](../../../../cmd/evospec/main.go)区分放置资源、启用与后续使用 | 看到“项目引导已就位”后，人能否判断下一步在哪做，自动化调用者能否知道结果 | 可分析提示提供了什么线索，真实会话是否采用引导仍要看宿主证据 |
| [RFC 9110 第 15.3.3 节](https://www.rfc-editor.org/rfc/rfc9110.html#name-202-accepted)说明 HTTP 202 代表已接受处理，最终处理结果仍未确定 | 开发者拿到受理回应后，怎样知道导出完成、在哪里取文件、失败怎么办 | 协议解释不保证某个产品提供了进度查询，也不能推出文件已经可用 |
| [Microsoft HAX](https://www.microsoft.com/en-us/haxtoolkit/ai-guidelines/)覆盖初次接触、使用、出错与长期互动，并单列[纠正错误](https://www.microsoft.com/en-us/haxtoolkit/guideline/support-efficient-correction/) | Agent 声称已安排会议，使用者能否核验、改错和阻止重复通知 | 一次对话不证明执行稳定。修改草稿和撤回已送达的邀请有不同后果 |
| [Xbox 可访问性指南 108](https://learn.microsoft.com/en-us/gaming/accessibility/xbox-accessibility-guidelines/108)讨论难度与玩家能力的关系 | 玩家重试是享受挑战，还是在重复无关的准备动作 | 不用完成速度单独判断游戏体验，不从一次失败推定难度不当 |
| Citi Bike 的[还车后行程仍显示未结束](https://help.citibikenyc.com/hc/en-us/articles/50431165476365-I-m-done-riding-but-my-ride-is-still-open)区分车桩信号、不同车桩的标识和应用状态 | 骑行者在现场能看到什么，离开后如何核对，信号冲突时能寻求什么帮助 | 帮助文档描述预期和排障路径，无法认定某笔行程的实际结算或问题成因 |

## 一次可复查的竞品比较

**任务。** 两位都有读取权限的同事要讨论某一刻的文件。作者会继续改动分支，评审者明天仍应看到今天引用的内容。限定在网页端文件页，只比官方资料说明的能力。

| 对象 | 资料支持的路径 | 换个条件会怎样 |
| --- | --- | --- |
| [GitHub 文件永久链接](https://docs.github.com/en/repositories/working-with-files/using-files/getting-permanent-links-to-files) | 文档区分随分支更新的地址与指向某次提交的地址。按 `y` 可切换到固定版本地址，再复制 | [代码片段说明](https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting/creating-a-permanent-link-to-a-code-snippet)另有限定。在其他仓库评论里可能只呈现链接，不能把原位预览当作固定引用的必要条件 |
| [GitLab 文件管理](https://docs.gitlab.com/user/project/repository/files/#create-permalinks) | 文档给出操作菜单中的复制永久链接和 `y` 快捷方式，可选具体行 | 若问题改为第一次使用能否自行发现，菜单提供一条可调查的线索。缺少同条件的使用观察，无法排出胜负 |

两者都有材料支持固定引用。若目标换成“每次都看最新稿”，固定版本反而妨碍任务。可迁移的经验是让分享者分得清**指向当时内容**和**跟随后续变化**。若只在生成时得到一份不可更改的回执，另加版本选择会增加无意义的决定。没有依据推断某个平台仅有文档提到的那一种入口，也未实测速度和可发现性。

## 让本地材料挑战初步结论

复看首版的[三次旅程演练](../../../changes/v0.1/verification/three-journeys.md)及原图。均为 AI 代演的隔离样例，本轮只读复查，未重新操作产品。

- [分账候选原图](../../../changes/v0.1/verification/evidence/three-journeys/ledger-candidates.png)中两份候选同为第 2 版，截图里的复制时间也精确到同一秒。金额和明细可以帮助区分这两份。记录另能说明确认旧原文后当前账本仍保留。仅凭这些材料无法证明哪份真的发到了群里。再把两份总额设成相同，便能检验只展示金额的建议是否稳妥。这一变体为本轮构造。
- 写生清单[修复前](../../../changes/v0.1/verification/evidence/three-journeys/checklist-before.png)已有保存警告，页面同时鼓励出发。[修复后](../../../changes/v0.1/verification/evidence/three-journeys/checklist-after.png)保留上次保存的五件，给出放弃和重试。只检查“有没有报错”会把两个体验判为相同。Product 要解释冲突如何影响使用者决定，实际有没有人因此漏带仍未知。
