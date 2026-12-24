# Domain 调研 · 从找到一个词到能判断何时用它

2026-12-22 查阅，服务于[领域认知草稿](../specs/domain/spec.md)。从仓库的 [SDD 工具清单](../../../../docs/research/sdd-tools-and-methodologies.md)出发，补查术语学、反向词典、概念建模与迁移学习。下文区分资料提供的依据和本次产品取舍。调研基于公开资料与 Skill 原文，未安装第三方工具或对比运行效果。

## 词从哪里来，候选词怎样变成可用的答案

| 依据 | 对设计的影响 |
| --- | --- |
| [ISO 704:2022 公开摘要](https://www.iso.org/standard/79077.html)把对象、概念、定义和指称之间的关系列为术语工作的基础 | 同名未必同义，改名也未必改变概念。用户给出一个例子时，先弄清他想说的是对象、动作、属性还是现象。仅使用摘要，不声称遵循付费全文的条款 |
| [WantWords 论文](https://aclanthology.org/2020.emnlp-demos.23/)展示了从描述找词和中英跨语言查询 | 允许用户完全不知道关键词。相似性可以产生候选，实际选用还要回到原句、成立条件与反例。无法核实固定名称时仍可交付准确描述与检索线索 |
| [TermEval 2020](https://aclanthology.org/2020.computerm-1.12/)对比发现不同提取方法在精确率、召回率、罕见词和长词上表现有差异 | 检查能否保住只出现一次但改变含义的短语，也要检查是否把高频通用词误当关键概念。不能把该评测结果外推为 Domain 的效果 |
| [WIPO Pearl](https://www.wipo.int/zh/web/wipo-pearl)区分已有术语数据与缺少对应词时提供的翻译建议。[W3C SKOS Primer 第 2、3 节](https://www.w3.org/TR/skos-primer/)区分名称、别称和跨体系近似、精确匹配 | 给出原词、与当前语境匹配的译法及检索用变体。暂译与正式译名分开，近似对应不可沿多个词表连续推成等价。无需引入术语评分或指定存储格式 |

## 同一个词能否统一，概念图应该画多深

- [Matt Pocock 的 domain-modeling](https://github.com/mattpocock/skills/blob/main/skills/engineering/domain-modeling/SKILL.md)用场景挑战词义并及时更新项目用语。[作者指南](https://www.aihero.dev/skills-domain-modeling)也指出它与日常查词的区别。借鉴“换个例子还能成立吗”，保留纯探索不写入的权利，不默认插话、改术语表或新增决策文件。
- [Martin Fowler 对 Bounded Context 的说明](https://martinfowler.com/bliki/BoundedContext.html)展示了同一个词在不同团队模型里的差异。先说明在哪个语境可以互换、在哪个语境必须分开，再讨论推荐叫法。团队共用一个拼写不能保证他们共用一套规则。
- [斯坦福 Ontology Development 101](https://protege.stanford.edu/publications/ontology_development/ontology101-noy-mcguinness.html)以希望能回答的问题决定模型范围。[IHMC 的概念图研究](https://cmap.ihmc.us/docs/theory-of-concept-maps)强调焦点问题、连接词和跨分支关系。用“同一本书能同时借给两个人吗”检查模型是否能区分所借的具体对象和作品。一个带关系的短句也能回答时，不必画完整知识图谱。

## 如何教、何时停、何时查证

- [Socratic Tutor](https://github.com/siv2r/socratic-tutor/blob/master/SKILL.md)提供基于学习者回答调整提示、遇阻直接讲解的实践。[美国教育科学研究院教学指南](https://ies.ed.gov/ncee/wwc/PracticeGuide/1)讨论了示例与练习、具体与抽象表达、解释性问题。Domain 可以给例子、提供可选练习，用户只问名称时直接回答，无须先完成教学仪式或留下学习记录。
- [How People Learn 第 2 章](https://www.nationalacademies.org/read/9853/chapter/5)讨论专家对知识的组织与适用条件，[第 3 章](https://www.nationalacademies.org/read/9853/chapter/6)讨论对照案例和跨情境迁移。[PhET 交互模拟研究](https://phet.colorado.edu/publications/PhET_Simulations_That_Enhance_Learning.pdf)提供主动操作与观察反馈的实例。借鉴其条件变化与结果对照，不从一次跟做推断用户已经掌握，也不把某学科的模拟效果普遍化。
- [oil-research](https://github.com/oil-oil/oil-dev-skills/blob/main/skills/oil-research/SKILL.md)和 [Matt Pocock 的 research](https://www.aihero.dev/skills-research)强调追到关键说法的原始依据。标准定义查适用版本，当地用语回到真实用例，学派争议对照一手主张和可靠综述。资料新旧要结合所问时点，不设置通用年限或强制报告。

## 用实例核对易错边界

- **摄影。** [尼康摄影词汇表](https://www.nikonusa.com/learn-and-explore/photography-glossary)中 Depth of Field 关注可接受的清晰范围。[尼康散景教程](https://www.nikonusa.com/learn-and-explore/c/tips-and-techniques/bokeh-for-beginners)谈焦外模糊的观感，[索尼中文摄影文章](https://alphauniverse.sony.com.tw/article/1192)可对照中文用法。问“背景很糊”时只凭这句话无法唯一锁定上述某个词。
- **图书馆。** [IFLA 对 Manifestation 的说明](https://www.iflastandards.info/ISBDM/docs/intro/i024.html)区分内容、载体及具体单件。规格中的借阅场景为自拟的简化例子，不能当成完整编目模型，也不能从模型推出本馆借阅政策。
- **协议与项目。** [RFC 9110 第 9.2.2 节](https://www.rfc-editor.org/rfc/rfc9110.html#name-idempotent-methods)谈相同请求对服务器的预期效果，区分响应变化和独立记录日志等情况。该定义不能单独证明某项目重试不会重复扣费。EvoSpec 的[安装说明](../../../../INSTALL.md)和 [CLI 提示](../../../../cmd/evospec/main.go)也给出一个本地对照，项目引导就位与宿主实际加载需要不同的证据。
