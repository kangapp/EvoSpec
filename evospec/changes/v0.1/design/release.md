# 发布、安装位置与管理程序自身的维护

[已确认的方向](../../../decision.md)是用户取得适用的原生程序后即可离线管理。开发者需要 Go 工具链，早期用户不需要安装 Go、Node.js、Python 或另一个管理器。首版既不联网自更新，也不附带 Hook。

## 从源码到可信的本地程序

1. 在干净源码上锁定目标发布版本和构建工具链。以 Go 1.26 的语言与 API 兼容基线为候选，本轮实际使用 Go 1.27.5。优先标准库，限平台文件和注册表操作采用 Go 项目的 [x/sys](https://pkg.go.dev/golang.org/x/sys)。固定模块版本和校验记录，开发前再核对维护状态。正式构建执行模块校验、单元与集成测试、资源完整性和安装布局验证。
2. 按系统和处理器设置 `GOOS`、`GOARCH`，使用 `CGO_ENABLED=0`、`-trimpath`。用统一版本构建每个目标的单个文件，示例 `evospec-0.1.0-darwin-arm64`、`evospec-0.1.0-windows-amd64.exe`。程序自报版本、系统与架构。发布说明给出源版本、工具链、适用组合及原始构建依据。交叉构建只用于提前检查。
3. 在可用条件下完成平台签名、适用公证和验证。对**最终发布字节**计算 SHA-256，在经过核实的官方发布位置提供文件名、摘要、签名状态和安装步骤。优先考虑 GitHub Releases，具备条件时使用[不可变发布](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)和[发布验证](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/secure-your-dependencies/verify-release-integrity)。不要求用户安装专门客户端。
4. 用真实下载件走一遍干净环境的获取、核验、首次运行、安装、离线启用、更新及退出。系统有执行权限要求时，先核实来源和完整性，再仅为相应文件设置必要的执行权限。平台、宿主入口、版本和验证限制分别公布。说明便携路径与个人安装的区别，不能要求先运行未知文件才能判断其来源。

文件摘要只能与可信发布记录比对。实际取得的发布文件、来源账号、版本、平台和可用签名证据要一起核实。AI 协助下载也遵循同样的先后顺序，不自动执行远程脚本、不把未知的 PATH 命中当成可信程序。

### 保存下一版需要的资源依据

[构建脚本](../../../../scripts/build.sh)从同一次构建的内嵌内容生成 `evospec-<版本>-resources.json`，与各平台文件一起计算摘要。它是供维护者留存的发布材料，用户只需目标程序。正式发行后固定版本与内容，核验来源再留存对应材料。同号工作稿用源码提交及构建摘要区分，不能自动晋升为发行依据。

首发的 [predecessor.json](../../../../resources/predecessor.json) 为 `null`。后继版本选择最近一个核实过的正式前序版本，复核该发布记录及摘要，在构建前将其资源基线放入此文件。默认 `compatible=false`，表示需要配套处理。实际验证新旧引导与 Skill 可双向混用后，才在新版本的构建输入中改为 `true` 并记录依据。原发布材料保持原样。版本须早于当前版，五份清单、正文和四种有效边界摘要须齐全。随发布说明列出已验证的直接升级来源与混用边界。详见[存储规则](storage.md)。

### 发布前按平台取证

| 优先级 | 要单独取得的证据 |
| --- | --- |
| macOS ARM64 优先，AMD64 争取 | 检查下载来源、实际安全提示、正常安装和运行。按 [Gatekeeper](https://support.apple.com/guide/security/gatekeeper-and-runtime-protection-sec5599b66df/web)、[Developer ID](https://developer.apple.com/help/account/certificates/create-developer-id-certificates/) 和[公证流程](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution)复核实际条件。临时本地构建的 ad hoc 签名不作正式分发证据 |
| Windows AMD64 优先 | 在普通用户和真实下载的条件下检查可用签名、[SmartScreen 与应用信誉](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)、文件占用、注册表与终端启动行为。签名不保证没有提示。ARM64 留待后续 |
| Linux AMD64 优先，ARM64 争取 | 在目标系统实际核对架构、启动依赖、执行权限、只读目录、Shell、文件系统支持及完整离线操作。容器和转译结果作为前期证据 |

用户已确认优先使用现有签名条件，逐平台验证能否独立安装。若系统拦截、要求新增费用或需要改变分发形态，先说明受影响的用户和正常可行路径，再共同决定。不关闭系统防护、不清除来源标记来通过测试、不自动缩小首版范围。

## 个人长期安装与便携使用

命令语义见[CLI 方案](cli.md)。下载的程序可始终按完整路径便携执行。只有选择 `install cli` 才建立自安装记录。使用原生命令路径，不向任意项目复制程序。

| 系统 | 无合适现有位置时的建议目录 | 自安装记录 |
| --- | --- | --- |
| macOS | `~/Library/Application Support/EvoSpec/bin/` | `~/Library/Application Support/EvoSpec/install.json` |
| Linux | `~/.local/share/evospec/bin/`，有效的 `XDG_DATA_HOME` 替换数据目录前缀 | `$XDG_CONFIG_HOME/evospec/install.json`，未指定时在 `~/.config/evospec/` |
| Windows | `%LOCALAPPDATA%\EvoSpec\bin\` | `%LOCALAPPDATA%\EvoSpec\install.json`，使用机器本地目录以匹配本机可执行文件 |

macOS 和 Linux 可用 [os.UserConfigDir](https://pkg.go.dev/os#UserConfigDir) 定位配置根，Linux 遵循 [XDG 目录约定](https://specifications.freedesktop.org/basedir-spec/latest/)。Windows 优先本机目录，缺少可靠值时不写到意外位置。

**位置决策。** 先查明确指定的目录、可复用的已有自安装，再看 PATH 中现有、安全且属于当前用户的可执行目录，最后采用专属目录。排除空路径、相对路径、项目临时目录、公共可写或无法确认归属的位置。当前运行程序、解析到的命令、已有记录、可见的其他副本要分别说明。已知包管理器或第三方来源指向原渠道。位置只能提示来源，不能单独确权。

**最少记录。** 用版本化的 `install.json` 记录自管理来源、规范化安装目标、版本、程序文件摘要、本次创建的必要目录，以及确实操作过的 PATH 入口、配置位置、原有/新增归属和校验依据。仅用于程序自身。无项目清单、会话、完整环境变量、资源缓存或流水。记录内路径都要重新核实，不把任意旧记录当删除授权。记录缺失时可通过便携程序管理其他能独立核实的对象。

## PATH 处理

- 已能可靠解析到目标时不写。若旧命令仍排在前面，报告实际命中位置和新程序绝对路径，不自动抢占。仅在用户授权后追加一个必要的用户级元素。无安全位置或无法确定真实 Shell 时，保留现场并给出完整路径。当前进程不能替父终端刷新环境。
- zsh 优先验证实际 `ZDOTDIR` 下的 `.zshrc`，Bash 只在确认真实启动路径时选择相应用户配置。把独立的带标记片段放在可安全执行的位置，字面量引用路径并按完整元素检查，避免重复和在 PATH 为空时引入当前目录。异常字符、无法定位的启动链或其他 Shell 给出手动选项。管理程序不自动执行用户启动脚本。
- Windows 仅对当前用户的 `Environment\Path` 操作，保留原类型、顺序和未展开变量。以展开后的有效路径比较，保留既有原文。按[平台环境变量规则](https://learn.microsoft.com/en-us/windows/win32/procthread/environment-variables)和[配置变化通知](https://learn.microsoft.com/en-us/windows/win32/winmsg/wm-settingchange)验证新进程的实际继承情况。无法区分系统级、用户级或第三方管理时不全量回写进程 PATH。
- 复查写入内容、当前命令解析、新开终端的验证方式和重启要求。由 AI 在获准的实际终端中验证，未测试未来终端时说明未知。退出时保留公共目录、用户已有或改动过的项。只清理明确由本次安装加入、没有其他依赖的专属入口及空目录。

## 更新和卸载的先后顺序

**更新用已经核验的目标版本程序启动。** 它在旧安装位置外运行，检查自管理记录、当前文件、可执行版本、命令冲突和兼容性。先为所选组准备资源，核对兼容关系，再分别执行。替换程序时在同卷暂存并核对字节，验证已确认来源的新入口可执行且自报版本符合预期，安装记录随程序同组写入并回读。失败时按[原件恢复规则](storage.md)保留至少一个可用的管理入口。单纯运行较旧的便携程序不会回退其他资源。

默认在已选资源之后替换个人程序。预检与替换前复核个人资源是否仍可管理。遇到未能接管的旧内容时保留原程序，提示用可信原版核查。仅在单独选择 `update cli`、可完整核对影响且明确接受由备用入口维护旧资源时，才允许单独替换。无法安全读取时不提供此选择。已更新资源可由取得的目标便携程序继续管理。

**卸载用同一份预检。** 完整个人退出按已确认归属处理资源、专属环境配置，最后处理 CLI 和记录。若前序未完成，优先保留管理入口。程序和变更记录分步检查，独立卸载 CLI 不移除项目引导、Skill 或用户的便携原件。

- macOS 与 Linux 先验证实际执行文件与目标身份，再按同卷替换或移除。原进程可继续持有旧映像，按新路径启动的程序另行核实。遇到锁定或权限问题时按实际结果报告。
- Windows 优先由位于目标之外的已验证程序完成更新和移除，避免当前或其他进程持有的映像导致[删除失败或延迟生效](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-deletefilew)。自卸载预检若判断当前文件无法安全移除，先保留 CLI，明确如何从同版便携程序重试。可由已获授权的宿主 AI 用核验一致的临时副本，在原命令退出后执行同一范围并核对残留。没有独立调用者时提供可直接使用的重试步骤。无须部署常驻助手。
- 对文件占用、拒绝写入、用户后来新增配置和恢复失败，报告受影响的位置、当前可用入口和可重试操作。没有验证删除完成时不能报告成功。Windows 的直接自卸载体验必须在真机验证，若常见环境仍不能独立退出，先处理阻塞或提出新的取舍。
