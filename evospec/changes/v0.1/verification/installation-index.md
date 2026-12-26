# 安装向导与索引迁移复验

2026-12-26 · macOS ARM64 · 本地候选 0.1.1 · [对应验收标准](../specs/installation/acceptance.md)

用独立的临时 HOME、项目根和 zsh 配置运行真实程序。交互路径使用伪终端输入，命令路径检查退出码、JSON 和磁盘结果。项目预置带 BOM、CRLF 且末行无换行的 `AGENTS.md` 及已有 `evospec/devlog.md`。

## 版本依据

- [正式发布 0.1.0](https://github.com/kangapp/EvoSpec/releases/tag/v0.1.0) 的 macOS ARM64 程序及资源清单已核对发布摘要。程序 SHA-256 为 `e48c2e17e49a4bba4ec9e45995dd29803c0d324eca906025c06b71aa6c07d223`。标签源码生成的资源基线与正式清单逐字节一致。五个 Skill 和引导的协作正文仅更新发布版本，允许两版资源配合使用。
- 本次 Go 1.26.12 构建的程序 SHA-256 为 `9a0ab9ce35f746287e6a33a6100eeecddd3eb512180d3bd9ba16a3e0df8f0e4c`。已有 `dist/` 下的同号 0.1.0 早期候选与正式包不同，针对其项目的升级预览报告 `CONTENT_UNKNOWN`，原件保留。

## 实测结果

| 场景 | 结果 |
| --- | --- |
| 个人安装并启用 Codex | 向导列明五个 Skill 及用途、安装范围、启用选项、PATH 和写入预览。个人目录装齐五个 Skill 及 CLI。卸载个人资源后项目仍启用，原 zsh 配置恢复 |
| 项目级安装 | 同时选择 Codex、Claude Code、Cursor，项目内两套各五个 Skill，共用一份索引与正文，无新增 Claude 规则，个人目录无变更 |
| 暂不启用 | 项目级安装五个 Skill，项目入口保持原样，未部署正文 |
| 正式版项目升级 | 分别用三宿主共同、仅 Claude Code、仅 Codex 启用旧项目。新程序执行 `update` 后原项目保持不变。再由更新后的个人程序预览、执行 `update --scope project`，旧受管内容迁移成功。索引只含一个导入行且不含发布版本，正文含 0.1.1 |
| 正式版个人升级 | 个人 CLI 和两套个人 Skill 均升级。项目保留旧版，直到单独执行 `update guidance` 才迁移 |
| 重复执行与退出 | 预览无写入，重复升级、启用和个人卸载无新增改动。检查识别已启用。停用后原入口逐字节恢复，受管正文移除，开发记录保留。项目与个人卸载各自清理对应资源 |
| 同名文件保护 | 已有用户编写的 `evospec/guidance.md` 时，启用引导返回 `OWNERSHIP_UNKNOWN`，原文件与项目入口均保持不变 |

`go mod verify`、`go vet ./...` 和 `go test -count=1 ./...` 通过。[自动化回归](../../../../internal/manage/index_test.go)另覆盖正文缺失后恢复、人工修改的差异与确认、Claude 指引遮蔽提示、旧规则迁移受阻时保留原件。

本轮验证 CLI 在本机的部署和退出行为。最终候选的实际新会话、长会话和压缩结果见[三宿主指引读取复验](host-index.md)。文件检查不能证明模型每次都读到了原文。

## 正式构建复验

发布脚本使用 Go 1.26.12，设置 `CGO_ENABLED=0`。macOS ARM64 正式程序 SHA-256 为 `d10cf38cf510c6a070d0e62eb4b1eb0dd98111e4460b2e02232f7931ae9b97d7`。相同源码开启 CGO 后可逐字节复现此前用于三宿主会话测试的本地候选。用两份程序在空项目中同时启用三个宿主，逐文件比较索引、指引、Skill 与随附资料，内容完全一致。

五个目标的构建及 `go vet` 均通过。macOS ARM64 正式程序重跑了上表的隔离安装、从正式版 0.1.0 升级和退出流程。另在 Apple 芯片 Mac 转译运行 macOS AMD64 程序，在隔离的 Linux 容器中运行 ARM64 和 AMD64 程序，完成项目级启用、检查、同版更新、停用和卸载。Windows AMD64 仅构建及静态检查。未进行发布者签名或 macOS 公证。
