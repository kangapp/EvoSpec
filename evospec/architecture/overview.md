# EvoSpec 实际技术架构

产品取舍见[重大决策](../decision.md)，历次发布见[开发时间线](../devlog.md)。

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

管理程序没有常驻进程、调用模型、在线获取版本或解释自然语言冲突的环节。它不创建或修改用户项目的规格与变更，也不从项目知识推断启用；仅在用户显式执行 `check knowledge` 或 `check changes` 时，由独立的 `internal/knowledge` 包对 `evospec/` 做只读的确定性核对（链接与 GFM 锚点、编号唯一性、归档时间线引用、软链/文本安全，以及 `changes/*/change.md` 约定首行的只读态势总览）。阶段、授权和验收依靠宿主 AI 执行共创约定，不由 CLI 状态机控制。

## 内容如何到达宿主

[资源包](../../resources/bundle.go)通过 Go 的 `embed` 嵌入发布版本、[索引](../../resources/guidance/index.md)、[轻量引导](../../resources/guidance/project.md)、[六个入口](../../resources/skills)和[共享规范](../../resources/references)。每个核心安装目录都有自己的 `SKILL.md`、`references/shared/` 和 `evospec.json`。所有入口使用安装后的相对路径，共享规范只维护一份。六个入口的标题后有同一句适用条件，以项目根的 `evospec/guidance.md` 判断是否启用。管理清单按规范化行尾核对内容，现场并发检查仍比较原始字节与文件身份。

[体验设计](../../resources/skills/evospec-design/SKILL.md)的专属专题仅随本项组装到 `references/`。清单共 15 个文件，含一个入口、八篇专属专题和六篇共享规范。十三篇[图文案例及配套演示](../../docs/design-cases/README.md)独立维护，不进入安装清单。

[宿主适配](../../internal/hosts)定位当前目录、指定项目根、个人配置目录及候选。默认发现与共享入口保护集合保持既有三宿主。Codex 使用 `.agents/skills/` 和适用的项目指引，考虑同级覆盖、可识别的备用文件、已知目录链及字节预算。Claude Code 使用 `.claude/skills/`，默认读取根 `AGENTS.md`，提示已有项目指引可能造成的遮蔽；当项目存在根 `CLAUDE.md` 且未导入 `@AGENTS.md` 时，默认不改写，在用户显式审批（`--approve import-agents=<digest>`）后由 [claude_import.go](../../internal/manage/claude_import.go) 追加独立的 `evospec:import` 边界块并在停用时对称撤回。旧 `.claude/rules/evospec.md` 仅用于检查、迁移与停用。Cursor 优先复用同范围已部署或正在部署的可发现目录，尊重已有原生副本；引导优先共用根 `AGENTS.md`，在需要保留 Codex 覆盖或备用入口时使用独立的 `.cursor/rules/evospec.mdc`。另提供显式开放目录约定预设 `--host agents`，固定使用 `.agents/skills/` 与根 `AGENTS.md`，不读取 Codex 覆盖或备用配置。文件存在、当前会话已获得正文和未来会话的行为分别取证。

入口只含受管索引。完整正文和发布版本由项目内的 `evospec/guidance.md` 提供。索引与正文变动同组执行，迁移时一并清理已核实的旧规则区块。仍有入口使用时保留正文。

同一路径只规划一次写入。共享关系根据宿主已知的发现位置和项目导入推导，不登记用户使用过的宿主。指定部分宿主停用或卸载时，只有所有共享方均在授权范围内才移除该入口。选中的独立项可以先完成，剩余影响随结果返回。

## 独立工具包

[工具包 v1.3.0](../../resources/tools/README.md)（开发态在 `resources/tools/` 单独维护，随 CLI 内嵌）包含五项按需点名工具：`evospec-impact`、`evospec-challenge`、纯文本的 `evospec-sharpen`、只读多视口界面体检工具 `evospec-design-check` 与纯文本只读变更红队复核工具 `evospec-review`。用户可指定入口文件或自行放入宿主的 Skill 目录。前两项各自携带说明、参考资料和 Python 3 标准库脚本，`evospec-sharpen` 与 `evospec-review` 仅含 `SKILL.md` 与 `agents/openai.yaml`，`evospec-design-check` 含 `SKILL.md`、`agents/openai.yaml` 与零 npm 依赖的 `scripts/design-lint.mjs`（需 Node.js 22+ 与本机 Chrome/Chromium/Edge，本地临时静态服务仅绑定 `127.0.0.1` 并做 `realpathSync` 防越界，缺环境时返回 `status="unavailable"` 优雅降级）。五项的 Codex `agents/openai.yaml` 均关闭隐式调用；其他宿主的自动发现与调用开关未验证，公共守门依靠 `SKILL.md` 正文开头条件。

程序从同一份源码嵌入五项工具的入口、YAML、专题和脚本，排除包说明、自测和缓存。[组装与检查](../../resources/tools.go)分别验证[独立发行摘要](../../resources/tool-releases.json)（保留 `1.0.0`～`1.2.0` 历史摘要并新增 `1.3.0`）、目录内清单和目录外的范围记录。随机安装标识关联两处，更新时沿用。团队克隆可以保留管理关系，单独复制目录或手放同版原件不自动接管。记录不证明外部项目可信。

[工具计划](../../internal/manage/tools.go)按工具和实际位置处理，先规划原生路径，再合并 Cursor 可复用的目标。每项的目录和记录同组执行、复核和恢复，独立于六项核心及引导的配套更新。单独管理工具跳过核心组装。完整卸载在个人 CLI 之前处理受管工具，个人 CLI 更新也复查尚不能核实的工具。

普通点名由宿主核实项目证据。增强用法中，`compare.py` 对照隔离副本，`arena.py` 准备材料并复跑获准的程序，独立会话由宿主组织。两份 `check.py` 只核对验收原文（标准表、`##`/`###` 旅程标题或变更粗体列表）或 JSON 预期与实测记录，支持 `--init` 生成全 `null` 骨架及 `--from-go-json`/`--from-junit` 导入测试摘要草稿（拒绝 DTD/实体扩展，绝不代做通过判定）。[工具自测](../../resources/tools/tests)检查两份检查器和回归说明保持逐字节一致。

## 一次操作如何落地

[终端入口](../../cmd/evospec)将菜单和参数转换成同一种操作意图。[管理包](../../internal/manage)只在内存中生成计划，按宿主、范围和实际目标区分无需改动、受阻和可执行项。预览与执行共用相同预检。人工修改过的引导只有在来源与边界仍可核实、用户确认具体差异时才允许替换或移除。摘要用于检测现场是否改变，无法代替用户授权。

[发行基线](../../resources/baseline.go)从内嵌资源生成，维护自 `0.1.2` 起所有经正式发布核实的历代资源摘要表 [baselines.json](../../resources/baselines.json)（覆盖 `0.1.2` 至 `0.5.3`，含五项到六项核心扩展），支持离线一步配套升级；所有早于当前版本的旧资源均须精确命中对应历史基线，未收录旧稿与同号异稿均拒绝放行。更早版本（`0.1.0`、`0.1.1`）仍按顺序分步迁移，详见[分步升级](../../docs/management.md#更早版本)。[更新计划](../../internal/manage/update.go)区分共同使用与继续管理，按跨版路径累计兼容性判断并协调须配套的引导与 Skill；索引指向的 `evospec/guidance.md` 缺失、损坏或未知时阻止单侧 Skill 更新；跨版引入旧版未携带的新可选工具且目标范围尚未安装时通过非阻塞 `warnings` 预告与给出补装命令（不自动安装）。缺少关联范围的授权时保留整组，独立的个人 CLI 仍可能完成更新并返回 `partial`。已有安装缺整份目录时先确认恢复影响。默认更新保留仍需管理未知旧内容的个人程序。

[知识库只读体检](../../internal/knowledge)在 [main.go](../../cmd/evospec/main.go) 中于 `manage.Prepare` 之前独立分流 `check knowledge` 与 `check changes`，不导入 `internal/manage`。底层以 Go `os.OpenRoot` 和逐段 POSIX 软链解析防越界与 FIFO 阻塞，复用 `walk()` 安全文件集合按逻辑路径核对相对链接与 GFM 锚点，按物理文件在 `evospec/specs/**/acceptance.md` 集合内去重查撞号，原生支持 `evospec/devlog/*.md` 归档链接精确覆盖与 `evospec/decisions/*.md` 跨分卷全局 `D-xxxx` 撞号检测（单文件项目完全向后兼容），并由 `CheckChanges` 只读扫描 `evospec/changes/*/change.md` 确定性解析现代“阶段 · 状态”与首版“开发阶段：X ｜ 执行状态：Y”首行（非标准诚实标 `unparsed`）；输出沿用 JSON Schema 1 与 `IN-029`（检查完成统一返回 `success`，客观发现或解析条目记入 `results[]`）。同层另独立分流纯只读的 [hook reminder](../../cmd/evospec/hook.go)（复用于 [internal/manage/hook.go](../../internal/manage/hook.go)），使用专属 Schema 1 包装不改动 `manage.Result`，未启用静默退出 `0`，异常与 FIFO 返回 `review_required` 且不伪造版本。

[文件操作](../../internal/platform)按组暂存，核实旧件后在同卷换入，回读目标及原件。六个 Skill 作为一组，项目引导可以独立使用。跨组部分成功会单独返回。发生冲突时只恢复可确认的现场，遇到并发编辑保留双方和恢复位置。文件系统能力决定能否交换或需要分步移动，未提供跨卷事务或后台恢复服务。

便携程序与[个人自安装](../../internal/manage/self.go)共存。`install.json` 只记录自安装归属、程序摘要、目标和必要配置，不能用来删除任意外部文件。终端片段及 Windows 用户 Path 的管理随目标平台编译。完整个人卸载优先处理资源，前序受阻时保留管理入口。

## 构建和适用边界

[Go 模块](../../go.mod)以 Go 1.26 为语言基线，平台接口依赖锁定的 `golang.org/x/sys`。[构建脚本](../../scripts/build.sh)运行校验、静态检查和测试，再以 `CGO_ENABLED=0`、`-trimpath` 产生本地候选和 SHA-256 清单。运行管理程序无需 Go 环境。仓库根目录的 [evals/](../../evals/README.md) 为开发期独立 Python 3 行为回归评测套件（6 组去过拟合夹具、L1 确定性评分器与隔离运行器），不进入 Go `embed` 与发布产物。

0.5.4 验证覆盖十代历史（`0.1.2`～`0.5.3`）一步配套升级、跨版新可选工具非阻塞提示（`0.5.3 → 0.5.4` 精准预告 `design-check` 与 `review` 且不自动装）、重复更新静默、新装一致性、停用卸载、手改保护、选装工具 `1.0.0`～`1.2.0` → `1.3.0` 升级与五项按需工具全生命周期、`check knowledge` 分卷与安全对抗、`check changes` 确定性解析与 FIFO 防护、`hook reminder` 全矩阵及 `CLAUDE.md` 显式审批导入。macOS ARM64 有本地运行证据，macOS AMD64 在转译环境运行，Linux 与 Windows AMD64 由 GitHub Actions `ubuntu-latest` / `windows-latest` CI 与 Release CI 实机验证 Go 6 包、Python 32 项单测、`install.ps1` 语法校验与离线完整 CLI 生命周期冒烟（个人 Windows 下载信誉、Linux 桌面端与真实宿主加载待验）。详见[平台验证范围](../../docs/management.md#获取和核对)。命令行下载未覆盖浏览器下载后的系统放行。
