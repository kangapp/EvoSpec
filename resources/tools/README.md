# EvoSpec 工具类 Skill · v1.3.0

已经有改动想法，想知道会影响谁，用 [evospec-impact](evospec-impact/SKILL.md)。手头有个结论，想知道证据够不够，用 [evospec-challenge](evospec-challenge/SKILL.md)。想法还说不全、找不到准词或怕 AI 乱脑补，先结合项目翻译并确认再动手，用 [evospec-sharpen](evospec-sharpen/SKILL.md)。想对指定网页做多视口确定性体检、抓出对比度/溢出/触屏死角与常见 AI 模板味信号，用 [evospec-design-check](evospec-design-check/SKILL.md)。想在验收或合并前对照项目决策、规格与验收标准对本次改动做只读红队复核与测试真实性审计，用 [evospec-review](evospec-review/SKILL.md)。五项工具均可单独使用，只在明确要求时调用，沿用当前项目的约定和授权。

## 直接问一句

在 Codex 中装好后，任选一句，换成自己的问题。

> `$evospec-impact` 我想把默认导出的文件名从 output.json 改成 members.json，会影响谁？

除了这次生成的文件，还要看下次读取。比如同事的脚本仍找旧文件，甚至会把上次的名单当成这次的结果。

> `$evospec-challenge` 说明里写了每 30 秒自动保存，我画完等半分钟就能放心关掉吗？

工具会核对最后一笔有没有写入文件。若只有说明或模拟结果，会说明还缺什么证据。

> `$evospec-sharpen` 列表里点一项想直接看和改详情，不想跳走也不想弹窗挡死列表，改完关掉还能一眼看出刚动过哪条。

工具会先读当前页面代码和已有决定，用项目里的具体对象给出准确的交互说法、补齐最容易漏的边界，并交出一份一屏可读的「意图确认稿」，等你确认后再进入后续流程。

> `$evospec-design-check` 帮我体检一下 `dist/index.html`，看看桌面和手机端有没有对比度不够、溢出或 AI 模板味问题，先只给报告别改代码。

工具会运行随附的零依赖只读脚本 `scripts/design-lint.mjs`（需 Node.js 22+ 与本机 Chrome/Chromium/Edge），在三帧视口采集客观证据，把硬底线（`errors`）与可结合题材附理由保留的模板味信号（`signals`）分开列出；缺少运行环境时如实降级为静态核对。

> `$evospec-review` 对当前未提交改动做一次只读变更红队复核，对照决策、验收标准和测试真实性输出分级报告，别改代码。

工具会先对齐项目 `decision.md`、`specs/` 与在途 `change.md`，沿历史红线与违约扩围、测试真实性（反假绿灯 mock/浅断言/削弱原断言）与工程高危边界三维核查，分级列出阻断交付、需人确认取舍与可保留说明，全程零修改。

普通提问不需要写验收表、准备脚本或启动独立评审。工具可以在临时副本做小范围验证，不顺手改项目或推进阶段。`evospec-sharpen` 与 `evospec-review` 为纯文本工具（仅 `SKILL.md` 与 `agents/openai.yaml`），不依赖脚本；`evospec-design-check` 仅依赖 Node.js 22+ 与本机浏览器，无需 npm 安装。

## 选一种使用方式

- **免安装**　在当前项目里把下句中的路径换成所选工具的实际路径。「请读取并使用 `/解压目录/evospec-impact/SKILL.md`。切换图纸时去掉保存提示会怎样？」在 EvoSpec 仓库可直接指定 `resources/tools/evospec-impact/SKILL.md`、`resources/tools/evospec-challenge/SKILL.md`、`resources/tools/evospec-sharpen/SKILL.md`、`resources/tools/evospec-design-check/SKILL.md` 或 `resources/tools/evospec-review/SKILL.md`。
- **用 CLI 选装**　EvoSpec 0.4.0 起随程序携带工具（本版含五项），默认不装。例如在目标项目运行 `evospec install tools --scope project --host codex --tool review --dry-run`，核实预览后去掉 `--dry-run`。见[可选工具](https://github.com/kangapp/EvoSpec/blob/master/docs/management.md#可选工具)。
- **手动放置**　把选中的整个目录复制到目标项目的 `.agents/skills/`，或个人 `$CODEX_HOME/skills/`（默认 `~/.codex/skills/`）。例如 `.agents/skills/evospec-impact/SKILL.md`。已有同名目录先核对，保留原件，避免重复安装。新开会话后用上面的问法。

CLI 选装的副本由 CLI 检查、更新和移除。手动放置的目录由自己维护，CLI 不会接管、更新或卸载，移除时只移走自己放入的目录，重开会话。本仓库的项目级安装由正式 CLI 管理，在此开发时用免安装方式。Codex 元数据关闭隐式调用，其他宿主可直接指定文件，自动发现与开关未验证。

## 需要复跑或独立评审时

可以在原问题前加上下面任一句。普通点名不要求保留验证程序。

> 请用 `evospec-impact` 做可复用对照。保留能在干净副本重跑的程序和命令，说明这次操作和下次使用有什么差异。

> 请用 `evospec-challenge` 做独立反证和自动复验。允许两个独立评审并行检查相同材料，请主会话核对每份证据后再判断。

[影响分析](evospec-impact/references/compare.md)只用一个会话。比较器把原状和改动各跑两次，检查起点、当次结果和后续影响。适合会在下个版本、其他机器或交接时再核对的问题。

[检验判断](evospec-challenge/references/arena.md)需要宿主开两个独立会话，加上主会话共计三次模型会话。每份获准的验证程序经首次记录后再自动跑两次。脚本不调用模型。无法分开评审时，说明限制并退回单次核验。可重复的差异也须符合原主张，独立意见相同不保证结论正确。

## 要在下一版继续检查时

> 请用 `evospec-impact` 交付回归脚本。共同停用后手写内容要保留，本次新增“重新启用后检查两个宿主”，请单独验证。

> 请用 `evospec-challenge` 交付回归脚本。检查成功能证明版本配套吗？请保护异版时的警告，再检查修复后警告消失。

两个工具都能单独核对[行为断言与新增路径](evospec-impact/references/regression.md)。已有 EvoSpec 验收标准时，直接引用原编号和预期分句，免写另一份预期文件。下例在 EvoSpec 仓库根目录核对单独停用一个宿主时另一入口是否保留。使用独立包时把检查器和验收文件换成实际路径。

~~~sh
python3 resources/tools/evospec-impact/scripts/check.py evospec/specs/installation/acceptance.md observed.json --require IN-032/单停
~~~

在真实入口执行已有测试或补上判定，按「编号/操作 → 原文分句 → [判定, 实测证据]」生成 observed.json。检查器核对原文和判定，无法从中文自动推导测试。只对已测分句下结论，前提、未引用部分及新增要求仍需核读。逐条用 `--require` 指出必测操作。缺路径、引用失效或证据不足时单列缺口。没有适用标准时可沿用独立 JSON 预期。网页题需实跑浏览器，读回用户可见的结果。

v1.0.2 起，检查器还能读取变更稿列表中的标准定义和 `##` 旅程标题，并用 `--init` 生成判定恒为 `null` 的骨架；`--from-go-json` 与 `--from-junit` 只把真实测试记录填进证据草稿，不会自动改成通过。v1.0.3 起，全部工具脚本显式以 UTF-8 输出标准流，避免 Windows 默认代码页编码异常。

重跑时请沿用交付的探针命令并生成新的观测文件，成功后再执行对应工具的检查。使用原文时，加 `--previous previous.json` 可从上次已核准的观测中检查漏测的路径或分句，不比较旧值。两份工具目录可独立复制，随附的检查器与回归说明保持一致。对照是否可重复、反例能否复现和产品行为是否符合预期分别判断。

增强路径使用 Python 3 标准库。只在已授权的隔离环境里运行审阅过的本地程序。提供无凭据、无链接的最小材料副本。临时目录和独立 HOME 不提供系统级隔离。工具自测可在本目录运行 `python3 -B -m unittest discover -s tests -v`。

## 只想追溯一项决定

没有单独的溯源工具，可直接问下面这句。

> 请沿项目记录追溯最初理由、放弃的选择、后续替代和当前适用范围，引用原始依据，区分事实、推断和未知。
