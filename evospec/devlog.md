# EvoSpec 开发时间线

## 2026-12-24 · 0.2.0 交付与正式发布

用户确认接受 0.2.0，0001–0009 已完成并归档。随后用户另行确认[正式发布 v0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)。现行约定见[产品规格](specs/product.md)、[综合验收标准](specs/acceptance.md)、[实际架构](architecture/overview.md)与[重大决策](decision.md)。

保留五项核心能力。八项专业探索可单独使用，也可围绕同一问题按证据缺口组合。用户可从探索地图接到综合成果，查看依据、修改条件、撤回证据或继续追问。十三项能力按需接入，首版更新保留原五项。专业能力在未启用环境的自然使用由用户选择，留存、执行和交付分别授权。

| 已完成的变更 | 交付内容 | 验收标准 |
| --- | --- | --- |
| [0001 · 业务全景探索](archive/2026-12-24-0001-business/change.md) | 还原业务如何运转，区分影响推演和已发生结果的归因 | [19 项](specs/business/acceptance.md) |
| [0002 · 领域认知](archive/2026-12-24-0002-domain/change.md) | 从术语、语境和实例辨析概念，按需逐步深入专业知识 | [24 项](specs/domain/acceptance.md) |
| [0003 · 产品全景探索](archive/2026-12-24-0003-product/change.md) | 还原用户旅程和产品行为，评价设计、意图及使用影响 | [33 项](specs/product/acceptance.md) |
| [0004 · 技术架构探索](archive/2026-12-24-0004-architecture/change.md) | 解释系统结构、运行机制、约束和技术演进取舍 | [34 项](specs/architecture/acceptance.md) |
| [0005 · 数据全景探索](archive/2026-12-24-0005-data/change.md) | 查清记录粒度、来源、血缘和质量，复算差异与探索数据 | [37 项](specs/data/acceptance.md) |
| [0006 · 指标全景探索](archive/2026-12-24-0006-metrics/change.md) | 核对度量目标、口径、分母与可比性，分解变化及未知 | [42 项](specs/metrics/acceptance.md) |
| [0007 · 执行链路探索](archive/2026-12-24-0007-trace/change.md) | 追踪一次执行、重试和分支，分清局部完成与最终结果 | [44 项](specs/trace/acceptance.md) |
| [0008 · 历史演进探索](archive/2026-12-24-0008-history/change.md) | 用时序和版本证据还原演进，区分公告、试点与实际生效 | [50 项](specs/history/acceptance.md) |
| [0009 · 综合探索与独立接入](archive/2026-12-24-0009-integrated-exploration/change.md) | 组合探索、证据与视图衔接、知识留存、按需接入及升级退出 | [28 项](specs/acceptance.md) |

用户亲自体验了支付成功率调查和星帆巡演复验。按反馈改进地图与成果的连续查阅、反证和条件推演。收尾复核补足未知结果、排班覆盖、分批上线归因和局部接入提示。283 条专业标准与 28 条综合标准均有[对应依据](archive/2026-12-24-0009-integrated-exploration/verification/coverage.md)。规则核对、样例实测和用户体验分别记录，详见[就绪检查与验证限制](archive/2026-12-24-0009-integrated-exploration/verification/readiness.md)。

[安装与管理](../docs/management.md)列出五个平台文件及验证范围。发布附件另含资源基线和 `SHA256SUMS`。本版没有发布者签名或 macOS 公证，Windows x64 未做运行验证。

发布前以 Go 1.27.5 隔离重建，七个附件与验收版本逐字节一致。常规测试、竞态测试、Chromium 与 WebKit 离线演练通过。在 Apple 芯片 Mac 上用正式 0.1.0 安装验证个人和项目分别升级，均保留原五项，可按需[增装专业探索](../docs/management.md#020-按需接入)。

本次交付没有改变[首版变更](changes/v0.1/change.md)的独立验收状态。[Hook 增强](changes/hook-enhancement/change.md)与[CLI 在线更新](changes/cli-online-update/change.md)继续搁置。

## 2026-12-24 · 八项专业探索使用示例

更新 [README 的八项专业探索](../README.md#八项专业探索)，为每项 Skill 配上独立提问和预期收获，用支付案例展示按需组合、反证与从地图继续追问。已核对案例数字、链接和锚点，在 Chromium 中检查不同宽度下的排版、折叠答案和离线演示操作，演示回归通过。

## 2026-12-24 · README 协作体验与产品迭代案例

按用户场景重排 [README](../README.md)，新增[能力协作图](../docs/assets/collaboration.svg)与[支付案例旅程图](../docs/assets/payment-journey.svg)。将模拟调查和假设的看板改进分开叙述，展示专业发现如何支持共创、验收和下一次迭代，补充项目知识的留存选择。已核对十三项 Skill、安装示例、案例数字和链接。Chromium 本地预览检查四档宽度、图片、导航与折叠内容，离线演示回归通过。

## 2026-12-24 · 围绕三个核心价值重组文档

[首页](../README.md)用同一批支付订单串起深入理解、共同创造和持续演化。将安装选择、独立提问、能力协作、跨会话接续和案例推演分别放到[首次使用](../docs/getting-started.md)、[专业探索](../docs/exploration.md)、[产品共创](../docs/collaboration.md)、[项目知识](../docs/knowledge.md)和[支付案例](../docs/payment.md)，保留原始材料和离线演示。核对了首页及六篇指南的本地链接、十三项 Skill 入口、安装与试用命令和案例计算。Chromium 本地四档宽度预览、离线演示操作和回归通过，安装管理指南中的两张宽表在手机上可横向滚动。

## 2026-12-24 · 协作故事与第一次使用

[首页](../README.md)用支付调查、共创对话和退款接续展示关键取舍如何成为验收依据，恢复能力全景。[首次使用](../docs/getting-started.md)新增无需准备材料的外卖练习，专题指南补充独立调查、共创与接续示例，区分离线试算和实际 AI 使用。核对七页文档的本地引用、命令和数据，Chromium 四档宽度预览、演示操作及离线回归通过。用 0.2.0 正式版在临时个人目录和空项目验证 Codex 默认接入、单项试用和组合启用。CLI 验证限安装与引导，未验证新会话自动选用或外部用户体验。

## 2026-12-24 · 真实开发案例与在线体验

[首页](../README.md)加入调查与原型的浏览器截图、验收反例和接续示例。[开发案例](../docs/building-evospec.md)沿真实反馈追到决策、规格、验收和复验，区分实际开发过程与合成材料。[首次使用](../docs/getting-started.md#换个会话试试)增加可选的单条记录与跨会话练习。

[GitHub Pages](https://kangapp.github.io/EvoSpec/) 从独立的 [gh-pages 分支](https://github.com/kangapp/EvoSpec/tree/gh-pages)根目录发布。该分支只含空的 `.nojekyll`、[调查页](../examples/exploration/index.html)和[看板原型](../examples/exploration/prototype.html)。后续修改演示时需将对应 HTML 同步到该分支，主分支更新不会自动部署。

核对文档链接、案例计算、四档宽度排版和折叠内容。Chromium 与 WebKit 实测在线调查、原型、离线下载和回归，线上两页及下载文件与源码一致。在 macOS ARM64 临时个人目录和空项目中用 0.2.0 验证 Codex 安装、启用与十三项检查。未在新的真实 AI 会话中验证练习回答。

## 2026-12-24 · 按场景查阅的 Skill 使用手册

[首页](../README.md)按任务提供十三项能力的使用示例与预期成果。[专业探索](../docs/exploration.md)和[核心 Skill](../docs/collaboration.md)两篇手册为每项能力提供两个可单独使用的请求。[组合指南](../docs/combinations.md)按十二个场景说明分工、追问方式和结果检查方法。首次使用、支付案例与项目知识指南同步调整，保留在线演示和真实开发记录。

核对九页文档的本地链接、标题锚点、Skill 名称与示例覆盖、案例计算及安装示例。Chromium 本地预览检查四档宽度、图片和折叠内容。未逐条在真实 AI 会话中执行示例。

## 2026-12-24 · Skill 成果示例与 SDD 开发实践

[首页](../README.md)按目标引导查阅，[首次使用](../docs/getting-started.md#选择第一次体验)提供七个任务入口。[专业探索](../docs/exploration.md)和[五个核心 Skill](../docs/collaboration.md)补齐每项三条独立请求、可展开的成果示例和常用搭配。新增[开发与持续迭代](../docs/development.md)，用报表导出说明从想法、授权到验收、交付和后续改动的用法。[日常速查](../docs/faq.md)集中说明范围调整、接续、保存与调用排查。

核对本地链接和标题、十三项名称与三十九条请求的对应关系、案例计算和安装片段。Chromium 本地预览检查十一页文档在四档宽度下的布局和图片，逐项展开、收起十三份示例。示例用于说明结果和证据边界，未在真实 AI 会话中逐条执行。

## 2026-12-24 · 安装、更新与退出速查

[快速开始](../README.md#快速开始)提供首次安装、更新版本、停用与卸载的可复制请求。区分个人更新、项目更新与增装，分开说明停用项目引导和卸载个人安装的影响。对照管理指南核对操作范围、文档锚点与请求中的指南地址，首次安装请求保持不变。仅更新文档，未执行环境变更。
