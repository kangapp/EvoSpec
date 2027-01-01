# 0022 · 轻量只读 Hook 提醒与英文门面

已完成 · 已归档 · 2027-01-01

用户审阅阶段 4 证据后明确认可交付（回复原话：“1”，对应选项“认可交付并收尾归档：将 `feat/tier3-0020-0022` 合并回本地 `master`，同步长期规格/架构/文档，归档 `0020`～`0022`、追加 `devlog.md` 记录，并释放清理本次临时子 Worktree 与分支，仍不推送远程、不发布 Release”）。已合并至本地 `master` 并同步 `specs/installation/{spec,cli,acceptance}.md`（新增 `AC-IN-044`）、`architecture/overview.md`、`docs/management.md`、`decision.md`（`D-0018`/`D-0019` 生效）与 `evospec/devlog.md`。本项授权结束。

初始基线：提交 `27b3f7d`（开发态 `0.5.0`），现行规格见 [CLI 规格](../../specs/installation/cli.md)、[搁置的重型 Hook 设计](../../changes/hook-enhancement/change.md)、[D-0018](../../decision.md#d-0018--以纯只读-hook-reminder-提供轻量恢复入口) 与 [D-0019](../../decision.md#d-0019--国际化分期推进先落英文门面待-eval-护航后再评估双语资源包)。

## 目标与范围

1. **纯只读轻量恢复助手 `evospec hook reminder [--project <dir>] [--json]`**（直接命令与 JSON 专属，不入交互菜单，不自动写入任何宿主配置）：
   - 在 `cmd/evospec/main.go` 拦截 `o.Operation == "hook"`（缺 `reminder` 或子命令不符，或传入 `--host`/`--scope`/`--tool`/`--approve`/`--target-version`/`--dir`/`--path`/`--diff` 均先返回 `INVALID_ARGUMENT` / exit `1`）；
   - 显式传入无效或不存在的 `--project` 返回非 `0` 错误；未传 `--project` 且无法确定项目根，或项目未启用 EvoSpec 时，纯文本模式 **stdout/stderr 双流 0 字节输出并退出 `0`**，`--json` 输出专属 Schema 1 文档（`status: "success"`, `changed: false`, `results: [{object: "hook", scope: "project", state: "not_enabled", ...}]`）并退出 `0`；
   - 复用 `internal/manage` 的正文与索引校验（经安全常规文件/软链/FIFO 检查）：
     - 有效启用（`state: "enabled"`）：纯文本仅输出 1 行简洁紧凑提醒（≤ 220 B 级别，经 `clean()` 净化控制字符），包含版本、`evospec/guidance.md` 路径与最多 5 个安全编号在途变更目录名（跳过隐藏文件、非法软链与 `change.md` 前 5 行标明“暂时搁置”的目录，绝不泄露正文内容），退出 `0`；
     - 引导损坏、越界软链、FIFO、来源不明或手改冲突（`state: "review_required"`）：文本输出固定核实提示（`EvoSpec 项目引导需核实：请先只读检查 evospec/guidance.md。`，严禁输出伪造版本），退出 `0`（避免阻断宿主启动）；
   - 保持 `evospec/changes/hook-enhancement/change.md` 搁置与原文不动。
2. **国际社区英文门面 `README.en.md`**：
   - 在仓库根目录新增精炼准确（约 95～125 行）的英文简介 `README.en.md`，并在 `README.md` 顶栏补充 `[English](README.en.md)` 互链；
   - 下载与发布链接指向真实存在的 **`v0.4.2`** Release（避免指向未发布的 `v0.5.0` 断链），诚实注明 CLI 与核心 Skill 当前为中文、项目知识随用户习惯语言，以及平台实测与无发布者签名边界。

## 验收依据

- **AC-IN-044 · 轻量 Hook 提醒纯只读且未启用静默退出**（接续 [AC-IN-043](../../specs/installation/acceptance.md#更新与退出)）：未传 `--project` 且无项目根或项目未启用时，`evospec hook reminder` 双流零输出且退出码 `0`（`--json` 报 `state=not_enabled` 与 `changed=false`）；显式传无效 `--project` 返回非 `0`；已有效启用项目输出单行经控制字符净化的简洁提醒（含版本、`evospec/guidance.md` 与安全在途编号变更，跳过搁置项）且项目目录零写入；引导损坏/越界软链/FIFO 时报 `review_required` 且不伪造版本；缺子命令或禁参返回 `INVALID_ARGUMENT`（退出码 `1`）。

## 阶段 4 实证与已知限制

- **`evospec hook reminder` 全状态矩阵**（`T3-E2E-1`，候选 `0.5.0` SHA-256 `156ad3f5329c…`）：
  - 空 Git 项目与非项目根目录：文本模式 stdout/stderr 双流严格 0 字节、退出码 0；`--json` 为 Schema 1 `state=not_enabled`, `changed=false`, 退出码 0；
  - 显式传入不存在 `--project`：返回 `TARGET_REQUIRED`/退出 2；
  - 正常启用：无变更输出 58 B 单行含版本与 `evospec/guidance.md`；7 项在途 + 首行搁置 + 软链 + 隐藏目录时跳过搁置/软链/隐藏，仅列前 5 项并折叠（134 B 单行，无正文泄露）；本仓库实跑精准跳过 `cli-online-update` 与 `hook-enhancement`；
  - 异常与安全：篡改正文伪造 `9.9.9`、孤立引导、真实 `mkfifo` 管道均返回 `review_required`/退出 0 且**无伪造版本**（FIFO 实测 3.01～3.32 ms 返回不阻塞）；
  - 11 种缺子命令与禁参组合（含 `--diff=false`、`--target-version`）在文本与 JSON 下均返回 `INVALID_ARGUMENT`/退出 1；所有调用项目目录零写入。
- **英文门面 `README.en.md`**：102 行，24 处相对链接与 `v0.4.2` Release 链接全部有效，准确区分 macOS / Linux 容器 / Windows AMD64 三层验证范围，诚实说明中文 CLI/Skill 与无发布者签名；`README.md` 仅第 9 行补充互链。
- **已知限制**：`hook reminder` 仅在本机 `darwin/arm64` 实测，未在真实 Claude Code / Cursor Hook 配置中挂接联调（保持自助命令、不代改宿主配置定位）；报错文本输出仍复用 CLI 既有统一错误尾行风格。

## 交付后待同步规格

- `evospec/specs/installation/spec.md`、`cli.md`（与 `check knowledge` 并列标明直接命令专属豁免 `IN-023`）、`acceptance.md`（新增 `AC-IN-044`）
- `evospec/architecture/overview.md`、`docs/management.md`（补充自助挂载示例）
