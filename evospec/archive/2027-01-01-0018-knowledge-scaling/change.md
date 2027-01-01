# 0018 · 项目知识防膨胀与分卷体检联动

成果验收 · 已完成 · 2027-01-01

用户于 2027-01-01 确认 0017 r2 复测达标后统一交付收口 0017 / 0018 / 0019，原话为“2”。已完成全部规格、架构、决策与本仓库示范速查表同步及归档。

已同步 [项目知识目录全貌](../../specs/knowledge/spec.md)、[开发时间线与后续事项](../../specs/knowledge/records.md)、[重大决策与历史](../../specs/knowledge/decisions.md)、[安装验收标准](../../specs/installation/acceptance.md#更新与退出)（新增 `AC-IN-043`）、[实际架构](../../architecture/overview.md#一次操作如何落地) 与 [D-0016](../../decision.md#d-0016--项目知识可选分卷防膨胀并与只读体检联动)，并为本仓库 [decision.md](../../decision.md#现行生效索引) 顶部落地 17 条 3 列现行速查表。本仓库已安装的 `0.4.2` 副本保持原状，未发布 Release、未推送远程。

## 阶段 4 实证摘要（T2-E2E-1）

- **本仓库示范速查表自检**：`evospec check knowledge --json` 检查 107 份文件返回 `status=success / exit=0 / state=complete`，17/17 速查锚点有效零撞号（反向测试故意改坏 17 条精准报 17 条 `broken`）。
- **`AC-IN-043` 五场景对抗全绿**：① 年度/季度分卷与主文件覆盖归档零漏记；② 同前缀 `a-extra` 不掩盖 `a` 漏记，错层坏链双报 `broken` 与漏记；③ 跨文件 `D-0001` 与无主文件卷间 `D-0002` 均精确定位首次 `<relpath>:<line>` 报 `collision`，软链别名不自撞而独立拷贝报真撞号；④ 卷根普通文件、`devlog -> .` 环、越界软链、真实 `mkfifo` 耗时 **3.10～3.48 ms** 且各仅报 1 次 `unsafe`；⑤ 无分卷单文件老项目行为与旧 warning 措辞 100% 兼容。
- **历史直升零回归**：真实 `v0.1.2` 与 `v0.4.2` 离线编译一步直升新 `0.5.0` 候选后，58 个部署文件共 238,442 B 与全新安装逐字节一致，重复更新 `changed=false`。
- **限制**：实跑在 macOS ARM64 完成；Windows 路径待真机或 CI 补齐。

初始基线：提交 `5bfca93`（开发态 `0.5.0`），现行规格见 [开发时间线与后续事项](../../specs/knowledge/records.md)、[重大决策与历史](../../specs/knowledge/decisions.md) 与 [D-0016](../../decision.md#d-0016--项目知识可选分卷防膨胀并与只读体检联动)。

## 目标与范围

1. **知识防膨胀可选分卷约定（融入 `resources/references/knowledge.md` ≤ +240 B 与 `decisions.md` ≤ +280 B，`project.md` 保持 0 B 增量）**：
   - **`devlog` 按年/季度可选分卷**：默认单文件 `evospec/devlog.md`；当篇幅影响接续阅读时，经用户同意可将早期记录迁入 `evospec/devlog/<YYYY>.md` 或 `evospec/devlog/<YYYY>-q<1-4>.md`（小写），主文件开头留分卷索引与近期记录，迁移时修准入链、出链（`../archive/<dir>/change.md`）与旧锚点，不设硬性行数门槛。
   - **`decision.md` 现行速查索引与历史分卷**：决定增多且出现多条替代时，可在 `evospec/decision.md` 顶部维护紧凑的 3 列「现行生效索引」（仅编号链接、状态、替代指针，不复述正文、禁用 `### D-xxxx`）；已完全被替代且不再直接约束现行实现的早期决定可经同意迁入 `evospec/decisions/*.md`（仅一级分卷，沿用 `### D-xxxx` 三级标题），保留原号与双向关联且永不复用旧号。
2. **CLI 只读体检分卷联动（`internal/knowledge/check.go` 及单测）**：
   - 统一复用 `walk()` 已核验的安全普通文本，绝不另走 `safeDir` 绕过祖先环，也不对已标记 `unsafe` 的路径重复产出 finding；若 `evospec/devlog` 或 `evospec/decisions` 本身不是目录（如普通文件或非法软链），显式报 1 次 `unsafe`。
   - `checkDecisionIDs()`：主文件 `evospec/decision.md` 优先，随后扫描 `evospec/decisions/` 直属一级 `*.md`（按逻辑名排序、按物理路径去重防止 `decisions/alias.md -> ../decision.md` 自撞号，但保留同文件真重复与不同物理文件同内容真重复）；主文件缺失或异常时不提前返回、继续核对卷间撞号；跨文件重复报错带首次定义 `<firstRelPath>:<line>`，同文件重复保留原措辞。
   - `checkArchiveDevlog()`：无分卷目录或分卷目录无 `.md` 文件时保持单文件既有行为与 warning 措辞完全兼容；存在 `evospec/devlog/*.md` 分卷时，合并检查主文件与直属一级分卷中**相对于源文件可精确解析到目标归档目录或入口的链接**（规避前缀包含如 `a` 误命中 `a-extra` 与错层坏链），仅当主文件与全部分卷均未有效链接某归档目录时才报 `warning`。
3. **本仓库示范样板**：集成后由 Coordinator 为本仓库 `evospec/decision.md` 顶部补充紧凑 3 列「现行生效决策速查表」（不搬迁原条目），并用新版 `evospec check knowledge --json` 核验全部锚点零失效、零撞号。

## 验收依据

- **AC-IN-043 · 知识分卷体检跨文件撞号与归档覆盖**：在含 `evospec/devlog/2026.md`（或 `2026-q4.md`）与 `evospec/decisions/superseded.md` 的项目中运行 `evospec check knowledge --json`：① 归档仅通过有效相对链接（如 `../archive/<dir>/change.md`）记在分卷时零漏记警告，前缀相近目录（`a` 与 `a-extra`）不误判，主文件与全部分卷均未记时准确输出 `warning`；② `evospec/decision.md` 与 `evospec/decisions/*.md` 跨文件重复定义同一 `D-xxxx`（含主文件缺失时的卷间撞号）报 `state=collision` 并指出两处精确路径与行号，指向同一物理文件的软链别名不自撞号；③ 卷根为普通文件、分卷内存在越界软链、软链环（含 `devlog -> .`）或 FIFO 时不阻塞且仅报 1 次 `state=unsafe`；④ 未分卷单文件项目行为与文案与此前完全一致。

## 交付后待同步规格

- `evospec/specs/knowledge/spec.md`（目录全貌补充可选 `devlog/` 与 `decisions/`）、`records.md`、`decisions.md`
- `evospec/specs/installation/acceptance.md`（新增 `AC-IN-043`）
- `evospec/architecture/overview.md`（`internal/knowledge` 分卷核对说明）
- 本仓库 `evospec/decision.md` 顶部补充 3 列「现行生效决策速查表」
