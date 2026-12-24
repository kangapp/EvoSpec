# EvoSpec 实际技术架构

2026-12-24 · 对应 [0.2.0 产品规格](../specs/product.md)与[正式发布文件](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)。首版 0.1.0 单独核实。产品取舍见[重大决策](../decision.md)。[技术架构探索](../specs/architecture/spec.md)另述该 Skill 的职责。

## 两条独立的工作路径

```text
维护者修改 Markdown 和 Go 代码
  └─ Go 嵌入资源，按平台构建单一程序
       └─ 用户或 AI 按需运行 evospec
            ├─ 安装独立的 Skill 目录
            ├─ 在指定项目管理轻量引导
            └─ 可选的个人 CLI 安装和 PATH 配置

日常会话
  └─ 宿主按自身规则发现 Skill、载入项目引导
       └─ AI 根据用户意图、实际证据和授权开展工作
            └─ 按需维护该项目的 evospec/ 知识与变更记录
```

管理程序没有常驻进程、调用模型、在线获取版本或解释自然语言冲突的环节。它不创建用户项目的规格与变更，也不从项目知识推断启用。阶段、授权和验收依靠宿主 AI 执行共创约定，不由 CLI 状态机控制。

## 内容如何到达宿主

[资源包](../../resources/bundle.go)通过 Go 的 `embed` 嵌入程序版本、[轻量引导](../../resources/guidance/project.md)、[五个核心与八个专业入口](../../resources/skills)和[九份共享规范](../../resources/references)。每个所选 Skill 有自己的 `SKILL.md`、`references/shared/` 和 `evospec.json`。个别能力还带有专属参考页。所有入口使用安装后的相对路径，共享内容在源码中维护一份。管理清单按规范化行尾核对内容，现场并发检查仍比较原始字节与文件身份。

专业探索靠宿主按问题与证据缺口动态组合。共用的[跨专业判断](../../resources/references/exploration.md)、[展示与离线交付](../../resources/references/presentation.md)、[接续和长期维护](../../resources/references/retention.md)都随单项携带，按需读取。已有的技术架构仍用本入口。独立 HTML 由宿主按需生成，[演练页](../../examples/exploration/index.html)只用本地 HTML、CSS 和 JavaScript，CLI 不运行或安装网页。地图、成果、依据和试算使用同一组材料与当前条件，分组和返回位置只在页面内有效。离线追问由读者带回对话。宿主有可靠状态时可结合当前指向，交互不扩大授权。示例和验收答案不打入 Skill。

[宿主适配](../../internal/hosts)定位当前目录、指定项目根、个人配置目录及候选。Codex 使用 `.agents/skills/` 和适用的项目指引，考虑同级覆盖、可识别的备用文件、已知目录链及字节预算。Claude Code 使用 `.claude/skills/`，识别已管理的原生入口和明确导入，必要时创建 `.claude/rules/evospec.md`。Cursor 优先复用同范围已部署或正在部署的可发现目录，尊重已有原生副本。引导优先共用根 `AGENTS.md`，在需要保留 Codex 覆盖或备用入口时使用独立的 `.cursor/rules/evospec.mdc`。文件存在、当前会话已获得正文和未来会话的行为分别取证。

同一路径只规划一次写入。共享关系根据宿主已知的发现位置和项目导入推导，不登记用户使用过的宿主。指定部分宿主停用或卸载时，只有所有共享方均在授权范围内才移除该入口。选中的独立项可以先完成，剩余影响随结果返回。

## 一次操作如何落地

[终端入口](../../cmd/evospec)将菜单和参数转换成同一种操作意图。[管理包](../../internal/manage)只在内存中生成计划，按宿主、范围和实际目标区分无需改动、受阻和可执行项。预览与执行共用相同预检。人工修改过的引导只有在来源与边界仍可核实、用户确认具体差异时才允许替换或移除。摘要用于检测现场是否改变，无法代替用户授权。

[选择管理](../../internal/manage/selection.go)在每个受管发现位置保存 `.evospec-selection.json`，记录所选能力和允许在未启用环境中按意图使用的专业项。只接受已知名称、顺序、范围和摘要，选择不构成文件归属证明。实际内容通过[目录核对](../../internal/manage/skills.go)验证。专业入口的默认与放开两种形态仅在描述和正文的适用语句上有区别，各自有可信清单。核心入口始终沿用默认条件。

[发行基线](../../resources/baseline.go)从内嵌资源生成。0.2.0 携带[正式 0.1.0 的摘要](../../resources/predecessor.json)，可识别没有选择记录的原五项。新装默认十三项，已有选择按位置保留。更新不增装，完整性按已选范围检查，已选目录缺失时先确认恢复影响。损坏、缺少本版选择记录、人工编辑或同号异物受保护。[更新计划](../../internal/manage/update.go)按实际宿主发现路径协调须配套的版本，默认更新保留仍需管理未知旧内容的个人程序。

[文件操作](../../internal/platform)按组暂存，核实旧件后在同卷换入，回读目标及原件。同一位置的 Skill 变动与选择记录作为一组，项目引导可以独立使用。跨组部分成功会单独返回。发生冲突时只恢复可确认的现场，遇到并发编辑保留双方和恢复位置。文件系统能力决定能否交换或需要分步移动，未提供跨卷事务或后台恢复服务。

便携程序与[个人自安装](../../internal/manage/self.go)共存。`install.json` 只记录自安装归属、程序摘要、目标和必要配置，不能用来删除任意外部文件。终端片段及 Windows 用户 Path 的管理随目标平台编译。完整个人卸载优先处理资源，前序受阻时保留管理入口。

## 构建和适用边界

[Go 模块](../../go.mod)以 Go 1.26 为语言基线，平台接口依赖锁定的 `golang.org/x/sys`。[构建脚本](../../scripts/build.sh)运行校验、静态检查和测试，再以 `CGO_ENABLED=0`、`-trimpath` 产生本地候选和 SHA-256 清单。运行管理程序无需 Go 环境。

macOS ARM64 有本地运行证据，macOS AMD64 在转译环境运行，Linux ARM64 在同架构容器中运行，Linux AMD64 在 ARM64 容器中跨架构运行。Windows AMD64 只有构建与静态检查。宿主实测范围和仍需独立确认的事项见[0.2.0 交付验证](../archive/2026-12-24-0009-integrated-exploration/verification/readiness.md)。首版保留[原记录](../changes/v0.1/change.md)。本地运行不证明下载文件通过平台分发检查。
