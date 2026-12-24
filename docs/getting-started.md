# 第一次使用 EvoSpec

[返回首页](../README.md) · [安装与管理](management.md)

想先看看探索的过程，可以直接[离线体验支付案例](payment.md#在浏览器里试算)，无需安装。准备和 AI 一起做事时，再选一个你愿意试用的项目。

## 安装到哪里

在 Codex 桌面应用或 CLI、Claude Code CLI、Cursor 编辑器的 Agent 中打开项目，选一种符合你意图的说法发给 AI。以下示例对应 [EvoSpec 0.2.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)，请先了解[程序核验和平台限制](management.md#获取和核对)。本版未提供发布者签名。

### 个人安装，在当前项目启用

适合在不同项目间复用。安装后只在这次指定的项目中启用引导。

```text
请按以下指南从官方发布页获取并核验 EvoSpec，完成安装，启用当前项目，允许按需配置用户级 PATH。
https://github.com/kangapp/EvoSpec/blob/master/INSTALL.md
```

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

新装默认提供全部十三项 Skill。升级保留原选择。只想用某几项时可以说“只为当前项目安装领域认知和指标探索，暂时不启用项目引导”。[了解按需选择和增装](management.md#020-按需接入)。

## 开一次新会话

安装后请 AI 检查当前宿主能否发现所选 Skill、当前项目是否启用。新会话里，在已启用的项目直接说明目标即可。没有启用引导时，可以明确说“用 EvoSpec 帮我……”或点名已安装且宿主可见的某一项。

| 你手上有什么 | 试着这样说 |
| --- | --- |
| 一份行业资料 | 用 evospec-domain 解释这里最容易混淆的两个术语，举个能分清它们的例子。 |
| 一个刚接手的项目 | 选一笔典型订单，先讲清谁为谁提供什么服务，再带我看系统怎么支持它。只读。 |
| 一个产品想法 | 我想给小店做个对账工具。我们先聊一次账对不上的经历，暂时不写代码。 |
| 上次留下的工作 | 继续上次的需求。先核实这期间发生了什么变化，哪些决定需要重看。 |

回答太宽时，可以打断说“先只看这一笔”。想放手让 AI 查时，可以说“在这些材料里查到足以判断再总结，缺什么证据也告诉我”。仅讨论时，AI 默认在对话中回答。

如果新会话里找不到某一项，先核对[宿主实际读到了什么](management.md#确认宿主看到了什么)。想在独立环境中练习，可[从只安装一个 Skill 开始](exploration.md#建一个隔离试用目录)。

## 手动安装

从[发布页](https://github.com/kangapp/EvoSpec/releases/tag/v0.2.0)下载对应程序和 `SHA256SUMS`，按[安装指南](management.md#获取和核对)核验。在目标项目中用程序完整路径打开交互菜单。

也可从源码构建。以下示例适用于 macOS 和 Linux，需要 Git 和 Go 1.26 或更新的兼容版本。

```sh
git clone --branch v0.2.0 --depth 1 https://github.com/kangapp/EvoSpec.git
cd EvoSpec
go build -mod=readonly -trimpath -buildvcs=false -o ./dist/evospec ./cmd/evospec
./dist/evospec --version
```

用构建出的程序完整路径在目标项目中运行，按交互菜单选择操作。Windows 可将输出文件改为 `./dist/evospec.exe`。CLI 已内嵌五个核心 Skill、八个专业探索 Skill、共享规范和项目引导。

[给安装助手的说明](../INSTALL.md) · [接入与检查](management.md#接入一个项目) · [长期安装与更新](management.md#长期安装path-与更新) · [停用与卸载](management.md#停用卸载和恢复)
