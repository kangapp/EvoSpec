<p align="center">
  <img src="docs/assets/banner.png" width="100%" alt="EvoSpec · Agent Skills for Spec-Driven Development">
</p>

<h1 align="center">让 AI 自主探索，让人决定关键取舍</h1>

<p align="center">
  EvoSpec 是一套可以装进 Codex、Claude Code 和 Cursor 的 Agent Skills。<br>
  和 AI 一起看懂问题、做出产品，让下一次迭代接得上今天的决定。
</p>

<p align="center">
  <strong><a href="#深入理解">深入理解</a>　·　<a href="#共同创造">共同创造</a>　·　<a href="#持续演化">持续演化</a></strong>
</p>

<p align="center">
  <a href="https://kangapp.github.io/EvoSpec/#start">免安装体验</a> · <a href="#快速开始">快速开始</a> · <a href="docs/building-evospec.md">真实开发案例</a> · <a href="#能力全景">能力全景</a>
</p>

“先查清楚再改。重要的决定先问我。别忘了上次那个例外。”

EvoSpec 把协作方式和已经确认的产品决定留在项目里。下次开新会话，你可以从上次那个例外接着聊。

AI 主动查证，遇到关键取舍时邀请你参与。你们一起把决定写成具体的产品规则，让开发和验收有同一份依据。这就是**规格驱动开发（SDD）**。

<a name="从一个问题到一次产品迭代"></a>

## 深入理解

周一早上，运营同事发来一张看板截图。

> **你**　支付成功率从 96% 跌到了 89%。是不是收银台改版出了问题？要不要回退？

在这次[模拟调查](examples/exploration/materials.md)中，AI 先核对“成功”是怎么算的。看板要收到消息才计数，团队判断顾客有没有付款则看最终结算。

> **AI**　按最终结算，成功率从 96% 降到了 95%，实际下降了一个百分点。发布单只写了改版计划，还查不到哪些顾客用过新版。现有证据不足以建议回退。
>
> 本期一万笔订单里，看板净少记了 600 笔。即使假设补回 600 笔，两边都显示 95%，账也没对上。

[![支付调查演示截图。看板下降七个百分点，结算只下降一个百分点。订单对账显示 800 笔不一致](docs/assets/payment-investigation.png)](https://kangapp.github.io/EvoSpec/)

> **你**　先停一下。两边都是 95%，怎么还会对不上？

> **AI**　看板漏记了 700 笔，又多记了 100 笔。假设补回 600 笔，还剩 100 笔漏记和 100 笔多记。**总数相同，名单里仍有 200 笔差异。**
>
> 目前只有 500 笔漏记能查到消息晚到的证据。补回 600 笔只是推演。

**[自己试算一次](https://kangapp.github.io/EvoSpec/#trial)**，把 500 调到 600。再想一想，下次怎样让运营同事自己看出来？

## 共同创造

假设你决定改进看板。接下来是一段共创示例。

> **你**　给看板加个更新时间，能避免大家误判吗？

> **AI**　更新时间能告诉运营数据有多新。可就算两边刚刚刷新，那 200 笔差异还是藏在两个 95% 里。要不要把两组差异直接列在首页？

> **你**　首页别铺满明细。平时扫一眼就够了，有问题再点进去。

> **AI**　那就保留原来的成功率。名单有差异时，旁边多一行提示。点开后，把需要查消息投递和需要核实履约的订单分开。

**[点开看板原型](https://kangapp.github.io/EvoSpec/prototype.html)**，试试能不能一眼看出该查哪两组订单。下面是这个设计示例展开后的样子。

[![共创原型。两边都是 95%，展开 200 笔待核对，分别看到仅结算成功和仅看板成功各 100 笔](docs/assets/payment-prototype.png)](https://kangapp.github.io/EvoSpec/prototype.html)

你确认方案后，AI 把刚才的反例写进验收标准。

> 当两边都是 95%，但名单里有 200 笔差异时，首页应提示「200 笔待核对」。展开后，能分别看到仅结算成功和仅看板成功各 100 笔。

> **你**　按这个方案完成设计、开发和测试。重大取舍再和我讨论，做好后带我体验。

> **AI**　我查到运营只能看汇总，订单明细只有财务能看。展开分组时，运营需要看到订单号吗？这会改变现有权限。

> **你**　保留现有权限。运营看到分组和核查方向就够了。

AI 补上两种角色的验收标准，继续开发和测试。验收时，你可以先用运营身份展开提示，再让财务核对具体订单。**是否接受交付，由你确认。**

<a name="让项目拥有持续演化的记忆"></a>

## 持续演化

几个月后，你在另一个已接入 EvoSpec 的 AI 工具里打开同一项目。

> **你**　上次做的支付对账，能用来核对退款吗？

> **AI**　我找到了上次的验收标准。两边总数一样，也要比对名单。你们还决定了首页只提示差异，按需展开。可以从这两个做法开始。
>
> 不过，得先查清一笔支付能不能分多次退款。如果可以，按支付单号去重就会把两次退款算成一次。

AI 能接着做，是因为上次交付后，项目里的 Markdown 文件留下了这样的[记录](docs/knowledge.md#换一个会话继续工作)。

| 上次留下的内容 | 这次核对退款时 |
| --- | --- |
| 甲只在看板成功，乙只在结算成功，应提示两笔差异 | 换成两笔退款，仍能检验总数相同的例外 |
| 两份支付名单按支付单号核对 | 先查能否分次退款，再决定用哪个编号 |

探索中哪些发现值得[长期保留](docs/knowledge.md)，由你选择。新证据可以改变对现状的理解，已有的产品约定要不要改，仍然一起决定。

## EvoSpec 自己也在使用 EvoSpec

上面的支付订单是合成的。用它验收 EvoSpec 0.2.0 时，我们发现了一个真实问题。刚追到一组订单，切到总结就得重新找位置。

这次反馈改变了产品。现在你可以在[调查演示](https://kangapp.github.io/EvoSpec/)里选「仅看板成功」，展开依据，再切到「探索中」。那 100 笔订单和刚才展开的依据都还在。

[我们如何使用 EvoSpec 开发 EvoSpec](docs/building-evospec.md) · [当时的复验记录](evospec/archive/2026-12-24-0009-integrated-exploration/verification/review.md#从反馈到复验) · [交付后留下的规格](evospec/specs/exploration/spec.md#同一份认知按需要重组)

<a name="八项专业探索"></a>
<a name="五个核心-skill"></a>
<a name="skill-如何协作"></a>

## 能力全景

![八项专业探索和五个核心 Skill 围绕同一个问题按需组合，复用获准保留的项目知识](docs/assets/collaboration.svg)

**[八项专业探索](docs/exploration.md)** 帮你看懂业务、领域、产品、架构、数据、指标、执行链路和历史。可以单独用一项，也可以交给 AI 顺着线索组合，无需代码仓库。

**[五个核心 Skill](docs/collaboration.md)** 支持探索共创、规格演化、变更管理、成果验收和一致性审查。就像验收看板时还能追查一笔订单，专业探索随时可以参与。

日常改个错字可以直接做。遇到值得一起想清楚的事，说出你关心的问题就好。

- “刚接手这个仓库，带我从一次用户操作看懂系统是怎么搭起来的。”
- “我想帮小剧场排班。先聊聊演出当天最容易出错的地方。”
- “系统迭代了三年，帮我看看哪些地方已经偏离了当初的约定。”

## 亲手试一次

**只用浏览器。** [从一张运营周报开始](https://kangapp.github.io/EvoSpec/#start)，逐步加入结算和回执，试试把回执来源换成测试环境。演示使用合成材料，不连接 AI。页底可下载单文件离线版。

**和自己的 AI 一起试。** [从原始材料开始调查](docs/payment.md#先问一个需要做决定的问题)，也可以直接[练习共创看板](docs/payment.md#把发现带回产品设计)。

## 快速开始

在 Codex、Claude Code 或 Cursor 中打开一个空文件夹或现有项目。下面的请求会在个人环境安装管理程序和 Skill，按需配置 PATH，并只在当前项目写入协作引导。[0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0) 未提供发布者签名，请先查看[核验方法与平台限制](docs/management.md#获取和核对)。已有旧版请看[升级与增装](docs/getting-started.md#其他安装方式)。

```text
请按以下指南从官方发布页获取并核验 EvoSpec，完成安装，启用当前项目，允许按需配置用户级 PATH。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

安装后在这个项目里新开会话。没有现成资料也可以直接试。

> 用 EvoSpec 带我了解一家外卖平台。假设我点了一份 30 元的午餐，用了 5 元优惠券。从下单到送达，顾客、商家、骑手和平台分别做了什么？先讲全貌，再挑一个容易误解的地方讲给我听。只讨论，不写文件。

接着问“如果平台出 3 元、商家出 2 元，顾客要多付吗？”想看 AI 换个会话还能不能接上，可以[只留一条记录，再问部分退款](docs/getting-started.md#换个会话试试)。

[第一次使用](docs/getting-started.md) · [完整支付案例](docs/payment.md) · [项目知识与接续](docs/knowledge.md) · [安装、更新与卸载](docs/management.md)

## 开源与品牌

EvoSpec 采用 [Apache License 2.0](LICENSE)。欢迎个人与组织使用、修改、分发并集成到商业或闭源产品中。再分发时请随附许可证，在修改过的文件中显著标明修改，并保留适用的声明。第三方组件沿用各自的许可证。

第三方修改版可沿用 `evospec-*` 和 `evospec/` 等兼容性标识，请说明来源、维护者和主要改动。品牌名称、Logo 与官方身份的使用请参阅[品牌使用规范](TRADEMARKS.md)。

---

<p align="center">
  <img src="docs/assets/logo.png" width="64" alt="EvoSpec 折纸 E"><br>
  <strong>让 AI 充分发挥创造力，让人始终参与创造。</strong>
</p>

<p align="center">
  <a href="#快速开始">开始使用 EvoSpec</a>　·　<a href="docs/collaboration.md">协作指南</a>　·　<a href="docs/management.md">安装管理</a>　·　<a href="https://github.com/kangapp/EvoSpec/issues">反馈与建议</a>
</p>
