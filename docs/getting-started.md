# 第一次使用 EvoSpec

[返回首页](../README.md) · [免安装体验](payment.md#在浏览器里试算) · [安装与管理](management.md)

先让 AI 带你看懂一笔外卖订单，再改变一个条件，看看原来的解释是否还成立。这个练习不需要代码、业务资料或真实订单。

## 安装到哪里

在 Codex 桌面应用或 CLI、Claude Code CLI、Cursor 编辑器的 Agent 中打开一个愿意启用 EvoSpec 的文件夹。只想练习，可以新建一个空文件夹。

**推荐个人安装，在当前项目启用。** 以后可以在其他项目里复用这些 Skill。如果只想在当前目录安装，或已有旧版，请先看[其他安装方式](#其他安装方式)。

请先了解 [0.2.0 的核验方式和平台限制](management.md#获取和核对)，本版未提供发布者签名。把下面这段话发给 AI。

```text
请按以下指南从官方发布页获取并核验 EvoSpec，完成安装，启用当前项目，允许按需配置用户级 PATH。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

安装结束后，核对 AI 报告的项目路径、已安装的 Skill 和启用检查结果。首次默认安装十三项，升级保留原选择。

## 开一次新会话

在刚才的文件夹里新开会话，把下面这段话发给 AI。

```text
用 EvoSpec 带我了解一家外卖平台。
假设我点了一份 30 元的午餐，用了 5 元优惠券。
从下单到送达，顾客、商家、骑手和平台分别做了什么？
先讲全貌，再挑一个容易误解的地方讲给我听。只讨论，不写文件。
```

**先看它能否把一件事讲完整。** 谁接单、谁送餐、谁收款？你应该能沿着同一笔订单看清四方怎样配合。AI 也可能主动指出，顾客用了券，商家未必就少收了 5 元。具体还要看谁承担优惠。

**再换一个条件。** 你可以随时打断，试试下面这句。

> 只看这 5 元优惠。假设原来由平台全额承担，现在改成平台出 3 元、商家出 2 元。其他条件不变，谁多承担了多少钱？顾客要多付吗？

看看 AI 能否沿用原订单，解释商家承担的优惠增加了 2 元、平台少承担了 2 元，而顾客享受的优惠没变。配送费、佣金等条件没有给出，商家最终到账金额还不能确定。

**最后，试着把发现变成一个设计问题。**

> 商家总问我“为什么每单到账的钱不一样”。我们一起想一个让商家看懂结算的办法。先讨论，不写代码。

这时你可以决定要不要继续[产品共创](collaboration.md)，也可以停在这里，不留下项目记录。

### 如何确认用上了 EvoSpec

上面的练习帮助你判断回答有没有用。工具的技能列表能告诉你有哪些能力可选。要确认这次实际读到了哪些 Skill，请查看工具提供的调用记录或加载信息。工具不提供这些记录时，仅凭回答风格和 AI 自述无法确认。

新会话里找不到专业探索时，可先明确说“用 evospec-business 解释这笔订单”，再核对[安装位置、当前项目和工具可见范围](management.md#确认宿主看到了什么)。在已启用项目中，平时直接提问即可。项目外也可以点名 EvoSpec 或某一项 Skill，前提是当前工具能找到它。

## 换成你自己的问题

| 你手上有什么 | 试着这样说 |
| --- | --- |
| 一份行业资料 | 用 evospec-domain 解释这里最容易混淆的两个术语，举个能分清它们的例子。 |
| 一个刚接手的项目 | 选一笔典型订单，先讲清谁为谁提供什么服务，再带我看系统怎么支持它。只读。 |
| 一个产品想法 | 我想给小店做个对账工具。我们先聊一次账对不上的经历，暂时不写代码。 |
| 上次留下的工作 | 继续上次的需求。先核实这期间发生了什么变化，哪些决定需要重看。 |

找不到切入点时，可以先试[八项专业探索](exploration.md)中的一个问题。想用同一批材料比较不同回答，可以试[支付成功率调查](payment.md)。

## 其他安装方式

<details>
<summary><strong>只装部分能力，或从旧版升级</strong></summary>

只想试两项，可以在安装请求中说明“只为当前项目安装领域认知和指标探索，暂时不启用项目引导”。想先试一个，再尝试组合，可以[建一个隔离试用目录](exploration.md#建一个隔离试用目录)。

从 0.1.0 升级会保留原五项。若要体验上面的外卖案例，可以按需增装业务全景探索，或选择全部专业探索。[查看升级与增装方法](management.md#020-按需接入)。

</details>

<details>
<summary><strong>只在当前项目安装，或同时接入多个工具</strong></summary>

### 仅在当前项目中安装

适合独立部署或团队共享。

```text
请按以下指南从官方发布页获取并核验 EvoSpec，仅在当前项目中安装并启用，不修改个人配置。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

### 同时使用多个 AI 编程工具

```text
请按以下指南使用官方发布程序为 Codex、Claude Code 和 Cursor 安装 EvoSpec，
在当前项目中启用，允许按需配置用户级 PATH。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

</details>

## 手动安装

<details>
<summary><strong>下载单文件程序，或从源码构建</strong></summary>

从[发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)下载对应程序和 `SHA256SUMS`，按[安装指南](management.md#获取和核对)核验。在目标项目中用程序完整路径打开交互菜单。

也可从源码构建。以下示例适用于 macOS 和 Linux，需要 Git 和 Go 1.26 或更新的兼容版本。

```sh
git clone --branch v0.2.0 --depth 1 https://github.com/kangapp/EvoSpec.git
cd EvoSpec
go build -mod=readonly -trimpath -buildvcs=false -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

用构建出的程序完整路径在目标项目中运行，按交互菜单选择操作。Windows 可将输出文件改为 `./dist/evospec.exe`。CLI 已内嵌五个核心 Skill、八个专业探索 Skill、共享规范和项目引导。

</details>

[给安装助手的说明](../INSTALL.md) · [接入与检查](management.md#接入一个项目) · [长期安装与更新](management.md#长期安装path-与更新) · [停用与卸载](management.md#停用卸载和恢复)
