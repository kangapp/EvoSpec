# 历史演进探索 · 调研依据与案例

2026-12-23 为 [0008 · 历史演进探索](../change.md)整理。以[项目已有的 SDD 工具清单](../../../../docs/research/sdd-tools-and-methodologies.md)为起点，重点考察已有记录能回答什么、还缺哪一步判断。查阅了公开文档、Skill 正文、研究摘要及本仓库版本资料。以下借鉴和取舍供[产品草稿](../specs/history/spec.md)使用。未安装或实测外部工具，未连接用户的其他系统。

## 什么值得独立做成一个 Skill

| 参考 | 有价值的做法 | 留给 History 的问题 |
| --- | --- | --- |
| [OpenSpec 的规格、变更和归档](https://github.com/Fission-AI/OpenSpec/blob/main/docs/concepts.md)与本项目的[知识分工](../../../changes/v0.1/specs/knowledge/spec.md) | 区分当前约定、单次变化与历史上下文 | 若一个选择横跨多次变更，读者如何知道它何时开始影响自己、为什么后来只撤掉一半？复用已有记录，按问题串起不同阶段 |
| [commit-archaeologist](https://github.com/Shubhamsaboo/awesome-llm-apps/blob/main/agent_skills/commit-archaeologist/SKILL.md) 与 [code-archaeology](https://github.com/luanluan1/code-archaeology-skill/blob/main/skill/code-archaeology/SKILL.md) | 从一处反常逻辑找到引入和后续修改，检查实际差异、迁移与转折 | 保留从局部逆向追查的便利。判断一项能力的延续还要看旧入口、实际用途和分支关系。行数、修改者排名不能回答为什么 |
| [why](https://github.com/jah2488/why/blob/main/README.md) | 沿提交、合并请求、工单与讨论寻找设计背景，可形成独立报告 | 支持跨证据追查。仅在可访问且相关时补查讨论，允许只凭用户提供的材料完成。单次成果可与长期知识分开 |
| [Superpowers 的系统性调试](https://github.com/obra/superpowers/blob/main/skills/systematic-debugging/SKILL.md) | 从复现条件、近期变动和组件间证据查原因 | 用户可能只想知道受影响的版本，也可能需要核实哪组条件引发了问题。分清已定位、仍待验证和获准修复三个不同结论 |

直接查看提交、翻译发布说明、列两个文件的差异可以交给宿主。独立价值在于跨越资料边界，认出同一个对象，恢复当时成立的条件，解释改变和延续，说明今天是否仍受影响。非软件问题也需要这些判断。

## 从版本、交付到实际使用

- [Git 的修订关系](https://git-scm.com/docs/gitrevisions)按父子关系与可达性识别一条发展线。[git log](https://git-scm.com/docs/git-log)呈现的主线和某个路径的历史会随取舍变化，单文件更名追踪也有范围限制。[浅克隆](https://git-scm.com/docs/git-clone)可能截断历史。结合 [Bird 等人对分布式仓库的研究](https://www.microsoft.com/en-us/research/publication/the-promises-and-perils-of-mining-git/)，把“在这个副本中最早可见”和“最初发生”分开。
- [git diff](https://git-scm.com/docs/git-diff)可以比较两个端点。[git blame](https://git-scm.com/docs/git-blame)说明当前行最近的修改，未直接列出已删除的内容。两个端点相同，中途也可能引入过问题又撤回。查沿革时要看中间转折和被替代的部分。
- [GitHub 的合并方式](https://docs.github.com/en/pull-requests/reference/pull-request-merges)会改变提交在主线上的呈现。[git cherry](https://git-scm.com/docs/git-cherry)说明如何从差异识别被带到另一条线的改动。同一改动在两条分支上可能有不同标识，多次提交也可能合成一条记录。内容类似只能提示核对来源，离开上下文还不能判定行为相同。
- [Keep a Changelog](https://keepachangelog.com/en/2.0.0/)按版本选择值得读者关注的变化。[GitHub 的发布说明](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases)区分标签和发布时间，[部署历史](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/view-deployment-history)另按环境展示。[功能开关与分群](https://martinfowler.com/articles/feature-toggles.html)还会改变用户实际看到的结果。由一条发布记录说明某租户已经受影响，通常还差部署、作用范围和使用证据。

## 从共同出现到可靠归因

[CodeScene 的共同变更分析](https://docs.enterprise.codescene.io/latest/guides/technical/change-coupling.html)可以提示常一起变化、组织上却相隔很远的模块。批量格式调整、同步版本号也能造成同样的现象。可从这些线索发现值得调查的关系，再检查具体改变了什么、如何传到结果。

[Git 的回归查找说明](https://git-scm.com/docs/git-bisect)指出，若恰好跳过转折附近的版本，可能无法唯一识别首个异常版本。另一个常见思路是从修复提交向前寻找可能引入问题的改动。对 [Apache 项目的研究](https://rebels.cs.uwaterloo.ca/journalpaper/2021/05/28/the-ghost-commit-problem-when-identifying-fix-inducing-changes.html)讨论了在这种回查中会漏掉的提交，[Linux 内核的评估](https://arxiv.org/abs/2308.05060)也检验了这种局限。若修复仅在读端增加兼容分支，最初改变的可能是另一个仓库的写端。验收需要覆盖可确认、只能缩小范围及新证据推翻原判断三种结果。

[Google SRE 的无责复盘](https://sre.google/sre-book/postmortem-culture/)关注促成条件和可供后续改善的经验。将这个原则用于历史评价时，允许确认哪项改动、哪次批准或哪种约束产生了影响。不能从署名、最后经手或问题出现后的处置结果推定个人动机和过错。

## 如何理解年代、证词和决策

| 参考 | 对产品判断的启发 |
| --- | --- |
| [Nygard 的架构决策记录](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions)与 [AWS 的决策替代过程](https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html) | 找到当时承受的限制、选择、状态与后果。后来决定取代原决定时，保留它曾经适用的理由。另查替代在何处真正生效 |
| [Fowler 对双时态历史的解释](https://martinfowler.com/articles/bitemporal-history.html) | 一项规则适用于哪天，与哪天才被记录，可以不同。还要核实哪个角色当时可见、实际怎样执行。倒签或追溯生效的资料尤其需要这层区分 |
| [延续与变化](https://historicalthinking.ca/continuity-and-change)、[历史视角](https://historicalthinking.ca/historical-perspectives)和[原因与后果](https://www.historicalthinking.ca/cause-and-consequence) | 从关心的对象和目标判断转折，展示同一时期的变化与延续。用当时可行的选择评价决策，再用后续证据检查效果，允许不同群体经历不同后果 |
| [美国国会图书馆的一手材料分析](https://blogs.loc.gov/teachers/2012/03/primary-source-analysis-tool-forming-good-questions/)与[口述史协会的核心原则](https://oralhistory.org/oha-core-principles/) | 分清材料直接显示的内容、读者的解释和待查的问题。口述可以解释档案没记下的条件，也受讲述时点、角色和记忆影响。允许参与回顾与允许对外披露分开判断 |

## 怎样回看才不误导

[GitLens 的可视历史](https://help.gitkraken.com/gitlens/gl-visual-file-history/)支持在仓库、分支和局部范围间切换。[MediaWiki 的页面历史](https://www.mediawiki.org/wiki/Help:History)允许用户挑选两版查看差异。[互联网档案馆说明](https://help.archive.org/help/using-the-wayback-machine/)提醒读者，历史页面缺失的链接可能指向邻近日的存档甚至实时网页。History 可让用户从全貌选中某个时点，再选对照、换视角或查原件。标清每份证据对应的版本和日期。若某天缺少快照，可以展示相邻材料，保留中间的空白。

## 六组对照案例

下列第一组取本地版本快照，第二、三组核对公开原件，后三组为产品设计构造。变换证据是为了检查结论能否随之调整。案例推演不代表已执行未来的验收。

### 一次发布改变了离线更新的哪一部分

用户问“EvoSpec 有 `update`，为什么还要我先拿到程序？12 月 21 日改成离线了？”

| 核对位置 | 当时能支持的判断 |
| --- | --- |
| 2026-12-20，当前仓库主线最早可见提交 `45e3d58` 的[安装规格](../../../changes/v0.1/specs/installation/cli.md)和[在线获取变更](../../../changes/cli-online-update/change.md) | 已明确由用户或 AI 取得并验证目标程序，首版先验证离线路径。在线获取能减少人工获取成本，因来源、网络和可信验证的不确定性而搁置。可以确定此时已选择离线，无法仅据此确定最早讨论日期 |
| 2026-12-21，[D-0002](../../../decision.md#d-0002--离线升级应保留继续维护的能力)与 `v0.1.0` 所指的 `4e9f59c` | “离线更新”整段相同，在线获取的变更也未动。新增“可核实的升级来源”和“延续管理能力”。隔离实验发现更换程序后，旧内容若随版本演进，新程序可能无法接管。新增要求保护原有管理入口，缺整份 Skill 时也须先确认是否补齐 |
| 同版[升级复验](../../../changes/v0.1/verification/upgrade.md)、[前序资料](../../../../resources/predecessor.json)与[首版状态](../../../changes/v0.1/change.md) | 17 组隔离场景使用了模拟前序等条件，`0.0.8` 不能列为正式前序发行版。首发前序资料为空。发布记录成立，正式前序间的升级证据和用户交付确认仍缺 |

正文链接用于定位同名资料，复查历史应在对应提交中读原件。记录和实现一起进入同一次提交，不能只靠提交时间断言内部先后和因果。若只回到 20 日，不能把 21 日的实验结论说成前一天选择离线的原因。若问“为什么今天还有这条限制”，还要核对所用版本和当前条件。工作区后来讨论的独立 Skill 不属于该标签。

### 同一段导入为什么又能成功

[PEP 632](https://peps.python.org/pep-0632/)给出动机和计划，[Python 3.10 的变化](https://docs.python.org/3.10/whatsnew/3.10.html)列出弃用 `distutils`，[3.12 的说明](https://docs.python.org/3.12/whatsnew/3.12.html)确认从标准库移除并说明第三方来源。[Setuptools 迁移说明](https://setuptools.pypa.io/en/latest/deprecated/distutils-legacy.html)指出自 60.0.0 起默认提供自己的副本。

“3.10 已弃用”“3.12 标准库已移除”和“某台 3.12 机器仍能导入”可以同时成立。第三句是假设用户提供的观察。仅凭版本说明不能断定这台机器的实际来源。给出模块出处和相应环境记录后，才可判断是第三方提供、另有本地副本还是使用了别的解释器。没有实测特定机器。

### 千克的定义何时改变

[NIST 当天的报道](https://www.nist.gov/news-events/news/2018/11/historic-vote-ties-kilogram-and-other-units-natural-constants)记录 2018 年 11 月 16 日的表决。[第 26 届国际计量大会第 1 号决议](https://www.bipm.org/en/-/resolution-cgpm-26-1)写明新定义于 2019 年 5 月 20 日起生效，规定了普朗克常量的固定数值。问 2019 年 1 月的情况，能回答新定义已通过、尚未生效。问某实验室何时更换校准程序，还要当地记录。不能仅凭定义的变化认定过去的称量读数发生跳变。

### 四月十二日的申请该按几分算

自拟。甲区原门槛为 100 分。4 月 2 日会议提议降到 80。4 月 12 日一位 90 分申请人按旧表被拒，受理单写明仅因分数不足。4 月 20 日甲区批准对 4 月 1 日起提交的申请采用 80 分，4 月 23 日窗口才收到并登记新文件。乙区沿用原规则。多份内部简报均转述 4 月 2 日的会议。

- 只给简报和受理单，能说有人提出降低门槛、此单按 100 分处理。多份转载不能证明此前已批准。
- 补入批准件与收文记录。站在 12 日窗口，能查到的正式门槛为 100。站在 22 日审批方，已知新决定且追溯适用。窗口到 23 日才有收到正式文件的证据。不能仅凭收文日排除更早的口头消息。
- 在 23 日回看同一申请，按新决定达到分数门槛，12 日被拒这一事实仍成立。未见重审、补发记录，不能说申请已改判或款项已发。换成 3 月 31 日或乙区提交，不能沿用甲区新门槛。

### 为什么同一次上线只有一个区域漏单

自拟。订单仓库引入新状态，报表仓库读取订单。6 日部署订单新版，新状态开关保持关闭。7 日只对甲区开启。8 日首次收到漏单报告，9 日关闭开关后不再新增这类漏单。乙区始终未开。报表兼容改动在主线已合并，改过路径，又通过另一提交带到维护线，甲区到 10 日才部署兼容版。11 日重新开启，抽查新单正常。旧单是否补回另查。

**第一轮只有日期和提交。** 两仓都曾统一格式并更新构建信息。日期相近、文件常一起修改、修复落在报表端，都不足以确认漏单原因。要先确认“已支付订单应计入当日报表”、甲区当时用的版本、实际输入及开关。

**第二轮提供可比对照。** 同一笔符合条件的已支付样本，其他条件相同。旧版订单和未启用新状态的新版都发 `PAID`，启用后改发 `SETTLED`。两状态在本例中都应计入。给出以下四个已知结果。

| 报表实际收到的状态 | 旧报表，只识别 PAID | 兼容报表，两种都识别 |
| --- | --- | --- |
| PAID | 计入 | 计入 |
| SETTLED | 漏计 | 计入 |

**第三轮补入现场记录。** 7 日甲区有一笔符合条件的 `SETTLED` 已送达旧报表，因状态过滤未计入，时间早于 8 日报告。可确认这一笔的作用机制。收回现场记录，仍能解释组合风险，不能确认现场由此造成。只把甲区报表部署证据改为 6 日已兼容，且无旧实例，原解释与现场矛盾，应重查实际输入和其他过滤条件。不要同时沿用已失效的旧实例记录。

**再问哪一版最早。** 若只有同一维护线上相邻发布版 V1 正常、V2 资料缺失、V3 异常、V4 正常、V5 异常，判据一致，首段可见转折落在 V1 之后至 V3 之间，V2 或 V3 都可能。V5 另有一次转折。补齐 V2 正常可确认 V3 是这组发布版首次异常，仍未定位唯一提交，也未证明两次同因。

### 旧系统退役后为什么还要兼容旧文件

自拟。最初决策为了让门店在断网时仍能提交旧设备导出的离线文件，保留旧格式导入。替代选项是集中转换，需要联网。早期试点两次因断网无法及时上报，后来保留本地导入。去年新设备全部上线，旧服务本月退役。近期工单显示有门店仍在补交积压的离线文件。

当年按时上报的要求能解释选择。设备更新和服务退役消除了部分约束，积压文件这个入口仍有实际使用证据。只看在线流量为零就建议直接删除，会遗漏门店。若工单后来证实是重放的演练记录，应撤回“仍有真实使用”的判断，保留对未清积压和使用范围的疑问。可以建议核实最后一批文件、保留期限和可用替代路径。是否取消支持要重新决定。
