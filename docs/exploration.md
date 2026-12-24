# 八项专业探索

[返回首页](../README.md#深入理解) · [首次使用](getting-started.md) · [支付案例](payment.md)

你可以带来一句口述、一张截图、一份周报，或一个完整的代码仓库。先讲你想弄懂什么。资料里能查到的，AI 在授权范围内自己查。几种解释会导向不同结论时，再和你核实最关键的条件。

## 只需要一种能力时

八项 Skill 都能单独安装、独立使用。可以直接提问，也可以用正式名称指定视角，或从宿主提供的列表中选择。例如只想读懂报告，可以说下面这句话。

> 用 evospec-domain 带我读这份行业报告。挑出最影响理解的几个术语，用原文里的例子讲给我听。

| Skill | 你可以这样问 | 你能看清什么 |
| --- | --- | --- |
| [业务全景](../resources/skills/evospec-business/SKILL.md)<br>`evospec-business` | 点外卖用了优惠券，商家就少收钱吗？ | 从一笔订单看懂平台和商家怎样分摊优惠，退款时又怎么算。 |
| [领域认知](../resources/skills/evospec-domain/SKILL.md)<br>`evospec-domain` | 提前买下一棵树全年的收成，行业里怎么说？ | 从日常描述找到专业说法，结合协议辨别“认养”和“预售”。 |
| [产品全景](../resources/skills/evospec-product/SKILL.md)<br>`evospec-product` | 页面说“导出成功”，用户为什么还在反复点？ | 跟着用户走到拿到文件那一步，找出容易引起误解的提示。 |
| [技术架构](../resources/skills/evospec-architecture/SKILL.md)<br>`evospec-architecture` | 带我读这个仓库。支付成功后为什么还要发消息到队列？ | 画出系统分工，推演去掉队列后，下游故障会波及哪些服务。 |
| [数据全景](../resources/skills/evospec-data/SKILL.md)<br>`evospec-data` | 两张表各自都对，合起来为什么销售额翻倍了？ | 追到原始订单，看懂每行代表什么，核对合并时有没有重复计数。 |
| [指标全景](../resources/skills/evospec-metrics/SKILL.md)<br>`evospec-metrics` | 两个地区的续费率都降了，为什么整体还在涨？ | 拆开算一遍，看各地续费率和客户占比的变化分别影响了多少。 |
| [执行链路](../resources/skills/evospec-trace/SKILL.md)<br>`evospec-trace` | 这笔退款昨晚就批了，现在到哪一步了？ | 顺着单号核对审批、出款和到账，指出最后能确认的一步和缺少的凭据。 |
| [历史演进](../resources/skills/evospec-history/SKILL.md)<br>`evospec-history` | 这条限制当初为什么加？今天还有必要保留吗？ | 还原当时的取舍，追查何时真正生效，再看哪些理由至今仍然成立。 |

## 从一条线索看懂整个项目

> 我刚接手这个系统。选一笔普通订单，带我看清这门生意怎么运转，先别改代码。

AI 可以先沿顾客、商家和平台的交接，解释谁承诺了什么、怎样才算交付。看完主线，你可以从任何一个让你意外的地方深入。

> **你**　这笔订单取消了，为什么商家还能收到钱？
>
> **AI**　先把货款和补偿分开。我们可以对照取消时间、平台规则和结算明细。只有取消记录，还看不出这笔钱的性质。
>
> **你**　假设确实是补偿。其他取消订单也一样吗？

这时值得换一笔备餐前取消的订单对照，再查适用的规则版本。要解释系统怎么判定补偿，再追到代码和执行记录。找到一个例外后，AI 会把它放回原来的全貌，说明哪些订单适用、哪些还不能判断。

**你可以随时改变观察角度。** 插问一个术语后可以接着查原来的订单。说“只看商家能拿多少钱”时，调查就围绕结算展开。证据足够回答问题时可以结束，不必把所有方向都查一遍。

复杂时，AI 可以用一张逐步展开的探索地图串起发现、疑问和证据。最后给运营看处理建议，给工程师看投递记录，两种读法都能追到同一批订单。能否直接操作视图取决于宿主，普通对话里也可以用表格或分组说明继续追问。

## 从七个百分点开始

准备好[模拟调查材料](../examples/exploration/materials.md)，试着只告诉 AI 你要做的决定。

> 支付成功率真的跌了七个百分点吗？需要回退收银台吗？只读，先按生产记录判断。

[跟着完整案例](payment.md)核对名单、改变证据条件、亲手试算。想看 AI 独立调查，可以在[隔离目录](#建一个隔离试用目录)里只放原始材料。想把发现变成产品改进，可以接着[讨论设计和验收标准](collaboration.md)。

## 换一个陌生项目

把[星帆巡演](../examples/exploration/captions/README.md)所在目录的四份文件放进另一个隔离项目。有值班手册、看板查询、网关导出和现场核查。只读取这些材料，不在真实项目执行 SQL。

> 我是星帆舞监。明天能把两位字幕员都调去接待吗？只看项目内资料，别改排班。

先听 AI 解释调度桌上的绿色状态能证明什么，哪些结论需要现场核查。收费录像不在本次授权内。

这里可以只用领域认知讲清“收到提示”和“观众看到字幕”的区别。要决定能不能借人，就需要把看板怎么算、现场实际发生了什么、两厅谁来值守连起来看。接着挑一个方向深入。

- **换一个前提。** “假设西厅第 3 条核查属于上一场，哪些判断要调整？如果已经查实，又该怎么说？”
- **试一种安排。** “接待至少需要借调一人。假设两厅同时需要值守，有哪些方案？先别通知任何人。”
- **换一位读者。** “给协调员两句话，说明建议和理由，不带现场核查细节。”

做完再看[我们用这道题复验时发现了什么](building-evospec.md#为什么又去看了一场演出)。

## 要不要留下成果

默认只在对话中回答。你可以只要一份离线报告，只给下周留一条线索，或指定团队想长期维护的知识。[按用途选择留存方式](knowledge.md#选择留下什么)。

## 建一个隔离试用目录

已按[首次使用](getting-started.md)在新文件夹启用全部能力，可以直接把案例材料放进去。下面适合想用命令行验证“只装一项，再按需组合”的读者。

<details>
<summary><strong>展开 macOS 或 Linux 试用命令</strong></summary>

在这份源码根目录依次执行。需要兼容 Go 1.26 的工具链，首次构建可能下载已锁定的模块。试用只接入新建的项目，无需改个人安装或 PATH。

**第一步，创建目录并只安装领域认知。** 若已有核验过的 0.2.0 程序，把下面的 `EV="$TRIAL/evospec"` 换成 `EV="/程序的绝对路径"`，同时跳过 `go build` 一行。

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

打开输出的 `demo` 目录，新会话中明确说“用 evospec-domain 解释支付回执与结算的区别”。这时试用目录只有一项，项目引导还没有启用。

**第二步，加入其余能力并启用项目。** 在同一个终端执行以下命令，检查结果后在 `demo` 新开会话，尝试[支付调查](payment.md#先问一个需要做决定的问题)。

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

</details>

## 选择范围和退出

- 新装省略 `--skills` 会选择全部 13 项。`core` 选五项核心，`exploration` 选八项探索，`core,metrics,trace` 可跨组组合。已有安装默认保持原选择，点名增装不会移除其他项。`update` 保持原选择。CLI 装好后，探索过程中无须运行它。
- 默认在已启用项目中按需使用，其他环境可明确点名 EvoSpec 或对应 Skill。用户希望助手在没有项目时也自然使用某项能力，可为该宿主**个人范围**的相应专业项单独选择 `--auto-explore on`，用 `off` 关闭。项目级选择仍受项目可见范围限制。放开自然使用仅影响该位置的描述和正文适用条件，不扩大访问、写入或项目授权。详见[按需接入](management.md#020-按需接入)。

<details>
<summary><strong>清理上面的隔离试用目录</strong></summary>

下列命令只针对刚才的 `demo`。清理字幕项目时先在原终端设置 `DEMO="$TRIAL/captions"` 再运行同样命令。先撤去引导，再移除该项目的受管 Skill。省略宿主以覆盖同一项目内的共享入口。实际项目应先用 `--dry-run` 检查范围。原始材料、非受管内容和项目知识会保留。

```sh
"$EV" disable --project "$DEMO"
"$EV" uninstall skills --scope project --project "$DEMO"
"$EV" check --scope project --project "$DEMO"
```

</details>

[专业规格与验收标准](../evospec/specs/product.md) · [案例复验](../evospec/archive/2026-12-24-0009-integrated-exploration/verification/review.md) · [交付验证与局限](../evospec/archive/2026-12-24-0009-integrated-exploration/verification/readiness.md)
