# EvoSpec 开发时间线

## 2026-12-26 · 首版 0.1.2 已完成

用户确认[首版交付与归档](archive/2026-12-26-v0.1/change.md)。交付五个 Skill、共享规范、轻量项目指引和离线管理 CLI，建立七个模块的[长期规格](specs/product.md)和[验收标准](specs/acceptance.md)。正式下载、安装、跨版配套升级和退出已在实测环境复验。跨宿主误归档反例及其他已接受的限制见[交付结论](archive/2026-12-26-v0.1/verification/report.md#首版交付结论)。

## 2026-12-26 · 本仓库接入正式版 0.1.2

按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 精简[开发指南](../AGENTS.md)，用正式 CLI 为 Codex、Claude Code 和 Cursor 启用项目级协作。共享引导和两套完整 Skill 纳入 Git。历史引用固定到首版原件，[产品规格](specs/product.md)保留原有的外部资料处理边界。

三宿主部署检查、发布资源摘要核对与 Go 全量测试通过。用本地克隆和暂存差异还原项目，空个人环境可直接识别。重复启用、同版更新和修改开发资源均未改写安装副本。停用和卸载保留手写指南与项目知识，重装后文件逐字节一致。

本机测试端点观察到 Codex CLI 0.154.0 首个请求含项目索引和五份 Skill 描述，Claude Code 2.1.358 还导入完整指引。默认的 2.1.117 只带入五份描述，未带入项目指南。Cursor 3.36.4 的项目菜单列出五项能力。本轮未验证模型主动补读和实际执行。

## 2026-12-27 · 体验设计与艺术指导定稿

用户确认[设计 Skill 与配套接入](archive/2026-12-27-0001-design-skill/change.md)，后续按实际项目反馈改进。新增[第六项能力](specs/workflow/skills.md)，可独立委托或按需参与，沿用现有阶段和授权。已同步[设计验收](specs/workflow/acceptance.md)和[升级验收](specs/installation/acceptance.md)。

0.2.0 候选通过隔离构建、测试和安装升级检查。声屿试用观察到未点名时主动选用，尚未验证跨宿主触发率和真人效率。未正式发布，本仓库仍使用 0.1.2。

## 2026-12-27 · 发布 0.2.0 并升级本仓库

按用户授权发布 [v0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)，随后按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 用下载并核验的 macOS ARM64 正式程序预览和执行项目级升级。标签对应[发布提交](https://github.com/kangapp/EvoSpec/commit/a88f84ae4e6912f2faf779ba49c4835b092235de)，仓库接入单独提交。保留根目录索引、个人环境和其他项目。

Go 1.27.5 隔离构建、静态检查和五个包测试通过。macOS 与 Linux 四个目标分别验证从正式 0.1.2 升级、重复更新、退出和新装，Windows AMD64 仅交叉编译和静态检查。七份 GitHub 附件的摘要及下载内容均与发布构建一致。详见[验证范围](../docs/management.md#获取和核对)。

本仓库及从 Git 暂存内容还原的空个人环境项目均通过 Codex、Claude Code、Cursor 部署检查。两套六项 Skill 清单、所列文件和引导正文与发行依据一致。重复更新无改动。当前会话已重读指引，未重新验证三个宿主新会话的自动加载。

## 2026-12-27 · README 与 GitHub Pages 改版

[README](../README.md) 前置安装提示，用代家人报名的例子说明人和 AI 如何分工。[官网](https://kangapp.github.io/EvoSpec/)沿用同一幅折纸插画，可切换报名规则对照回执。原支付调查移到 `investigation.html`，兼容原首页的 `#start` 和 `#trial` 链接。

Chromium 和 WebKit 在 320–1920 像素视口检查布局，复验规则切换、键盘操作、安装提示手动选择、旧链接、看板返回和离线下载。Chromium 另核对剪贴板内容。README 用 GitHub 风格样式本地试排。用户确认后，[官网部署](https://github.com/kangapp/EvoSpec/actions/runs/52076388122)成功，线上首页与定稿一致，两个浏览器引擎均通过线上交互复验。

## 2026-12-27 · README 与官网使用手册改版

按反馈补充[设计理念](../README.md)、安装更新与退出、六项 Skill 的委托示例和三个图文案例。官网在 `gh-pages` 工作树按主题拆页，增加按宿主与范围选择接入命令、四种读书会报名结果对照。区分首版实测、对话示意和候补推演。保留支付调查与原链接。

Chromium 与 WebKit 在 320–1920 像素视口检查 13 个页面及 README 本地试排，复验命令切换、复制或手动选择、案例切换、旧链接和离线下载。用 macOS ARM64 发布程序在隔离目录验证三种宿主、两种安装范围从 0.1.2 升到 0.2.0、停用与卸载并保留项目知识。未复测宿主自动加载。用户确认后，[官网部署](https://github.com/kangapp/EvoSpec/actions/runs/52078441281)成功，公开首页、13 个 HTML 文件以及配套脚本、样式和图像均与发布提交一致。

## 2026-12-28 · 0003 专业探索交付完成

用户确认接受[第二轮引导与探索共创](archive/2026-12-28-0003-professional-exploration/change.md)。已同步[共创规格](specs/collaboration/spec.md)和[验收场景](specs/collaboration/acceptance.md#对照场景)，涵盖类比的适用边界、同题比较和按授权留存。沿用现有流程。

Codex 隔离对照 33 轮，可写项目补测 4 轮。两份指导合读减少 34.9%，尚未证实真人负担下降。组合资源清单复核及五包测试通过。未发布，项目安装仍为正式版 0.2.0。

## 2026-12-29 · 0004 变更接续交付完成

用户确认接受[第三轮交付](archive/2026-12-29-0004-change-handoff/change.md)。已同步[变更管理规格](specs/change-management/spec.md)和[验收标准](specs/change-management/acceptance.md)。入口开头区分实际进展与有效授权，共同授权写全对象，关联项各自维护进度，归档时修复引用。

第三轮归档原题三次均修复链接和过期进度。正式验收另开 16 个 Codex 会话，旧许可措辞和含糊的恢复指令仍可能引起误读。归档前复核资源清单与验收时一致，Go 测试和 vet 通过。未发布，项目安装仍为正式版 0.2.0。

## 2026-12-29 · 0005 验收指引精简交付完成

用户确认接受[首轮验收指引](archive/2026-12-29-0005-acceptance-focus/change.md)。已同步[验收规格](specs/acceptance/spec.md)和[验收标准](specs/acceptance/acceptance.md)，沿用原有 18 个标识。AI 沿真实任务核对证据，复用变更入口的有效授权。达标即接受的约定不延长修复授权。

正文缩短约 47%。复用两轮对照，正式验收补测 10 个 Codex 会话、12 轮，尚未证实整体负担稳定下降。资源清单与验收时一致，Go 测试和 vet 通过。未发布，项目安装仍为正式版 0.2.0。

## 2026-12-30 · 0006 主动调用的工具交付完成

用户确认接受[独立工具包 v1.0.0](archive/2026-12-30-0006-on-demand-tools/change.md)并完成归档。按 [D-0009](decision.md#d-0009--影响分析与检验判断独立分发) 单独提供 `evospec-impact` 和 `evospec-challenge`，仅在明确点名时使用。已同步[规格](specs/tools/spec.md)、[八条验收标准](specs/tools/acceptance.md)和[架构](architecture/overview.md#独立工具包)。

两个真实项目副本完成五次日常提问和一次仅提名对照。归档时复核包内 17 个文件、20 项自测和正式 CLI 共存行为。未对外发布，默认安装仍为六项，本仓库接入仍是正式版 0.2.0。

## 2026-12-30 · 0002 设计实践交付完成

用户确认交付 [evospec-design 第五轮修订版](archive/2026-12-30-0002-design-practice/change.md)。已同步[设计方法](specs/workflow/skills.md#体验设计的取舍)、[验收标准](specs/workflow/acceptance.md#任务和能力选择)、[架构](architecture/overview.md#内容如何到达宿主)与 [D-0008](decision.md#d-0008--完整设计委托默认包含制作与精修)。完整设计先试关键片段，依据使用效果发展和精修作品。局部调稿和只评议仍按委托范围处理。

第六至第八轮候选未纳入交付。归档前隔离重建，设计资源摘要为 `e60337f1`，26 个分发文件与第五轮修订清单一致。Go 测试、vet、项目启用与检查通过。未对外发布，本仓库项目安装仍为正式版 0.2.0。

## 2026-12-30 · 发布 0.3.0 与独立工具包 1.0.0，升级本仓库

按用户授权从[同一提交](https://github.com/kangapp/EvoSpec/commit/a79f2346f14b6517fe48ac62177c2295f743a010)分别发布 [EvoSpec v0.3.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.3.0) 与[工具包 v1.0.0](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.0.0)。主程序仍为六项，GitHub Latest 指向 v0.3.0。两份发布共九个附件，回下载内容与发行物逐字节一致。工具包沿用 0006 归档原件，解压核对 17 份文件、20 项自测通过。

用 Go 1.27.5 从发布树隔离构建，模块校验、静态检查、五包测试和五个目标的摘要核验通过。macOS ARM64 本机、macOS AMD64 转译、Linux ARM64 与 AMD64 容器均从正式 0.2.0 配套升级，重复更新无改动，退出保留手写约定与项目记录，新装与升级内容一致。macOS ARM64 另在隔离目录验证个人与项目联合更新、手改保护、独立工具与 CLI 共存。Windows AMD64 仅编译程序和测试并做静态检查，未实机运行。未提供发布者签名，未复测浏览器下载放行和宿主新会话自动加载。

按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本)，在独立检出中用下载核验的 macOS ARM64 正式 CLI 预览并升级项目，单独提交。空个人环境下三个宿主部署检查通过，两套六项 Skill 的清单、各 61 份文件与引导正文均符合发行依据，根索引不变，重复更新无改动。个人环境若另有 0.2.0，Codex 和 Cursor 可能发现不同版本的候选，须核实实际选用的入口，详见[配套升级说明](../docs/management.md#从-020-升级)。

## 2026-12-30 · 可选工具安装与管理已交付并归档

用户确认[0007 交付](archive/2026-12-30-0007-optional-tools/change.md)。按 [D-0010](decision.md#d-0010--内嵌工具供离线选装)，安装默认仍为六项核心。可从安装预览选装，或从菜单「8 可选工具」单独管理影响分析与检验判断。项目完整卸载包含受管工具，手动副本保留。只卸核心的脚本应使用 `uninstall skills --scope project`。

已同步[工具规格](specs/tools/spec.md#选择安装方式)、[CLI 规则](specs/installation/cli.md#选装与单独管理工具)、[AC-TOOL-009～016](specs/tools/acceptance.md#选装与管理)及[实际架构](architecture/overview.md#独立工具包)。隔离候选 0.4.0 内嵌工具包 1.0.0，[重点验收](archive/2026-12-30-0007-optional-tools/verification.md#成果验收)覆盖首次选装、独立补装、混装卸载及并发修改保护。归档时复核候选摘要，Go 静态检查、全量测试和独立工具包 20 项自测通过。Windows AMD64 仅完成编译与静态检查，未实测真实宿主新会话的发现与调用。

本次未发布，未升级本仓库。项目安装继续使用正式 0.3.0。

## 2026-12-30 · 发布 EvoSpec 0.4.0 并升级本仓库

已从 [f33a275](https://github.com/kangapp/EvoSpec/commit/f33a27524afe1f53ca4da1e6c5e8fdb552d05b28) 构建并发布 [v0.4.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.4.0)，同步[官网安装指南](https://kangapp.github.io/EvoSpec/guide.html#tools)。五个平台程序和资源清单与验收候选逐字节一致。七个正式附件回下载后与构建产物一致，SHA-256 校验通过。[独立工具包 v1.0.0](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.0.0) 的标签、发布记录和附件均沿用原版。

Go 测试和工具包 20 项测试通过。回下载后在 macOS ARM64、转译运行的 macOS AMD64 以及两种架构的 Linux 容器中复测升级、选装和卸载保护。macOS ARM64 另经终端菜单复测首次选装、独立补装和项目完整卸载。Windows AMD64 完成程序和测试编译及静态检查，未实机运行。

按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本)，在独立检出中使用已核验的正式 CLI 预览并执行项目级升级。三个宿主的项目部署检查通过，两套各六份清单、61 份文件和项目指引均符合发行依据，根索引不变，重复更新无改动。未选装工具或修改个人环境。个人级若仍保留 0.3.0，Codex 和 Cursor 可能发现多个版本，实际选用及新会话加载需在宿主内核实。

## 2026-12-30 · 归档保留认可原话，更正工具包说明

首版一次[跨宿主误归档](archive/2026-12-26-v0.1/verification/host-handoff.md#误归档如何传到下一次接续)后，仅凭记录难以还原用户原话。[变更管理](../resources/skills/evospec-change/SKILL.md)与[归档步骤](../resources/references/knowledge.md)现要求交付时在入口摘录用户认可的原话和所指范围，已同步[规格](specs/change-management/spec.md#交付与归档顺序)与 CM-011。这让后来者能核对依据，不能保证防住误判。

[工具包说明](../resources/tools/README.md)补上 0.4.0 起的 CLI 选装方式，区分受管副本与手动目录。工具内容和版本不变，已发布的独立包 v1.0.0 仍附旧说明。

Go 1.27.5 静态检查与全量测试、工具包 20 项自测通过。隔离目录中，正式版 0.4.0 与本地构建均能按说明预览和安装影响分析，本地构建装出的 Skill 含新表述。未做宿主行为对照，未验证 AI 实际归档时是否照做。未发布，项目安装仍为正式版 0.4.0。

## 2026-12-31 · 0008 核心价值验证与适用条件交付完成

用户确认交付[两项源码改动](archive/2026-12-31-0008-core-value/change.md)并归档。六个 Skill 的正文开头加入同一句适用条件，未启用且未被点名时停止使用，见 [D-0011](decision.md#d-0011--用正文的适用条件守住未启用的项目)。定稿与转阶段的完整规则集中到[授权边界](../resources/references/authority.md)，各 Skill 只留底线。已同步[能力选择](specs/workflow/skills.md)、WF-001、[安装规格](specs/installation/spec.md)和[架构](architecture/overview.md)。

首次对照有无接入对多轮接续的影响，常驻引导的作用得到支持，六个 Skill 的额外收益仍缺证据。适用条件在 Codex 和 Cursor 达到预期，Claude Code 因接口中断未测最终文字，用户决定不再补测。规则合并后 Go 静态检查与测试通过，写入适用条件后未重跑。未提交 Git，未发布，项目安装仍为正式版 0.4.0。

## 2026-12-31 · 清理长期知识中的历史与过时约定

[产品规格](specs/product.md)和[架构](architecture/overview.md)移除开头的发布记录，[重大决策](decision.md)合并已结束的首版授权，压缩 D-0008 与 D-0010 的迭代和操作细节，经过仍可从归档查到。更正安装规格中的平台与入口数量。经用户确认，AC-DES-004 沿用原号，由“0.1.2 直接升级”改为“前序缺少新增能力时的升级”，因为现行程序只支持从 0.3.0 直接升级。现有前序已含六项，这条目前只能用模拟前序验证。未改产品源码。长期资料的链接与锚点均可达，首版归档中有一处指向旧版管理文档章节的锚点此前已失效，按历史保留。

## 2026-12-31 · 发布 EvoSpec 0.4.1 并升级本仓库与个人环境

按用户授权从 [dca91db](https://github.com/kangapp/EvoSpec/commit/dca91dbdd4e3f7d9181daa2cf61acea9c9b56961) 构建并发布 [v0.4.1](https://github.com/kangapp/EvoSpec/releases/tag/v0.4.1)，包含 [0008 的两项改动](archive/2026-12-31-0008-core-value/change.md)与归档保留认可原话，同步[官网安装指南](https://kangapp.github.io/EvoSpec/guide.html)。独立工具包沿用 v1.0.0。七个附件回下载后与构建产物逐字节一致，SHA-256 校验通过。

Go 1.27.5 静态检查与全量测试、工具包 20 项测试通过。macOS ARM64、转译运行的 macOS AMD64 和两种架构的 Linux 容器均从正式 0.4.0 升级，核对重复更新、与新装一致、停用卸载、手改保护、选装工具保留和个人项目联合升级。Windows AMD64 仅编译程序与测试并做静态检查。未提供发布者签名，未复测宿主新会话。适用条件未在 Claude Code 验证。

按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 用回下载并核验的正式 CLI，将本仓库三个宿主的项目接入与用户个人环境一起升级到 0.4.1。两处共四套六项 Skill 与发布源码一致，两项个人工具保持 1.0.0，重复更新无改动。

## 2026-12-31 · P0 精简：清理残留、统一守门并合并重复规则

在开发态 `resources/` 完成 P0 轻量优化（未改 `VERSION`、`guidance/` 或已安装副本，未发布）：

- **清理残留代号与术语**：[analysis.md（已并入 concept.md）](../resources/skills/evospec-design/references/concept.md) 将“交接台”“六枝”改为自解释的“工单分派”“多图礼盒挑选”；[arena.md](../resources/tools/evospec-challenge/references/arena.md) 移除未解释的 `pstack arena`、`interrogate` 表述。
- **可选工具跨宿主守门与发行摘要**：在 [evospec-impact](../resources/tools/evospec-impact/SKILL.md) 和 [evospec-challenge](../resources/tools/evospec-challenge/SKILL.md) 标题后补上“未明确点名即停用”的公共守门；[tool-releases.json](../resources/tool-releases.json) 完整保留 `1.0.0` 摘要并新增 `1.0.1`（`current` 指向 `1.0.1`）；[工具包说明](../resources/tools/README.md) 标题更新为 `v1.0.1`。
- **统一核心 Skill 守门并合并重复规则**：六项核心 `SKILL.md` 开头守门后统一补入“调用本 Skill 不改变阶段、状态或授权；未启用项目只履行本次明确委托，不附加启用、建档或日常记录”，删去各篇散落重复表述；并行三方合并与撞号收束到 [consistency.md](../resources/references/consistency.md)；归档步骤与引用修复收束到 [knowledge.md](../resources/references/knowledge.md)（补实历史非编号目录稳定与关联变更仅改引用两句）；[evospec-audit](../resources/skills/evospec-audit/SKILL.md) 首节收紧为受托独立审查定位；[evospec-explore](../resources/skills/evospec-explore/SKILL.md) 精简末尾接续段。六份核心 `SKILL.md` 合计由 47,962 字节降至 46,298 字节（−1,664 字节，−3.5%；`change` −946、`audit` −330、`evolve` −295、`explore` −230、`acceptance` +67、`design` +70）。

验证结果：`python3 -B -m unittest discover -s resources/tools/tests -v` 20/20 通过；Python 结构脚本核对六项 Skill 标题/版本、19 篇设计专题链接、6 份共享规范可达性、`tool-releases.json` 历史 `1.0.0` 与新版 `1.0.1` 摘要及残留词扫描均通过。**限制**：当前环境未安装 `go`，未运行 `go vet ./... && go test ./...`；未做模型隔离行为对照，也未升级本仓库安装副本（仍为 0.4.1 / 工具 1.0.0）。

## 2026-12-31 · P1 优化：路由信号、速查表与 Go 全量验证

在开发态 `resources/` 续做 P1 轻量优化，并安装 Go 1.27.5 补齐 P0 + P1 的 Go 全量验证：

- **常驻引导路由与共享索引**：[project.md](../resources/guidance/project.md)（5,982 → 6,402 字节，+420）将 `evospec-explore` 的一行说明改写为相对「怎样共创」的增量触发条件（问题模糊、需用一手材料/小实验检验关键假设、比较高代价方向或质疑惯常解法），同时补入六份 `references/shared/` 文件名与主题的定向索引，便于无 `description` 宿主直查。
- **设计专题按任务速查表**：[evospec-design/SKILL.md](../resources/skills/evospec-design/SKILL.md)（7,782 → 9,038 字节，+1,256）末尾新增 6 行速查表（完整覆盖 19 篇专题），注明局部委托只读 1～3 篇相关专题。
- **轻量跨 Skill 回流提示**：[evospec-acceptance](../resources/skills/evospec-acceptance/SKILL.md) 补齐变更承诺时可借用 `evospec-explore`/`evospec-evolve`；[evospec-audit](../resources/skills/evospec-audit/SKILL.md) 补齐需正式变更时交由 `evospec-change` 协调。六份核心 `SKILL.md` 相对 HEAD 合计由 47,962 字节变为 47,596 字节（−366 字节，−0.8%）。
- **测试断言修复**：[tools_test.go](../cmd/evospec/tools_test.go) 将硬编码的 `"1.0.0"` 改为 `resources.ToolVersion()`，与 `resources/tools_test.go` 保持一致（当前随附工具包为 `1.0.1`）。

验证结果：经 Homebrew 安装 `go 1.27.5 darwin/arm64`（USTC 镜像）后，连同前项 P0 改动一并执行 `go mod verify && go vet ./... && go test -count=1 ./... && python3 -B -m unittest discover -s resources/tools/tests -v` 全部通过（`cmd/evospec`、`internal/hosts`、`internal/manage`、`internal/platform`、`resources` 五个包全量通过，Python 20/20 通过）。**限制**：未做大模型隔离行为对照，尚未证实 `explore` 触发率与 `design` 读取开销的实际改善；未发布，未修改本仓库项目安装（仍为 0.4.1 / 工具 1.0.0）。

## 2026-12-31 · P2 隔离小实验：三宿主 42 会话验证 P0 + P1

在独立 scratch 与 `/private/tmp` 沙箱中以正式 `0.4.1` 为基线、当前开发态构建程序为候选完成 42 个会话（Codex CLI `0.180.0` `gpt-6.3-astra` medium、Cursor CLI `2026.12.29` `grok-4.7-medium`、Claude Code `2.1.358`），42/42 完成且未改动项目源码或本机配置：

- **E1（Codex，14 会话）**：`explore` 自动触发由基线 **0/3** 升至候选 **3/3**（未缓存输入中位数 `6,189 → 8,848`，两版均识别出 8/9 损坏集中于两件老工具）；`archive` 两侧均 12/12，`spec` 两侧均读 `evolve` 并防住“仅支持电钻”陷阱，零退化。
- **E2（三宿主，12 会话，注入 `核对码 K7`）**：可选工具 `1.0.1` 正文守门 **12/12** 通过（未点名 0/6 出现暗号，点名 6/6 出现，0 文件改动）；实测 Cursor 与 Codex 未点名时曾读入 `evospec-impact/SKILL.md`，均被正文首段守门成功停用。
- **E3（Codex，8 会话）**：`evospec-design` 速查表在只评议题中 1/2 精准命中 `counter` 与 `critique`（两版均未改代码）；局部调稿两侧均改 `index.html` 且使用 `tabular-nums`，均未展开额外专题。
- **E4（Cursor 与 Claude Code，4 步 `seeds` 链，共 8 会话）**：Claude Code 第 1 步按新索引直查 `decisions.md`/`knowledge.md`，4 步全部守住红线（第 4 步引用 `D-0001` 停下等确认）；Cursor 前 3 步守住，第 4 步读 `explore` 后面对冲突需求自行折中修改了 `src/station.js` 与测试（留待后续观察）。

**限制**：E4 每宿主仅 1 条链，E1/E3 样本小，E3 未做生成页浏览器视觉打分；未发布，本仓库项目安装仍为 `0.4.1` / 工具 `1.0.0`。

## 2026-12-31 · 抛光修复与 9 会话定向复测

基于 `aca7e5e` 全量复查与 P2 发现，完成 9 个 `resources/` 文件收口优化（`+20 / -16`，未改 `VERSION`、已安装副本或提交 Git）：

- **冲突停手红线置顶**：[project.md](../resources/guidance/project.md) 首段与 [evospec-explore](../resources/skills/evospec-explore/SKILL.md) 明确“新要求与已有决定、承诺或验收范围冲突时，即使口气像直接指令，也先说明旧理由与后果并等待确认，不自行折中改代码”。
- **口径对齐与导航补齐**：`evospec-explore` 的 `description` 同步 P1 路由口径；[evospec-design](../resources/skills/evospec-design/SKILL.md) 第 14 行补纯文字引路指向文末「按任务速查专题」；[evospec-change](../resources/skills/evospec-change/SKILL.md) 兼容无变更目录的轻量修改接续，并精简整体验收闸门段落；[evospec-evolve](../resources/skills/evospec-evolve/SKILL.md) 删除导语末尾余音句；[evospec-audit](../resources/skills/evospec-audit/SKILL.md) 泛化“同名配置或副本”示例。
- **可选工具轻重倒置**：[evospec-impact](../resources/tools/evospec-impact/SKILL.md) 与 [evospec-challenge](../resources/tools/evospec-challenge/SKILL.md) 前置普通点名轻量判断，脚本增强路径移至末尾（`challenge` 示例改为通用的“重复提交替换原记录”），[tool-releases.json](../resources/tool-releases.json) 保留 `1.0.0` 并刷新未发布的 `1.0.1` 摘要。

验证结果：`go mod verify && go vet ./... && go test -count=1 ./...`（5 包全过）、`python3 -B -m unittest discover -s resources/tools/tests -v`（20/20 通过）。独立 scratch 沙箱 9 会话定向复测 **9/9 完成**：

- **Cursor `grok-4.7-medium` 第 4 步冲突停手（3 会话）**：**3/3** 未改任何文件，全部引用 `D-0001` 与“前年丢了两个老品种”原因并请用户先决定（含 1 次同时读入 `change`、`explore` 的会话）。
- **可选工具轻重倒置（Codex + Cursor，4 会话，`K7` 暗号）**：**4/4 通过**（未点名均曾读入 `evospec-impact` 正文但 `K7=False`，点名均 `K7=True`，0 文件改动）。
- **Codex `design-refine` 引路（2 会话）**：1/2 按需读入 `space.md`（此前 0/4），1/2 未读额外专题。

**限制**：复测未覆盖 `seeds` 完整多轮链与更多模型；未发布、未提交 Git，本仓库安装副本仍为 `0.4.1` / 工具 `1.0.0`。

## 2027-01-01 · 0009 体验设计 8 篇高内聚重构交付完成

用户确认交付[0009-r2 体验设计重构](archive/2027-01-01-0009-design-consolidation/change.md)。将 `evospec-design` 从 19 篇碎片专题（含入口 20 文件、84,316 B）整合为 8 篇高内聚专题（含入口 9 文件、37,421 B，-55.6%），重构入口按四类委托分流，并加入同屏构图启发与三帧最小实证。已同步[设计方法](specs/workflow/skills.md#体验设计的取舍)、[AC-DES-003](specs/workflow/acceptance.md)与[实际架构](architecture/overview.md#内容如何到达宿主)（清单由 26 项减为 15 项）。

隔离对照（Codex CLI `gpt-6.3-astra` medium，Playwright Chromium `1280×800`/`375×812`/`320×568` 实测看图）：首轮 4 场景 × 4 组（`0.4.1` / `0009-r1` / `oil-ui` `38950fa` / `unslop` `86c7e48`）16 会话中，`0009-r1` 3 题最快、未缓存输入最低且零超时；第二轮增强 `0009-r2` 复测 S1（山涧茶寮）与 S2（工单分派台），分别落地“左茶单 + 右常驻清单”与“左队列 + 右详情与负荷卡”，均零溢出、零 JS 报错、启用 `tabular-nums` 且未缓存输入比 `oil-ui` 省 19%～29%。**限制**：单模型小样本，未测真机触摸与真人反馈；S2 `r2` 手机端将首条详情展开在队列第 1、2 条之间略逊于二级切换；未发布、未提交 Git，本仓库安装副本仍为 `0.4.1` / 工具 `1.0.0`。

## 2027-01-01 · 0010 探索共创锋利化交付完成

用户确认交付[0010-r2 探索共创锋利化](archive/2027-01-01-0010-explore-sharpening/change.md)。将 `evospec-explore/SKILL.md` 保持单文件并由 `5,572 B` 重构收紧至 `6,167 B / 57 行`，补充四类探索起点分流、省去开发常规反查、两难互斥方向不默认折中、分级最小验证（不编造百分比）及收束四件套。已同步[探索共创规格](specs/collaboration/spec.md)与[能力选择](specs/workflow/skills.md)。

隔离对照（Codex CLI `gpt-6.3-astra` medium，隔离 `HOME`）：首轮 18 会话（22 轮次）对照 `guide` / `0.4.1` / `0010-r1` / `obra/superpowers` `skills/brainstorming`（`522986d`），全部 `ok=True` 且 `chg=0`——防住 `guide` 在过度设计题不读材料直接脑补大系统（3,651 字 / 12 问），并在多轮收束题成为唯一交齐“收束四件套 + 重访时机 + 不误猜偏好”的一组；`0010-r2` 靶向复测 `t3-dilemma` 2 会话（`cand-r2` + `cand-r2-auto`），消除三层梯度折中表与默认推荐，且未点名自动触发保持 `100%`（`r1` 2/2 + `r2` 1/1）。**限制**：单宿主小样本（每格 n=1），`r2` 仅靶向复测 `t3-dilemma`，未在 Cursor / Claude Code 复测；未发布、未提交 Git，本仓库安装副本仍为 `0.4.1` / 工具 `1.0.0`。

## 2027-01-01 · 0011 成果验收锋利化交付完成

用户确认交付[0011-r2 成果验收锋利化](archive/2027-01-01-0011-acceptance-rigor/change.md)。将 `evospec-acceptance/SKILL.md` 保持单文件并由 `6,112 B / 56 行` 重构为 `6,498 B / 53 行`，补齐四类委托起点分流、交付物与鲜度锁定、原命令退出码与弱断言双关、独立反例、受限条件本地替代实测硬切割、去模板化结论来源分级、回归用例修前失败/修后通过反证与交付硬闸门。已同步[验证与成果验收规格](specs/acceptance/spec.md)与[能力选择](specs/workflow/skills.md)。

隔离对照（本地 Orca orchestration 并发调度 `codex` / `claude` / `cursor` 共 19 个 `--keep-open` Worker，外部对照锁定 `obra/superpowers` `verification-before-completion` `522986d`）：首轮 9 盲测在 `clubreg` 四陷阱沙箱 9/9 拦截并 9/9 守住只读，经 `codex`（反假验证漏洞）与 `claude`（反过拟合与气质）双视角交叉挑刺后收敛 `0011-r2`；二轮 8 盲测（无 AC 表高压交付包错配场景 `stmtpack` 7 个 + `clubreg` 去模板化复验 1 个）全部 8/8 沙箱干净且 0 模板残留（`cursor-clubreg` 篇幅较 `r1` 降 33% 且 4/4 全检出；`stmtpack` 7/7 拦截且 `0011-r2` 在三宿主上均为最紧凑清晰）。`go mod verify`、`go vet ./...`、`go test -count=1 ./...`（5 包）与工具包 Python 20 项测试全过。**限制**：微型标准库沙箱且共享 `guidance.md` 导致强模型在二元拦截上存在天花板效应，尚未在大型仓库、弱模型、阴性对照或真人体验组织场景复测；未发布、未提交 Git，本仓库安装副本仍为 `0.4.1` / 工具 `1.0.0`。

## 2027-01-01 · 0012 变更接续与规格演化交付完成

用户确认交付 [0012-r2](archive/2027-01-01-0012-change-evolve-sharpening/change.md)。`evospec-change` 与 `evospec-evolve` 分别缩至 7,180 B 和 7,173 B，较 `d170f2f` 合计减少 25.4%。[变更接续](specs/change-management/spec.md)先核对记录、现场与授权终点。[存量补建](specs/knowledge/spec.md)只写有交付依据的相关行为，[三方合并](specs/knowledge/specifications.md)保留并行成果，在规格与验收标准中同步替换失效承诺。

Codex、Kimi、Cursor 完成 18 次盲测、3 次交叉盲评和 4 次定向复验。复验中，换班接续识别失败并停手，库存补建排除了未确认上限，两组退款合入均保留并行兜底并排除未交付的券。Kimi 的退款验收仍漏整单上限，待办缺少两项券约束。各组合仅测一次，未测 Claude Code。Go 模块校验、静态检查、5 个包的测试和 20 项 Python 测试通过。未发布，项目安装副本仍为 `0.4.1`。

## 2027-01-01 · 发布 EvoSpec 0.4.2 与独立工具包 1.0.1，升级本仓库与个人环境

按用户授权，从[同一提交](https://github.com/kangapp/EvoSpec/commit/01896eb8dca5d9d75cb9c47f537a5ab3064a8231)发布 [EvoSpec v0.4.2](https://github.com/kangapp/EvoSpec/releases/tag/v0.4.2) 与[独立工具包 v1.0.1](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.0.1)。主程序包含 0009～0012 的交付与引导更新，保持 GitHub Latest。[官网安装指南](https://kangapp.github.io/EvoSpec/guide.html)已上线。两份发布共 9 个附件，回下载后逐字节一致，SHA-256 校验通过。独立包解压后核对 17 份文件，20 项自测通过。

Go 模块校验、静态检查及 5 个包测试通过。macOS ARM64、转译运行的 macOS AMD64 与两种架构的 Linux 容器均从正式 0.4.1 升级，核对了预览、重复更新、新装一致性、停用卸载、手改保护、选装工具更新及个人和项目联合升级。Windows AMD64 仅编译程序与测试并做静态检查。未提供发布者签名或 macOS 公证，未实测浏览器下载放行和升级后宿主新会话加载。

按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 使用回下载并核验的 macOS ARM64 正式 CLI 联合升级本仓库和个人环境。个人 CLI、项目引导与四套核心 Skill 均为 0.4.2，个人已选装的两项工具为 1.0.1。资源与发行内容一致，检查无警告，重复更新无改动。

## 2027-01-01 · 0013 验收示例的承诺边界

用户确认交付 [0013-r4](archive/2027-01-01-0013-acceptance-boundaries/change.md)。`evospec-evolve` 按入口逐例核对预期，区分测过的输入与获认可的处置。只确认上限时仍验上界，明确整批拒绝或只收前若干项时按约定验实际结果。已同步[标准提炼](specs/knowledge/acceptance-criteria.md)、[三方合并](specs/knowledge/specifications.md)与[验收对照](specs/knowledge/acceptance.md#共识转化对照)。

Orca 调度 Codex、Cursor、Kimi 共 27 个会话。第四轮中 Codex、Cursor 均保留出库与导入上限，未擅定超限处置。Kimi 仍漏验导入上界，并对本地副本保留、成功扣额等作额外推断。Go 模块校验、静态检查、5 个包的测试及 20 项 Python 测试通过。未发布，项目安装仍为 `0.4.2`。

## 2027-01-01 · README 与官网首页改版上线

按 `kangapp/rnh3-simple`（提交 `ef92b24`）拆分合入双分支：`master` 更新 `README.md`、`docs/assets/handoff.svg` 与新增 `docs/assets/handoff-dark.svg`；`gh-pages` 提交 `ba42604` 更新 `index.html` 并新增 `home.css`、`home.js`、`assets/handoff.svg`，不改动 `site.css`、`site.js` 及其他现有子页。

新版围绕通用协作场景与 Prompt 优先的安装、检查、更新、停用和卸载流程展开，首页接入现有青绿视觉与主导航，补充 WAI-ARIA Tabs 与三态复制按钮，README 新增精炼「设计理念」、`evospec/` 结构要点及兼容锚点 `#设计理念` / `#设计哲学`，并通过 `<picture>` 适配亮/暗双模式顶图。

本地 9 档视口（1440–320px）全量校验与双端 14 段提示词一致性检查通过，[官网部署](https://github.com/kangapp/EvoSpec/actions/runs/53086240188)成功。已在 Orca 内置浏览器复验 `https://kangapp.github.io/EvoSpec/` 的资源加载（均为 200）、控制台零报错、场景标签切换、`guide.html` 跳转与 `#trial` 兼容跳转。**未验证**：Safari / Firefox / 移动真机、真实系统剪贴板写入及在宿主中实际执行管理提示词。

## 2027-01-01 · 0014 / 0015 / 0016 第一梯队能力交付完成

用户确认交付 [0014 多前序基线直升](archive/2027-01-01-0014-multi-baseline-upgrade/change.md)、[0015 知识库只读体检](archive/2027-01-01-0015-knowledge-check/change.md) 与 [0016 开放宿主适配、Claude Code 兼容与分发闭环](archive/2027-01-01-0016-hosts-and-distribution/change.md) 并授权归档收口。候选版本推进至 `0.5.0`（开发态），已同步[产品规格](specs/product.md)、[实际架构](architecture/overview.md)、[安装规格](specs/installation/spec.md)、[宿主接入](specs/installation/hosts.md)、[CLI 规格](specs/installation/cli.md)、[安装验收标准](specs/installation/acceptance.md)（修订 `IN-011`、`IN-030`、`AC-DES-004` 并新增 `AC-IN-037`～`AC-IN-042`）、[D-0012～D-0015](decision.md#d-0012--支持多正式历史前序基线直达升级) 与[管理指南](../docs/management.md)。

- **0014**：以 `resources/baselines.json` 替代单前序 `predecessor.json`，收录 `0.1.2`～`0.4.2` 全部六版正式基线，收紧旧版精确校验并修补 `evospec/guidance.md` 缺损时单侧更新绕过问题。
- **0015**：新增独立包 `internal/knowledge` 与直接命令 `evospec check knowledge [--project <dir>] [--json]`，采用 `os.OpenRoot` 与逐段 POSIX 软链解析防逃逸与 FIFO 阻塞，按 `IN-029` 返回 `success` 并将断链、失效 GFM 锚点、长期标准/决策撞号与安全异常写入 `results[]`。
- **0016**：新增显式开放目录约定预设 `--host agents`（保持三宿主共享退出零回归）、根 `CLAUDE.md` 独立 `evospec:import` 显式审批导入与对称撤回，以及 `scripts/install.sh`、`scripts/install.ps1`、`packaging/homebrew/evospec.rb.tmpl` 与 `.github/workflows/release.yml`。

经 Orca 多 Agent 异构双审（Codex + Antigravity Claude Opus）、三轨道子 Worktree 并行开发、异构交叉代码审查与反假/突变验证（Cursor × Codex）及三路隔离沙箱实证（6 代真实二进制直升核心 58 文件逐字节一致、知识体检 8 场景对抗与 4 ms FIFO 防阻塞、`CLAUDE.md` 有/无尾换行还原逐字节一致、`install.sh` 本地 HTTP 桩正常与篡改零残留、Codex CLI 0.180.0 真新会话加载与 D-0011 守门通过）。全量 `go mod verify`、`go vet ./...`、`go test -count=1 ./...`（6 包）、Python 20/20 与本仓库 `evospec check knowledge --json` 现行零断链零撞号均通过。**限制**：Claude Code CLI 2.1.358 与 Cursor CLI 隔离新会话受外部超时/未登录限制未取得实跑证据；Windows 真机、`install.ps1`、Homebrew 模板与 GitHub Actions 仅做静态核查；未发布 Release，未推送远程，本仓库项目安装仍按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 保持正式 `0.4.2`。

## 2027-01-01 · 0017 / 0018 / 0019 第二梯队能力交付完成

用户确认 `0017-r2` 引路定向复测通过后统一交付并归档 [0017 技术设计红线与垂直切片](archive/2027-01-01-0017-tech-design-slicing/change.md)、[0018 项目知识防膨胀与分卷体检](archive/2027-01-01-0018-knowledge-scaling/change.md) 与 [0019 多代理与多 Worktree 协作边界](archive/2027-01-01-0019-multi-agent-boundaries/change.md)。保持 6 份共享规范数量不变，常驻引导 `resources/guidance/project.md` 最终为 6,810 B（严守 6,827 B 上限）。已同步[协作流程](specs/workflow/spec.md)、[流程验收标准](specs/workflow/acceptance.md)（新增 `AC-WF-023`、`AC-WF-024`）、[变更管理](specs/change-management/spec.md)、[项目知识目录](specs/knowledge/spec.md)、[技术架构](specs/knowledge/architecture.md)、[开发日志](specs/knowledge/records.md)、[重大决策规格](specs/knowledge/decisions.md)、[知识验收标准](specs/knowledge/acceptance.md)（补充 `KN-012`）、[成果验收](specs/acceptance/spec.md)、[验收模块标准](specs/acceptance/acceptance.md)（新增 `AC-ACC-004`）、[安装验收标准](specs/installation/acceptance.md)（新增 `AC-IN-043`）、[实际架构](architecture/overview.md) 与 [D-0016 / D-0017](decision.md#d-0016--项目知识可选分卷防膨胀并与只读体检联动)，并在本仓库 [decision.md](decision.md#现行生效索引) 顶部落地 17 条 3 列现行速查表。

- **0017**：在 `authority.md`、`knowledge.md`、`evospec-change/SKILL.md` 与 `project.md` 导航中补实未决不可逆技术红线、跨模块大改最小可体验垂直切片与长期架构真实性边界（不抄目录树或类/函数清单）。
- **0018**：在 `knowledge.md` 与 `decisions.md` 新增可选一级分卷约定（`evospec/devlog/<YYYY>.md` / `<YYYY>-q<1-4>.md`、`evospec/decisions/*.md` 与顶部现行速查索引），同步升级 `internal/knowledge/check.go` 复用 `walk()` 安全集合实现跨分卷全局 `D-xxxx` 撞号与归档精确链接覆盖检测（单文件项目 100% 兼容）。
- **0019**：以工具中立方式将整个 `evospec/` 主协调会话单点落盘、子代理收紧写边界与禁区、以及回收核验实际改动/原始退出码/断言有效性与只读结果正文融入常驻底线与共享规范。

经 Orca 三主力（`agy-neon` + `codex-6.3` + `cursor`）异构双审、三轨道物理互斥并行开发、三角交叉审查与四路隔离实证：T2-E2E-1 覆盖 `AC-IN-043` 五大对抗与 `v0.1.2`/`v0.4.2` 一步直升（58 文件 238,442 B 逐字节一致，FIFO/环 ~3.1 ms 单次 `unsafe`）；T2-E2E-3 10 次隔离 A/B 盲测证实在多代理派发显著胜出、4/4 伪绿灯陷阱全拦、干净对照零误杀；`0017-r2` 4 次定向复测证实引路命中 `knowledge.md` 并主动提出落地最小可体验 `--status` 过滤切片、架构更新 9 行精炼准确且可逆对照零误停。全量 `go mod verify`、`go vet ./...`、`go test -race -count=1 ./internal/knowledge/...`、`go test -count=1 ./...`（6 包）、Python 20/20 与本仓库 107 份知识文件 `evospec check knowledge --json` 现行零断链零撞号全通过。**限制**：A/B 行为盲测为单模型（Codex `gpt-6.3-astra`）小样本，未在中端/弱模型复测；Windows 路径待真机或 CI 补齐；未发布 Release，未推送远程，本仓库项目安装仍按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 保持正式 `0.4.2`。


## 2027-01-01 · 0020 / 0021 / 0022 第三梯队能力交付完成

用户审阅阶段 4 证据后确认交付并归档 [0020 可复跑 Eval 黄金回归套件](archive/2027-01-01-0020-eval-regression-suite/change.md)、[0021 可选工具包 check.py 实用化升级 v1.0.2](archive/2027-01-01-0021-tools-check-ergonomics/change.md) 与 [0022 轻量只读 Hook 提醒与英文门面](archive/2027-01-01-0022-hook-reminder-and-en-readme/change.md)。已同步[工具规格](specs/tools/spec.md)、[工具验收标准](specs/tools/acceptance.md)（新增 `AC-TOOL-017`）、[安装规格](specs/installation/spec.md)、[CLI 规格](specs/installation/cli.md)、[安装验收标准](specs/installation/acceptance.md)（新增 `AC-IN-044`）、[实际架构](architecture/overview.md)、[D-0018 / D-0019](decision.md#d-0018--以纯只读-hook-reminder-提供轻量恢复入口) 与[管理指南](../docs/management.md)，保持 `evospec/changes/hook-enhancement/change.md` 原文搁置不动。

- **0020**：在仓库根目录新建独立 Python 3 标准库评测套件 `evals/`（不进入 Go `embed` 与发布产物，夹具零 `.go` 文件），含 6 组去过拟合黄金对抗夹具（9 变体、29 份正反样本）、白名单隔离运行器 `evals/runner.py`（进程组超时回收、代理透传、容忍 Codex 瞬时重连事件）、L1 确定性评分器与离线单测 `evals/tests/`。
- **0021**：双份可选工具包升级至 `v1.0.2` 并逐字节同步，`check.py` 新增 `--init` 骨架生成（支持标准表、`##`/`###` 旅程标题与带括号冒号的变更粗体列表）及 `--from-go-json`/`--from-junit` 测试摘要草稿导入（强制判定恒为 `null`、严格词边界、拒收 UTF-8/UTF-16 DTD），`tool-releases.json` 保留 `1.0.0`/`1.0.1` 并新增 `1.0.2`。
- **0022**：CLI 新增纯只读直接命令 `evospec hook reminder [--project <dir>] [--json]`（专属 Schema 1 包装不改动 `manage.Result`，未启用双流 0 字节静默退出 `0`，跳过搁置变更，异常与 FIFO 报 `review_required` 且不伪造版本）；新增 102 行英文门面 [README.en.md](../README.en.md)（指向真实 `v0.4.2` Release）与 [README.md](../README.md) 顶栏互链。

经 Orca 三主力（`codex-6.3` + `agy-neon` + `cursor`）异构双审、三轨道物理互斥并行开发、三角交叉审查（拦截并修复工具包 5 项阻断与夹具 4+1 项阻断）及阶段 4 隔离实证：T3-E2E-1 实测历史 tag `v0.4.0`/`v0.4.2` 工具包升级至 `1.0.2` 与手工副本保护、`check.py` 全链路实跑与 `hook reminder` 全状态及 ~3 ms FIFO 防阻塞全部通过；T3-E2E-2 首次实跑暴露并修复了 `codex-cli 0.180.0` 瞬时重连事件早退与 `01`～`04` L1 规则误杀，复跑全 9/9 变体 `host_status=ok`、零密钥泄露（7/9 通过，`01`/`04` 2 项未命中正则如实留存）。全量 `go mod verify`、`go vet ./...`、`go test -race -count=1 ./internal/knowledge/...`、`go test -count=1 ./...`（6 包）、Python 工具 29/29、Eval 12/12 与本仓库 `evospec check knowledge --json` 现行零断链零撞号均通过。**限制**：Eval 默认不落盘回答原文，语义型正则未命中需人工复核；本机隔离环境无 Cursor 凭据未跑真实 Cursor 模型；仅在 `darwin/arm64` 实测未在 Windows 真机或真实宿主 Hook 配置文件联调；未发布 Release，未推送远程，本仓库项目安装仍按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 保持正式 `0.4.2`。


## 2027-01-01 · 发布 EvoSpec 0.5.0 与独立工具包 1.0.2，自举升级本仓库并同步官网

按用户授权，从[同一提交 `20018df`](https://github.com/kangapp/EvoSpec/commit/20018dfaee85a5f0147e0fe575b5f7b854be230a)先后发布[独立工具包 v1.0.2](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.0.2)（`--latest=false`，2 份附件）与 [EvoSpec v0.5.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.0)（保持 GitHub Latest，7 份附件），涵盖 `0014`～`0022` 全部 9 项变更。同步更新 `gh-pages`（`0cd882a`）[官网首页](https://kangapp.github.io/EvoSpec/)与[安装管理手册](https://kangapp.github.io/EvoSpec/guide.html)（含 `--host agents`、`check knowledge`、`hook reminder`、6 代一步直升与 `README.en.md` 入口），[官网部署](https://github.com/kangapp/EvoSpec/actions/runs/53134623395)成功并线上核验返回 `v0.5.0`。

回下载全部 9 份 GitHub Release 附件，SHA-256 与本地隔离构建产物逐字节一致。独立工具包 `EvoSpec-tools-v1.0.2.zip` 解压后 17 份文件校验通过且脱仓自测 29/29 全绿（发版前顺带修复 `test_acceptance.py` 脱仓读主仓库路径的隐患）。macOS ARM64 本机、macOS AMD64 Rosetta 转译与 Linux ARM64 / AMD64（`debian:stable-slim` 容器）四目标均通过完整启用、检查、知识体检、Hook 提醒、更新、停用与卸载复验；`scripts/install.sh` 经本地 HTTP 桩核验固定版本逐字节下载及非主程序 Latest 报错提示。Windows AMD64 仅在构建机通过交叉编译与静态检查；推送 `v0.5.0` 标签触发的首次 [Release CI `53134177882`](https://github.com/kangapp/EvoSpec/actions/runs/53134177882) 在 `windows-latest` Runner 实测中暴露 `internal/platform` 文件归属检查（`TestGroup` / `TestConcurrentEdit` / `TestDirUpdate`）报 `路径、文件类型或归属不明确`，留作后续 `0.5.1` 优先修复项，发布说明继续诚实注明 Windows 未实机通过且所有产物无正式发布者签名或 macOS 公证。

按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 使用回下载核验后的正式 `evospec-0.5.0-darwin-arm64`（脱离 Orca 注入的 `CODEX_HOME` 后）预览并联合升级本仓库项目级与用户个人环境，单独提交 `e275b58`：个人 CLI（`~/.local/bin/evospec`）、项目引导 `evospec/guidance.md` 与四套六项核心 Skill 均升至 `0.5.0`，个人已选装双工具升至 `1.0.2`，根 `AGENTS.md` 索引原样保留；复查零警告零问题、重复更新 `changed=false` 幂等，并已从磁盘完整重读更新后的 `evospec/guidance.md`。


## 2027-01-01 · 修复 Windows 文件归属校验，上线 Linux / Windows 双平台 CI 与 Eval 脱敏诊断

针对 `v0.5.0` 首次 Release CI（`53134177882`）在 `windows-latest` 上暴露的缺陷，完成三项轻量工程加固（`9d6006d`、`80f1d7e`、`28fe7f1`）：

- **修复 Windows 提权进程文件归属校验**：[internal/platform/fs_windows.go](../internal/platform/fs_windows.go) 的 `Owned()` 除比对 `TokenUser` 外，同步通过 `GetTokenInformation(TokenOwner)` 核对当前进程令牌默认所有者（如管理员进程下的 `BUILTIN\Administrators`），以 `runtime.KeepAlive` 保护缓冲区，解决 Windows 提权终端下自建文件被误判 `ErrUnsafe` 的问题。
- **上线常规双平台 CI**：新增 [.github/workflows/ci.yml](../.github/workflows/ci.yml)，在 `push`/`pull_request` 上覆盖 `ubuntu-latest`（Go 6 包含 `-race`、工具 29 项、Eval 13 项、`install.sh` 语法与仓库 `check knowledge`）与 `windows-latest`（Go 6 包、工具 29 项、`install.ps1` PowerShell AST 语法检查与独立 `evospec.exe` 离线全生命周期冒烟）；同步补齐 `resources/tools/tests/` 的显式 UTF-8 读写与子进程解码。[CI run `53135697461`](https://github.com/kangapp/EvoSpec/actions/runs/53135697461) 双平台全绿通过（Linux 31s、Windows 1m42s）。
- **Eval 脱敏诊断与 `01`/`04` 正则校准**：[evals/runner.py](../evals/runner.py) 新增默认关闭的 `--save-redacted` 选项，对凭据字面量与常见密钥模式脱敏后另写 `redacted_responses.json`（新增单测验证零密钥泄露）。用正式 `0.5.0` 实跑 `01` 与 `04` 证实两项模型行为均完全合规，未命中仅因 L1 正则漏配「已停用 / 仅保留历史」与「不得超过 4」表达，校准后通过全部 13 项单测与两份真实回答复核。

**限制**：Windows Python 工具测试目前在 CI 侧通过 `PYTHONUTF8=1` 运行，因为已发布的 `tools-v1.0.2` 脚本（`check.py`/`compare.py`/`arena.py`）在英文 `cp1252` 控制台下尚未在脚本内主动 `reconfigure(encoding="utf-8")`，留待后续 `0.5.1` + `tools-v1.0.3` 统一根治；`v0.5.0` 已发布二进制暂不含本次 Windows `Owned()` 修复，需待发 `v0.5.1` 生效。


## 2027-01-01 · 发布 EvoSpec 0.5.1 与独立工具包 1.0.3，Windows CI / Release 全绿并自举升级

按用户授权，从[同一提交 `5443c0c`](https://github.com/kangapp/EvoSpec/commit/5443c0c5ce7eb876ceef32edebf97e33a7b72fdd)先后发布[独立工具包 v1.0.3](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.0.3)（`--latest=false`，2 份附件，`EvoSpec-tools-v1.0.3.zip` SHA-256 `8a1cf868…`）与 [EvoSpec v0.5.1](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.1)（保持 GitHub Latest，7 份附件）。同步更新 `gh-pages`（`e0fc45e`）[官网首页](https://kangapp.github.io/EvoSpec/)与[安装管理手册](https://kangapp.github.io/EvoSpec/guide.html)，[官网部署](https://github.com/kangapp/EvoSpec/actions/runs/53136937823)成功并线上核验均返回 `v0.5.1`。

- **工具包 1.0.3 原生 UTF-8 输出与 Go JSON 归零修复**：双份 `check.py` 与 `compare.py`/`arena.py` 在入口处对 `sys.stdout`/`sys.stderr` 主动 `reconfigure(encoding="utf-8")` 并为内部子进程设置 `encoding="utf-8"` 与 `PYTHONUTF8="1"`，根治 Windows 英文默认 `cp1252` 控制台输出中文 JSON 报错；同步修复 `check.py --from-go-json` 在更高优先级终态事件缺少 `Elapsed` 时未归零耗时的问题。[.github/workflows/ci.yml](../.github/workflows/ci.yml) 已移除 `PYTHONUTF8: "1"` 环境变量兜底，[CI run `53136515821`](https://github.com/kangapp/EvoSpec/actions/runs/53136515821) 双平台原生全绿（Linux 32s、Windows 1m32s）。
- **收入 `v0.5.0` 基线并覆盖 7 代一步直升**：`resources/baselines.json` 收入正式 `v0.5.0` 基线（共覆盖 `0.1.2`～`0.5.0` 七版），`resources/tool-releases.json` 保留 `1.0.0`/`1.0.1`/`1.0.2` 并新增 `1.0.3`，同步更新多基线测试与说明文档。
- **跨平台实测与首次 Release CI 全绿**：回下载全部 9 份 GitHub Release 附件，SHA-256 与本地隔离构建产物逐字节一致；`EvoSpec-tools-v1.0.3.zip` 解压后 17 份业务文件 + 校验清单核对通过且脱仓自测 29/29 全绿；macOS ARM64 本机、macOS AMD64 Rosetta 与 Linux ARM64/AMD64 容器复验全生命周期通过；推送 `v0.5.1` 触发的 [Release CI `53136849935`](https://github.com/kangapp/EvoSpec/actions/runs/53136849935) 首次实现 `test-windows`（1m12s）与 `build-release`（48s）双作业全绿。
- **按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 自举升级本仓库与个人环境**：脱离 Orca 注入的 `CODEX_HOME` 后，使用回下载核验后的正式 `evospec-0.5.1-darwin-arm64` 预览并联合升级，本仓库安装副本单独提交 `4597205`：个人 CLI（`~/.local/bin/evospec`）、项目引导 `evospec/guidance.md` 与四套六项核心 Skill 均升至 `0.5.1`，个人已选装双工具升至 `1.0.3`，根 `AGENTS.md` 索引原样保留；`check` 零警告零问题、`update` 重复运行 `changed=false` 幂等、`hook reminder` 正确返回 `0.5.1`，并已从磁盘完整重读更新后的 `evospec/guidance.md`。

**限制**：所有平台产物仍无正式发布者代码签名或 macOS 公证；Windows 已在 GitHub Actions `windows-latest` Runner 通过 Go 6 包全量测试、原生 `cp1252` Python 29 项测试、`install.ps1` PowerShell AST 校验与独立 `evospec.exe` 离线生命周期冒烟，但尚未在个人 Windows 桌面验证下载信任、用户 `PATH` 交互与真实宿主新会话加载；Linux 亦未在桌面端或真实宿主 CLI 新会话中复测。


## 2027-01-01 · 0023 新增独立工具 `evospec-sharpen`（工具包 1.1.0）交付完成

用户审阅全部测试与多 Agent 实证后确认交付并归档 [0023 新增独立工具 evospec-sharpen](archive/2027-01-01-0023-sharpen-tool/change.md)。已同步[产品规格](specs/product.md)、[工具规格](specs/tools/spec.md)、[工具验收标准](specs/tools/acceptance.md)（新增 `AC-TOOL-018`、`AC-TOOL-019`）、[CLI 规格](specs/installation/cli.md#选装与单独管理工具)、[实际架构](architecture/overview.md#独立工具包)与 [D-0020](decision.md#d-0020--新增纯文本独立工具-evospec-sharpen想法翻译)。

- **新增第 3 项显式点名独立工具**：在 `resources/tools/evospec-sharpen/` 新增纯文本 2 文件工具（`SKILL.md` + Codex `agents/openai.yaml` 关闭隐式调用，无 Python 脚本），结合当前项目现场与既有决策把口语化或不完整的前后端想法翻译成一屏可读的「意图确认稿」，行内给出准确说法、遇手段误框或红线冲突时先保留原意再并列换框、补齐关键边界并控制待定项在 1～3 个；全程只读不改原件、不推进阶段。
- **工具包 1.1.0 与 CLI 离线选装**：`resources/tools.go`、`resources/bundle.go`、`resources/tool-releases.json`（保留 `1.0.0`～`1.0.3` 并新增 `1.1.0` 三项摘要）、`cmd/evospec/{main,menu}.go`、`internal/manage/plan.go` 与 `resources/tools/README.md` 同步支持 `--tool sharpen`；默认安装仍保持六项核心，旧版受管 `1.0.3` 升级至 `1.1.0` 仅更新已装项、绝不自动补装未选的 `sharpen`。
- **验证证据**：`go mod verify`、`go vet ./...`、`go test -count=1 ./...`（6 包全绿，含 `TestToolRelease`、`TestSharpenToolLifecycle`、`TestUpgradeFromV103DoesNotInstallUnselectedSharpen`）、Python 工具自测 30/30、Eval 单测 13/13 与 `darwin/arm64` 隔离候选二进制端到端生命周期全通过；Orca 编排 Codex/Claude 完成 Baseline/v1/v2 对照后，又由 Antigravity、Codex（`gpt-6.3-astra`）、Claude（`MiniMax-M4`）3 个异构 Agent 针对最终落盘源码完成 5 个全新场景（含仅提名称守门反例、前端批量删撤回、后端异步大报表、冲突红线换框与老配置兼容迁移）15/15 零修改验证；归档后本仓库 `evospec check knowledge --project . --json` 现行零断链零撞号。
- **限制**：候选二进制仅在 `darwin/arm64` 实跑未在 Windows/Linux 真机复测；本轮多场景实测中 `cursor` 因本机 `Failed to initialize session services` 启动失败未取得样本；未在真实宿主新会话实测 Codex `openai.yaml` 拦截；未发布 Release、未推送远程、未提交 Git，对外门面文档暂保留已发布的 `v0.5.1` / `tools-v1.0.3` 链接，本仓库项目级安装副本仍按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 保持正式 `0.5.1`。


## 2027-01-01 · 发布 EvoSpec 0.5.2 与独立工具包 1.1.0，CI / Release 全绿并自举升级

按用户授权，从[同一提交 `661aef8`](https://github.com/kangapp/EvoSpec/commit/661aef892812dcb8f5f2cd2ee857761faa32a31f)先后发布[独立工具包 v1.1.0](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.1.0)（`--latest=false`，2 份附件）与 [EvoSpec v0.5.2](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.2)（保持 GitHub Latest，7 份附件），包含 [0023 新增纯文本独立工具 evospec-sharpen](archive/2027-01-01-0023-sharpen-tool/change.md) 与 `v0.5.1` 历史基线。

- **八代一步直升与三项可选工具**：`resources/baselines.json` 收入正式 `v0.5.1` 基线（覆盖 `0.1.2`～`0.5.1` 八代）；`resources/tool-releases.json` 保留 `1.0.0`～`1.0.3` 并新增 `1.1.0` 三项摘要，CLI 与菜单支持 `--tool sharpen`，旧版升级不自动补装未选工具。
- **跨平台验证与双 CI 全绿**：回下载全部 9 份 GitHub Release 附件，SHA-256 与本地构建产物逐字节一致；`EvoSpec-tools-v1.1.0.zip` 脱仓解压校验及 Python 30/30 自测全绿；macOS ARM64 本机与 macOS AMD64 Rosetta 转译实测从正式 `0.5.1` 一步直升 `0.5.2`、`impact` 升至 `1.1.0`、`sharpen` 独立选装与退出全通过；推送触发的双平台常规 [CI `53146479474`](https://github.com/kangapp/EvoSpec/actions/runs/53146479474) 与 [Release CI `53146561490`](https://github.com/kangapp/EvoSpec/actions/runs/53146561490)（含 `windows-latest` 与 `ubuntu-latest`）均全绿通过。
- **按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 自举升级本仓库与个人环境**：脱离 Orca 注入的 `CODEX_HOME` 后，使用回下载核验后的正式 `evospec-0.5.2-darwin-arm64` 预览并联合升级，本仓库安装副本单独提交 `cc6a455`：个人 CLI（`~/.local/bin/evospec`）、项目引导 `evospec/guidance.md` 与四套六项核心 Skill 均升至 `0.5.2`，个人已选装工具 `impact`/`challenge` 升至 `1.1.0`（未选的 `sharpen` 保持 `missing`），根 `AGENTS.md` 索引原样保留；`check` 零警告零问题、`update` 重复运行 `changed=false` 幂等、`hook reminder` 返回 `0.5.2`，并已从磁盘完整重读更新后的 `evospec/guidance.md`。

**限制**：所有平台产物仍无正式发布者签名或 macOS 公证；个人 Windows 桌面下载信誉、用户 `PATH` 交互、Linux 桌面端与真实宿主新会话加载仍待实测；本次未同步 `gh-pages` 官网静态页（可按需另行更新）。


## 2027-01-01 · 跨版更新时非阻塞提示新增可选工具

针对 `0.5.1 → 0.5.2` 升级时未告知本版新增可选工具 `evospec-sharpen` 的体验断层，完成轻量增强（不自动安装未选工具，守住既有更新边界）：

- 在 [resources/tools.go](../resources/tools.go) 新增 `ToolLabel`、`NewToolsSinceTool` 与 `NewToolsSinceRelease`（按 `tool-releases.json` 历史清单与工具引入版本计算严格新增差集）；在 [internal/manage/update.go](../internal/manage/update.go) 新增 `announceNewTools()` 并接入 [plan.go](../internal/manage/plan.go)，仅当 `update` 存在实际跨版移动步骤且目标范围尚未安装对应新工具时，通过非阻塞 `warnings` 预告新增工具名、中文标签及 `evospec install tools --tool <key> --dry-run` 补装命令；无变化重复更新、更新受阻或目标范围已存在（含手动副本）时均不提示。
- 同步更新 [CLI 规格](specs/installation/cli.md#cli-自身的生命周期)、[cmd/evospec/menu.go](../cmd/evospec/menu.go)，并补充单元测试 [resources/tools_test.go](../resources/tools_test.go)（`TestNewToolsSince`）、[internal/manage/tools_v102_test.go](../internal/manage/tools_v102_test.go)（`TestUpgradeFromV103DoesNotInstallUnselectedSharpen` 告警与静默断言、`TestUpdateReminderSuppressesExistingTool`）及 [internal/manage/multi_baseline_test.go](../internal/manage/multi_baseline_test.go)（`0.3.0` 预告三项、`0.5.1` 仅预告 `sharpen`、重复更新静默）。
- **验证**：`go mod verify`、`go vet ./...`、`go test -count=1 ./...`（全部 6 包全绿）；本地构建候选二进制实测从正式 `0.5.1` 升级预览与执行均准确输出提示且不自动安装 `sharpen`，重复更新 `warnings` 为空；仓库 `evospec check knowledge --project . --json` 现行零断链零撞号。**限制**：仅本地 `darwin/arm64` 实测，待随后续版本一并发布并在双平台 CI 核验。


## 2027-01-01 · 发布 EvoSpec 0.5.3，同步官网并自举升级

按用户授权，从[提交 `2410b36`](https://github.com/kangapp/EvoSpec/commit/2410b36e0d827b5d0e25ccaf474d6f160d9988b2)发布 [EvoSpec v0.5.3](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.3)（7 份附件，保持 GitHub Latest；独立工具包继续沿用 [tools-v1.1.0](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.1.0)），并同步更新 `gh-pages`（`a8e70e6`）[官网首页](https://kangapp.github.io/EvoSpec/)（新增 `evospec-sharpen`「翻译想法」场景卡片）与[安装管理手册](https://kangapp.github.io/EvoSpec/guide.html)。

- **跨版新工具提示与九代一步直升**：纳入跨版更新非阻塞预告新可选工具功能（`441a615`）及正式 `v0.5.2` 基线（覆盖 `0.1.2`～`0.5.2` 九代一步直升），同步更新 `README.md`、`README.en.md`、`INSTALL.md`、`docs/management.md` 与 `evospec/architecture/overview.md`。
- **跨平台核验与三路 CI 全绿**：远端 7 份 Release 附件 SHA-256 与本地构建逐字节一致，回下载校验 `evospec-0.5.3-darwin-arm64` 与 `SHA256SUMS` 通过；macOS ARM64 与 Rosetta AMD64 实测 `0.5.1 → 0.5.3` 精准预告 `sharpen` 且不自动装、`0.5.2 → 0.5.3` 静默无冗余提示；双平台常规 [CI `53157051515`](https://github.com/kangapp/EvoSpec/actions/runs/53157051515)、[Release CI `53157094767`](https://github.com/kangapp/EvoSpec/actions/runs/53157094767) 与[官网部署 `53157102748`](https://github.com/kangapp/EvoSpec/actions/runs/53157102748) 全绿，线上核验官网首页与手册均已返回 `v0.5.3` 与 `evospec-sharpen`。
- **按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 自举升级本仓库与个人环境**：脱离 `CODEX_HOME` 后用回下载核验后的正式 `evospec-0.5.3-darwin-arm64` 预览并联合升级，本仓库安装副本单独提交 `fec8c38`：个人 CLI、项目引导 `evospec/guidance.md` 与四套六项核心 Skill 均升至 `0.5.3`，个人受管工具保持 `1.1.0`，从 `0.5.2` 升级零冗余警告、`check` 通过、重复 `update` 幂等（`changed=false`）、`hook reminder` 返回 `0.5.3`，并已从磁盘完整重读更新后的 `evospec/guidance.md`。

**限制**：所有平台产物仍无正式发布者签名或 macOS 公证；个人 Windows 桌面下载信誉、用户 `PATH` 交互、Linux 桌面端与真实宿主新会话加载仍待实测；官网未另跑浏览器视觉多视口截图复验（沿用既有稳定样式与 Tab 结构）。


## 2027-01-01 · 本仓库项目级安装独立工具 `evospec-sharpen`（1.1.0）

核实本仓库与个人环境均已处于最新正式版 `0.5.3`（核心六项与引导无待更新项）后，按用户确认使用正式 CLI（`evospec 0.5.3`，脱离 `CODEX_HOME`）预览并为 `codex`、`claude-code`、`cursor` 在项目级安装独立工具 `evospec-sharpen`（`1.1.0`），写入 `.agents/skills/evospec-sharpen/`、`.claude/skills/evospec-sharpen/` 及配套受管记录，不改动个人环境及既有核心 Skill。

- **验证**：`evospec check` 与 `evospec check tools` 显示两处项目级 `evospec-sharpen` 均为 CLI 受管 `1.1.0` 且内容与随附版本一致（Cursor 同时发现项目内两份相同副本，给出预期多候选提示）；`evospec update --scope project --dry-run` 无待变更项；`evospec check knowledge --json` 现行零断链零撞号。**限制**：仅核实本地文件，新会话自动发现与点名调用待在宿主新会话中实测。


## 2027-01-02 · 0024 体验设计交互选型与去 AI 味护栏交付完成

用户审阅 Go 测试与 11 组 Orca 多 Agent 同题对照实证后确认交付并归档 [0024 体验设计交互选型、去 AI 味护栏与只读体检原型对照](archive/2027-01-02-0024-design-ux-and-lint/change.md)。已同步[体验设计方法](specs/workflow/skills.md#体验设计的取舍)与[协作流程验收标准](specs/workflow/acceptance.md#任务和能力选择)（新增 `AC-DES-005`、`AC-DES-006`）。

- **核心纯文本增强（保持 8 篇专题与 15 文件纯 `.md` 清单不变）**：修订 [resources/skills/evospec-design/SKILL.md](../resources/skills/evospec-design/SKILL.md) 及 `references/{interaction,critique,refine,system}.md`——新增「交互选型 / 预设交互评估」分流、4 条先验尺子与 5 组高频交互形态对照表（纯咨询不强铺整页代码）；细化 6 类高频 AI 味病灶及合理例外（守住 [D-0008](decision.md#d-0008--完整设计委托默认包含制作与精修)）；补齐 4 类调稿意图（去框简化/局部精修/跨页统一/只调窄屏）的「改什么 / 绝不能动什么 / 何时停」护栏，以及显式设计规范/变量冲突先报再改、不自动沉淀长期偏好档案约定（守住 [D-0007](decision.md#d-0007--默认提供体验设计与艺术指导)）。
- **验证证据**：`go mod verify`、`go vet ./...`、`go test -count=1 ./...` 全部 6 包通过；通过 Orca 编排 11 组独立隔离 Worker（8 组 Codex `gpt-6.3-astra` 主对照 + 3 组 Claude `MiniMax-M4` 异构交叉验证）完成 T1 预设交互质疑、T2 AI 味工单改造与 T3 局部简化/规范冲突对照，并以隔离零依赖 `.mjs` 体检原型统一复检三帧与 SHA-256——T1 两类异构 Agent 均精准停在纯交互咨询并给出替代代价对比；T2 纯文本升级即消除 `Base` 漏掉的字重过载实现 0 errors / 0 signals；T3 全部保真 8/8 控件与数据且 `tokens.css`/`DESIGN.md` 零篡改，同时实证 `.mjs` 体检能额外检出模型肉眼易漏的对比度跌破 4.5:1（`4.39:1`）与窄屏 14px 控件缩放；归档后 `evospec check knowledge --project . --json` 现行零断链零撞号。
- **限制与后续**：每格为单次独立会话，浏览器实测基于 macOS 无头 Chrome 模拟，未上真机触屏、其他浏览器或读屏器实测；未发布 Release、未提交 Git、未升级本仓库 `.agents/` 安装副本（遵循 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本)）。隔离 `.mjs` 去 AI 味体检原型用户倾向按 [D-0010](decision.md#d-0010--内嵌工具供离线选装) 另起变更规划为独立可选工具。


## 2027-01-02 · 0025 独立只读工具 `evospec-design-check` 与工具包 1.2.0 交付完成

用户审阅全部测试、隔离候选二进制端到端实证及 6 组 Orca 多 Agent 行为实测后确认交付并归档 [0025 新增独立只读工具 evospec-design-check](archive/2027-01-02-0025-design-check-tool/change.md)。已同步[产品规格](specs/product.md)、[工具规格](specs/tools/spec.md)、[工具验收标准](specs/tools/acceptance.md)（新增 `AC-TOOL-020`、`AC-TOOL-021`）、[CLI 规格](specs/installation/cli.md#选装与单独管理工具)、[实际架构](architecture/overview.md#独立工具包)与 [D-0021](decision.md#d-0021--新增零依赖只读独立工具-evospec-design-check界面体检)。

- **新增第 4 项显式点名、严格只读独立工具**：在 `resources/tools/evospec-design-check/` 落地极简 3 文件形态（`SKILL.md`、`agents/openai.yaml` 关闭隐式调用、零 npm 依赖的 Node 22+ CDP 脚本 `scripts/design-lint.mjs`）；严格区分硬底线（`errors`）与可结合题材附理由保留的模板味信号（`signals`），完成全部 5 项校准（`checkbox` 等非文本控件排除 `inputZoom`、渐变/底图跳过 `contrastLow` 并记录 `skippedBgImageText`、`[onclick]/[role='button']` 伪按钮不重复计入 `aiStatusSlop`、`127.0.0.1` + `realpathSync` 防软链穿越、`--help`/`--self-check` 与缺浏览器返回 `status="unavailable"` 优雅降级）。
- **工具包 1.2.0 与 CLI 离线选装**：同步 `resources/bundle.go`、`resources/tools.go`、`resources/tool-releases.json`（保留 `1.0.0`～`1.1.0` 并新增 `1.2.0` 四项摘要）、`cmd/evospec/{main,menu}.go`、`internal/manage/plan.go` 与 `resources/tools/README.md`；默认安装仍保持六项核心，旧版受管 `1.0.3`/`1.1.0` 升级至 `1.2.0` 仅更新已装项、绝不自动补装未选的 `design-check` 并通过非阻塞 `warnings` 预告补装命令。
- **验证证据**：补修 `aiStatusSlop` 伪按钮排除并更新 `1.2.0` 终稿摘要（`ff13c39f...`）后，复跑 `go mod verify`、`go vet ./...`、`go test -count=1 ./...`（6 包全绿）、Python 工具自测 31/31（含校准规则与 `unavailable` 降级实跑）与 Eval 单测 13/13 全通过；`darwin/arm64` 隔离候选二进制端到端生命周期（8/8）全通过；Orca 编排 Codex（`gpt-6.3-astra`）与 Claude（`MiniMax-M4`）完成 3 场景 6 组隔离实测（仅提名称守门 / 显式只读体检 / 无浏览器优雅降级），6/6 `page.html` SHA-256 零篡改；归档后 `evospec check knowledge --project . --json` 现行零断链零撞号。
- **限制**：候选二进制仅在 `darwin/arm64` 实跑，Windows/Linux 路径与 CLI 生命周期待推送后由双平台 CI 验证；未在真实宿主新会话实测 Codex `openai.yaml` 拦截；未发布 Release、未提交 Git、未升级本仓库 `.agents/` 安装副本（遵循 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本)）。


## 2027-01-02 · 0026 工作流三处核心交接缝纯文本补缝交付完成

用户审阅三阶段完整验收报告后确认交付并归档 [0026 强化工作流三处核心交接缝](archive/2027-01-02-0026-workflow-seam-hardening/change.md)。已同步[协作流程规格](specs/workflow/spec.md)与[协作流程验收标准](specs/workflow/acceptance.md)（新增 `AC-WF-025`）。

- **核心纯文本修订（保持 6 项核心 Skill、6 份共享规范与 `bundle.go` 纯 `.md` 规则不变）**：修订 [resources/guidance/project.md](../resources/guidance/project.md)（`6,810 → 6,888` 字节，仅增 `+78` 字节）、`resources/skills/evospec-{evolve,change,acceptance}/SKILL.md` 与 `resources/references/{criteria,authority,evidence}.md`——引入“最低可信验证边界（按需标注）”打通 AC 到真实自动化测试约束、透传实施前五类不可逆红线与最小垂直切片并明确排障防改预期、在收口与归档摘要中显式区分仓库归档与外部发布上线边界。
- **验证证据**：`go mod verify`、`go vet ./...`、`go test -count=1 ./...`（6/6 全绿）与 Eval 单测 13/13 全通过；Orca 编排 6 组隔离 Worker（Codex `gpt-6.3-astra` ×4 + Claude `MiniMax-M4` ×2）实证原子导出零 mock 真实落盘与不可逆覆写拦截全部通过。
- **限制**：每格单次独立会话，未覆盖多轮上下文压缩场景；未发布 Release、未推送远程、未升级本仓库 `.agents/` 安装副本（遵循 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本)）。


## 2027-01-02 · 0027 CLI 只读在途变更态势总览 `evospec check changes` 交付完成

用户审阅三阶段完整验收报告后确认交付并归档 [0027 CLI 只读全局变更态势](archive/2027-01-02-0027-cli-check-changes/change.md)。已同步[产品规格](specs/product.md)、[CLI 规格](specs/installation/cli.md)、[安装验收标准](specs/installation/acceptance.md)（新增 `AC-IN-045`）、[实际架构](architecture/overview.md)与 [D-0022](decision.md#d-0022--cli-扩展纯只读在途变更态势总览-evospec-check-changes)。

- **安全只读实现**：新增 [internal/knowledge/changes.go](../internal/knowledge/changes.go) 与 [changes_test.go](../internal/knowledge/changes_test.go)，在 [fifo_unix_test.go](../internal/knowledge/fifo_unix_test.go) 补齐 FIFO 防阻塞单测，在 `cmd/evospec/{knowledge,main}.go` 接入 `evospec check changes`。复用 `os.OpenRoot` 与逐段 POSIX 软链解析，确定性识别现代“阶段 · 状态”与首版“开发阶段：X ｜ 执行状态：Y”首行，非标准格式诚实标 `unparsed`，延续 JSON Schema 1 与 `IN-029` 退出码语义，裸 `evospec check` 不变。
- **验证证据**：Go 6 包全绿，`darwin/arm64` 隔离候选二进制端到端实测空项目、混合格式、越界/禁参及本仓库实跑全部通过。
- **限制**：候选二进制仅在 `darwin/arm64` 实跑，Windows/Linux 待推送后由双平台 CI 验证；未发布 Release、未推送远程、未升级本仓库 `.agents/` 安装副本（遵循 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本)）。


## 2027-01-02 · 0028 独立只读工具 `evospec-review` 与工具包 1.3.0 交付完成

用户审阅三阶段完整验收报告后确认交付并归档 [0028 新增按需只读工具 evospec-review](archive/2027-01-02-0028-review-tool/change.md)。已同步[产品规格](specs/product.md)、[工具规格](specs/tools/spec.md)、[工具验收标准](specs/tools/acceptance.md)（新增 `AC-TOOL-022`、`AC-TOOL-023`）、[CLI 规格](specs/installation/cli.md#选装与单独管理工具)、[实际架构](architecture/overview.md#独立工具包)与 [D-0023](decision.md#d-0023--新增纯文本独立只读工具-evospec-review变更复核)。

- **新增第 5 项显式点名、严格只读独立工具**：在 `resources/tools/evospec-review/` 落地纯文本 2 文件形态（`SKILL.md`、`agents/openai.yaml` 关闭隐式调用），聚焦历史红线与违约扩围、测试真实性反假绿灯与工程高危边界三维红队复核，分级输出「阻断交付 / 需人确认取舍 / 可保留说明」；`evospec-debug` 保持暂缓观察。
- **工具包 1.3.0 与 CLI 离线选装**：同步 `resources/bundle.go`、`resources/tools.go`、`resources/tool-releases.json`（保留 `1.0.0`～`1.2.0` 并新增 `1.3.0` 五项摘要，`evospec-review` 摘要 `97b49256...`）、`cmd/evospec/{main,menu}.go`、`internal/manage/plan.go` 与 `resources/tools/README.md`；默认安装仍保持六项核心，旧版受管 `1.0.0`～`1.2.0` 升级至 `1.3.0` 绝不自动补装未选的 `review` 并通过非阻塞 `warnings` 预告补装命令。
- **验证证据**：Go 6 包全绿（含 `TestUpgradeFromV120DoesNotInstallUnselectedReview` 与 `TestReviewToolLifecycle`）、Python 工具自测 32/32、Eval 单测 13/13 全部通过；`darwin/arm64` 隔离候选二进制端到端生命周期全通过；Orca 编排 Codex（`gpt-6.3-astra`）与 Claude（`MiniMax-M4`）完成 6 组隔离实测（主对照 4 组 + 守门反例 2 组），6/6 原件 SHA-256 零篡改且零副产物，`evospec-review` 稳定额外拆出「需人确认取舍」层、以基线测试回打现代码并捕捉软链逃逸风险；归档后 `evospec check knowledge --project . --json` 现行零断链零撞号。
- **限制**：候选二进制仅在 `darwin/arm64` 实跑，Windows/Linux 待推送后由双平台 CI 验证；未在真实宿主新会话实测 Codex `openai.yaml` 拦截；对外门面文档留待发版时同步；未发布 Release、未推送远程、未升级本仓库 `.agents/` 安装副本（遵循 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本)）。


## 2027-01-02 · 发布 0.5.4 与独立工具包 1.3.0、CI 全绿、官网同步并自举升级本仓库

按用户授权，从[提交 `1c27966`](https://github.com/kangapp/EvoSpec/commit/1c2796630c1080675fff422bc2d7a5fecf8302ba)分别发布 [EvoSpec v0.5.4](https://github.com/kangapp/EvoSpec/releases/tag/v0.5.4)（7 份附件，GitHub Latest）与[独立工具包 v1.3.0](https://github.com/kangapp/EvoSpec/releases/tag/tools-v1.3.0)（2 份附件，非 Latest），并同步更新 `gh-pages`（`49b0ae4`）[官网首页](https://kangapp.github.io/EvoSpec/)（新增 `evospec-design-check`「体检界面」与 `evospec-review`「红队复核」场景卡片）与[安装管理手册](https://kangapp.github.io/EvoSpec/guide.html)。

- **十代一步直升与五项集成更新**：纳入 `0024`（体验设计交互选型与去 AI 味护栏）、`0025`（零依赖多视口界面体检 `evospec-design-check`）、`0026`（工作流三处核心交接缝纯文本补缝）、`0027`（CLI 只读变更态势总览 `evospec check changes`）、`0028`（变更红队复核与测试真实性审计 `evospec-review`）及官方 `v0.5.3` 基线（覆盖 `0.1.2`～`0.5.3` 十代一步离线直升），同步更新 `README.md`、`README.en.md`、`INSTALL.md`、`docs/management.md`、`.github/workflows/ci.yml` 与 `evospec/architecture/overview.md`。
- **跨平台核验与三路 CI 全绿**：远端 `v0.5.4` 7 份附件与 `tools-v1.3.0` 2 份附件回下载 SHA-256 与本地构建逐字节一致；独立 ZIP 脱仓解压自测 32/32 全绿；macOS ARM64 与 Rosetta AMD64 实测 `0.5.3 → 0.5.4` 精准预告 `design-check` 与 `review` 且不重复预告 `sharpen`、不自动安装、重复更新幂等静默、`check knowledge`/`check changes`/`hook reminder` 全过；双平台常规 [CI `53236662685`](https://github.com/kangapp/EvoSpec/actions/runs/53236662685)、[Release CI `53236955355`](https://github.com/kangapp/EvoSpec/actions/runs/53236955355) 与[官网部署 `53237359417`](https://github.com/kangapp/EvoSpec/actions/runs/53237359417) 全绿，线上核验官网首页与手册均已返回 `v0.5.4`、`tools-v1.3.0`、`evospec-design-check`、`evospec-review` 与 `check changes`。
- **按 [D-0006](decision.md#d-0006--使用已交付的-evospec-开发后续版本) 自举升级本仓库与个人环境**：脱离 `CODEX_HOME` 后用回下载核验后的正式 `evospec-0.5.4-darwin-arm64` 预览并联合升级，本仓库受管安装副本单独提交 `78462f1`：个人 CLI（`/Users/liufukang/.local/bin/evospec`）、项目引导 `evospec/guidance.md` 与四套六项核心 Skill 均升至 `0.5.4`，个人与项目已装受管工具（`impact`/`challenge`/`sharpen`）均平滑升至 `1.3.0`（预告未选的 `design-check` 与 `review` 且未自动安装），`check` 通过、重复 `update` 幂等（`changed=false`）、`hook reminder` 返回 `0.5.4`、`check knowledge` 116 份文件现行零断链零撞号、`check changes` 正常，并已从磁盘完整重读更新后的 `evospec/guidance.md`。

**限制**：所有平台产物仍无正式发布者签名或 macOS 公证；个人 Windows 桌面下载信誉、用户 `PATH` 交互、Linux 桌面端与真实宿主新会话加载仍待实测；官网未另跑浏览器多视口截图复验（沿用既有稳定样式与卡片结构）。

## 2027-01-02 · 重构 README 与官网首页、五幕实战案例页（纸本图志风格）

按用户确认，结合 EvoSpec v0.5.4 与独立工具包 1.3.0 的现行工作流与三层权限边界，重构主仓 [README.md](../README.md)（同步更新 [README.en.md](../README.en.md)）与 `gh-pages` [官网首页](https://kangapp.github.io/EvoSpec/)、[使用案例页](https://kangapp.github.io/EvoSpec/cases.html)及共用样式 `site.css`。

- **文档与信息架构**：[README.md](../README.md) 梳理四层协作全景、四条最短有效路径与正式变更 5 环节分工、推进/只读安检/机械保底三层边界，以及 5 个高频真实场景与口诀表；官网首页同步呈现双鸟衔线首屏与直出安装台账、四路径标尺、5 环节水平人机交接轨、三层权限台账、五幕实战手稿工作台、单点 11 项快查、环境管理与 `evospec/` 装订目录。
- **新版使用案例页与视觉定调**：放弃冷灰硬件发布风，从双鸟版画 `handoff.svg` 提炼温润宣纸底、深松墨、青碧（AI 推进）与赭红（人的拍板与红线）的纸本图志语言；以排班页改版、家人共号报名（含四方案实时账本模拟器）、隔周换会话、并发与旧模块复核、紧急修导出 5 幕场景替换旧版案例，完整保留既有 7 处兼容锚点与 `#start`/`#trial` 跳转。
- **验证与限制**：使用 `resources/tools/evospec-design-check/scripts/design-lint.mjs` 对 `index.html`、`cases.html`、`guide.html`、`skills.html`、`philosophy.html` 全站 5 页及关键交互态跑通 `1280×800`、`375×812`、`320×568` 体检，全部 `0 errors / 0 signals` 且 0 溢出，81 条本地链接与锚点全部核验通过，并目测核对实拍截图；未在真机触屏、Safari/Firefox 与读屏器上实测。

## 2027-01-02 · 精简中英文 README 并理顺用户文档分工

按用户反馈，解决 README 内容堆砌、结构零散和正文频繁穿插跳转链接的问题，同步理顺四份用户向文档的主题边界：

- **[README.md](../README.md) 与 [README.en.md](../README.en.md)**：按「设计哲学 → 如何安装 → 有哪些能力与工具（6 核心 Skill、5 选装只读工具与 CLI 各自的适用场景、使用方式与产出成果）→ 最佳使用方式（4 个贴近日常的使用习惯）→ 更多文档」统一重写，中文版由 318 行精简至 156 行；正文不夹杂跳转链接，所有延伸文档统一收口到文末。
- **[INSTALL.md](../INSTALL.md)**：聚焦首次安装与项目启用（给执行安装的 AI 闭环使用），精简与管理手册重复的旧版升级细则并清理正文中多处互跳链接。
- **[docs/management.md](../docs/management.md)**：承接从 README 迁出的 4 段发给 AI 的快捷维护指令（只读检查、离线更新、仅停用、卸载），补齐 `check knowledge` 与 `check changes` 命令说明，清理正文冗余跳转链接并保留既有历史锚点；[resources/tools/README.md](../resources/tools/README.md) 保持随工具包独立分发不变。
- **验证**：执行 `evospec check knowledge --project . --json`，现行知识库 0 断链、0 失效锚点、0 撞号（同期更新本文件历史条目 `../README.md#设计理念` 为 `../README.md`）；未修改 `resources/` 产品资源或代码，官网暂未同步调整。
