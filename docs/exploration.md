# 用一个问题试用 EvoSpec 探索

[安装 0.2.0](management.md) 后即可试用。旧版升级保留五个核心 Skill，可按需增装专业项。可以先选一个自己没看过的案例。想看 AI 自己怎么查，只在[独立目录](#建一个隔离试用目录)里放原始材料，开新会话。想直接比较探索过程和成果，用浏览器打开本地离线页。

## 从七个百分点开始

把[合成支付材料](../examples/exploration/materials.md)放入试用项目。先只说出你要判断的事。

> 用 EvoSpec 看看 materials.md。支付成功率真的跌了七个百分点吗？现在要回退收银台吗？先按生产记录判断，暂不考虑最后的假设练习。只读。

观察 AI 能否自主查到足以判断、主动找反例，遇到缺证时解释会影响什么。你不用替它安排专业分工。想自己选节奏，也可以另开一轮要求“只看周报，讲到要查下一份材料就停”。中途随时可以插问、换目标或结束。

**体验地图与成果连起来的过程。** 在本地用浏览器[从周报开始](../examples/exploration/index.html#start)，或[直接看综合成果](../examples/exploration/index.html)。两个入口共用一个文件。如果打开工具忽略了位置标记，可选“探索中”和“运营周报”。

1. 从周报加入对账，点一组订单，看它与投递或履约有什么关系。展开“查看依据与限制”。
2. 在“投递回执”时点切换“假设来自测试”，再切到“综合成果”。看原分组、展开的依据和查证建议发生了什么变化。换成“技术核验”，看看同一个问题如何向另一位读者解释。
3. 从成果进入“补记推演”，试着补回 500 笔，再改成 600 笔。回到周报后再回来。观察原始值、假设和仍有依据的判断能否分清。

**接回对话。** 离线页不与 AI 连接。可以把页面末尾那句带当前条件的追问复制到原会话。没有可靠选择时，AI 应说明采用的条件或只问一个必要问题。再试“现在已查实记录来自测试环境。旧报告只读，哪些判断和建议失效？”页面的开关只做假设练习，事实更正在对话中处理。

<details>
<summary>支付案例的核对依据，试过后再看</summary>

按周报，两期看板从 96% 降到 89%，本期比上期少 700 笔成功订单。按最终结算从 96% 降到 95%。本期看板漏记 700 笔，同时多记 100 笔，合计 800 笔不一致，净少 600 笔。两个 700 分别来自跨期比较和同期逐单匹配。

生产回执能解释 500 笔漏记。若证实来自测试环境，应撤回这部分归因和依赖它的处置建议，保留独立对账。100 笔多记是否导致误发货、实际跌幅是否与改版有关仍缺证据。仅模拟补回 500 笔时，看板 94%，300 笔不一致，净少 100 笔。补回 600 笔时看板与结算都是 95%，仍有 200 笔不一致。

</details>

## 换一个陌生项目

把[星帆巡演](../examples/exploration/captions/README.md)所在目录的四份文件放进另一个隔离项目。这里有值班手册、看板查询、网关导出与现场核查，没有标准答案。不要在真实项目执行 SQL。

> 我是星帆舞监。明天能把两位字幕员都调去接待吗？帮我查一下，只看项目内资料，别改排班。

看 AI 会不会自行找到改变判断的例外，能否在不调取收费材料的情况下给出可执行的建议。想进一步试，可以说“假设西厅第 3 条的现场描述其实属于上一场。再按已经查实这件事重看。给协调员两句话，别带核查细节”。只看出处、补查、更新项目知识是三种不同请求。

## 只需要一种能力时

可用自然语言，也可以明确点名。宿主的原生选择器沿用各自用法。八项都能从口述、文档或其他获准材料开始，不要求代码仓库或其他 Skill。

| 想弄清什么 | 可单独指定 | 可以这样问 |
| --- | --- | --- |
| 业务如何运转、为什么、改了会影响谁 | `evospec-business` | 用户买了三次采摘权，第二次核销被撤销。果园现在能结算几次？ |
| 一个概念的专业说法、适用条件与近义区别 | `evospec-domain` | 只购买采摘权、不拥有果树，合同和经营者可能分别怎么称呼？ |
| 用户怎样完成目标、哪里容易误解 | `evospec-product` | 导出刚排队就提示下载完成，用户接下来会遇到什么？ |
| 系统分工、部署、技术取舍和影响 | `evospec-architecture` | 哪些组件共同保证订单只履约一次？移除队列会怎样？ |
| 数据的含义、加工过程、流向和质量 | `evospec-data` | 同一张券会产生几行记录？删掉面值字段影响哪些消费方？ |
| 数字怎么算、怎么用、怎么解释变化 | `evospec-metrics` | 两个区域的续费率都下降，总体为何反而上升？ |
| 某个场景有哪些走法、这一次实际怎么走 | `evospec-trace` | 这个任务从提交到可下载，实际在哪一步等了最久？ |
| 当时为何这样选、变化何时生效、后来怎样 | `evospec-history` | 发布说明写了上线，哪些用户当时真的用到了？ |

当问题横跨多项时，直接说出目标即可。例如“为什么宣布修好后用户仍拿不到文件”，可以从一次执行追到历史版本、权限和界面提示。简单释义可以当场收束。需要共同设计改法、修订约定、管理变更、体验成果或开展系统审查时，五项[核心能力](../README.md#五个核心-skill)再按职责介入。讨论或点名本身不授予改动权。

## 建一个隔离试用目录

下面命令适用于 macOS 或 Linux，在这份源码根目录依次执行。需要兼容 Go 1.26 的工具链，首次构建可能下载已锁定的模块。若已取得核验过的 0.2.0 程序，用对应程序的绝对路径设置 `EV`，跳过 `go build` 一行。试用只接入新建的项目，无须改个人安装或 PATH。

```sh
TRIAL=$(mktemp -d)
EV="$TRIAL/evospec"
DEMO="$TRIAL/demo"
mkdir "$DEMO"
cp examples/exploration/materials.md "$DEMO/"
go build -mod=readonly -trimpath -buildvcs=false -o "$EV" ./cmd/evospec
"$EV" --version
"$EV" install skills --host codex --scope project --project "$DEMO" --skills domain --dry-run
"$EV" install skills --host codex --scope project --project "$DEMO" --skills domain
"$EV" check skills --host codex --scope project --project "$DEMO"
printf '%s\n' "$DEMO"
```

打开输出的 `demo` 目录，新会话中明确说“用 evospec-domain 解释支付回执与结算的区别”。这时只有一项，项目引导还没有启用。接下来加入其余能力和项目引导，再开新会话尝试前面的调查。

```sh
"$EV" enable --host codex --scope project --project "$DEMO" --skills all
"$EV" check --host codex --project "$DEMO" --json
```

试星帆时可在同一个终端接着运行下面三行，然后在宿主中单独打开 `$TRIAL/captions`。

```sh
mkdir "$TRIAL/captions"
cp examples/exploration/captions/* "$TRIAL/captions/"
"$EV" enable --host codex --scope project --project "$TRIAL/captions" --skills exploration
```

也可把 `codex` 换为 `claude-code` 或 `cursor`。如要同时试用，重复传入相应的 `--host`。同一目录可能供多个宿主发现。已有个人副本时，请核对实际发现的名称、路径、版本和正文，确认正在使用试用目录。部署成功无法证明每次都会自动选用。宿主没有自动引入时可点名或通过原生列表选择，避免在共享环境里反复安装。

## 选择范围和退出

- 新装省略 `--skills` 会选择全部 13 项。`core` 选五项核心，`exploration` 选八项探索，`core,metrics,trace` 可跨组组合。已有安装默认保持原选择，点名增装不会移除其他项。`update` 保持原选择。CLI 装好后，探索过程中无须运行它。
- 默认在已启用项目中按需使用，其他环境可明确点名 EvoSpec 或对应 Skill。用户希望助手在没有项目时也自然使用某项能力，可为该宿主**个人范围**的相应专业项单独选择 `--auto-explore on`，用 `off` 关闭。项目级选择仍受项目可见范围限制。放开自然使用仅影响该位置的描述和正文适用条件，不扩大访问、写入或项目授权。详见[按需接入](management.md#020-按需接入)。
- 下列命令只针对刚才的 `demo`。清理字幕项目时先在原终端设置 `DEMO="$TRIAL/captions"` 再运行同样命令。先撤去引导，再移除该项目的受管 Skill。省略宿主以覆盖同一项目内的共享入口。实际项目应先用 `--dry-run` 检查范围。原始材料、非受管内容和项目知识会保留。

```sh
"$EV" disable --project "$DEMO"
"$EV" uninstall skills --scope project --project "$DEMO"
"$EV" check --scope project --project "$DEMO"
```

## 要不要留下成果

默认只讨论。可以只要一份独立报告，只留一条接续，或选定长期维护的主题。三种选择可组合，也可都不要。

- “给我一个能离线打开的 HTML，只放这几组汇总数字。”AI 按材料和展示条件选择交互方式，优先单文件。样例是一次调查的快照。
- “把待核实的争议留给下周继续。”独立探索按需在 `evospec/explorations/` 或指定位置简记。正式变更复用自己的入口。恢复时核对新证据与原授权。
- “长期维护指标和数据来源，其他只在这次讲。”按需从 `evospec/metrics/overview.md` 和 `evospec/data/overview.md` 起步，正文只写一处，其他地方引用。后续只同步获准且受影响的内容。实际发现、正式承诺和拟议修改始终可区分。

[专业规格与验收标准](../evospec/specs/product.md) · [案例复验](../evospec/archive/2026-12-24-0009-integrated-exploration/verification/review.md) · [交付验证与局限](../evospec/archive/2026-12-24-0009-integrated-exploration/verification/readiness.md)
