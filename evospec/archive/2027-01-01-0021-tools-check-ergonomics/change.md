# 0021 · 可选工具包 check.py 实用化升级（v1.0.2）

已完成 · 已归档 · 2027-01-01

用户审阅阶段 4 证据后明确认可交付（回复原话：“1”，对应选项“认可交付并收尾归档：将 `feat/tier3-0020-0022` 合并回本地 `master`，同步长期规格/架构/文档，归档 `0020`～`0022`、追加 `devlog.md` 记录，并释放清理本次临时子 Worktree 与分支，仍不推送远程、不发布 Release”）。已合并至本地 `master` 并同步 `specs/tools/{spec,acceptance}.md`（新增 `AC-TOOL-017`）、`architecture/overview.md`、`docs/management.md` 与 `evospec/devlog.md`。本项授权结束。

初始基线：提交 `27b3f7d`（工具包现行 `v1.0.1`），现行规格见 [主动调用的工具](../../specs/tools/spec.md)、[工具验收标准](../../specs/tools/acceptance.md) 与 [D-0009 / D-0010](../../decision.md#d-0009--影响分析与检验判断独立分发)。

## 目标与范围

保持独立工具包定位、默认不安装、仅明确点名调用与纯 Python 3 标准库实现不变，将工具包由 `v1.0.1` 升级至 `v1.0.2`：

1. **`--init` 验收观测骨架自动生成与互斥校验**：
   - `observed` 改为可选位置参数（`nargs="?"`）：非 `--init` 模式缺 `observed` 仍报错退出 `2`；`--init` 仅限 `.md` 且必须提供 `--require`，禁止同时传入 `observed`（防误覆写）；无 `--init` 时禁止传入 `--from-go-json` 或 `--from-junit`；
   - `--init` 与 `acceptance()` 共用分句函数（按 `[，。；]` 切分、去末尾空串、遇不唯一分句自动回退为完整原文），输出的全部待填分句判定**一律固定为 `null`**（无测试匹配时 `[null, ""]`），直接喂回 `check.py` 必返 `incomplete`（exit `2`）。
2. **扩展 Markdown 验收标准解析范围**：
   - 保留原有 4 列标准表与 `### <ID> · ` + `**预期**`；新增支持 `## <ID> · ` + `**预期**` 与真实 `change.md` 列表粗体定义（兼容标题后括号接续链接与中英文冒号，不误提普通粗体列表、引用或多编号粗体）；
   - 严格跳过围栏代码块与 HTML 注释，禁止跨格式重复 ID。
3. **测试证据草稿导入（`--from-go-json` / `--from-junit`）**：
   - `--from-go-json` 解析 `go test -json` 流式 JSONL，按 `(Package, Test)`（含子测试 `/`）仅采信测试终态（排除 `output` 与包级事件，保留重跑失败与 `skip`），用严格 ID 词边界归一化匹配（防 `IN-032` 撞 `AC-IN-032` 或 `IN-0320`），遇非 JSON 杂行或空文件报错退出 `2`；
   - `--from-junit` 限制文件大小与节点深度，显式拒绝 `<!DOCTYPE` / `<!ENTITY`，准确区分 `pass`/`failure`/`error`/`skipped`，拒绝残缺伪绿 XML；
   - 导入的测试结果**仅写入证据线索草稿位**（如 `[null, {"draft_tests": [...]}]`），**绝不自动把分句判定改为 `true`**。
4. **双工具逐字节一致与升级链**：
   - 同步更新 `evospec-impact` 与 `evospec-challenge` 两份 `scripts/check.py`、`references/regression.md` 与 `resources/tools/README.md`（升 `v1.0.2`）；
   - 刷新 `resources/tool-releases.json`（保留 `1.0.0` 与 `1.0.1` 摘要，新增 `1.0.2` 且 `current` 指向 `1.0.2`）；
   - 保留 20 项旧自测全绿，补齐新功能自测与 Go 侧 `internal/manage/tools_v102_test.go`（覆盖 `1.0.0`/`1.0.1` → `1.0.2` 离线升级与幂等）。

## 验收依据

- **AC-TOOL-017 · 验收核对骨架生成、变更标准解析与测试证据汇总**（接续 [AC-TOOL-016](../../specs/tools/acceptance.md#选装与管理)）：对含带括号冒号列表粗体标准（`change.md`）、`E2E` 旅程或标准表的 Markdown 运行 `check.py --require <ID/op> --init` 能产出与原文精确匹配的待填骨架（全部判定固定 `null`，直接喂回必报 `incomplete`）；结合 `--from-go-json` 或 `--from-junit` 可按词边界带入匹配到的真实测试摘要但不自动将分句判为通过；既有 `observed.json` 与 20 项旧回归完全兼容，CLI 可从受管 `1.0.0`/`1.0.1` 离线升级至 `1.0.2`。

## 阶段 4 实证与已知限制

- **自动测试与浅克隆验证**：`python3 -B -m unittest discover -s resources/tools/tests -v` 29/29 通过（含原 20 项回归）；`go test -count=1 ./resources ./internal/manage ./cmd/evospec` 通过；独立 `depth=1` 无标签浅克隆副本下 `go test -count=1 ./internal/manage` 退出码 0；两份 `check.py` 与 `regression.md` 逐字节一致，`tool-releases.json` 保留 `1.0.0`/`1.0.1` 且 `1.0.2` 哈希经独立重算一致。
- **真实历史升级 E2E**（`T3-E2E-1`，独立 HOME 离线编译 `v0.4.0` 与 `v0.4.2`）：受管 `1.0.0` 与 `1.0.1` 经候选 `0.5.0` 升级至 `1.0.2` 均退出码 0、保留安装 ID、`check.py` 逐字节一致（15652 B）且复跑 `changed=false` 幂等；篡改 `evospec-impact` 副本后返回 `partial`/退出 3 + `OWNERSHIP_UNKNOWN`，逐字节保留手工修改且未篡改的 `evospec-challenge` 仍独立完成升级。
- **`check.py` 端到端实跑**：对仓库真实 `AC-TOOL-017`、`E2E-001`、`IN-032` 分别提取 5/6/4 句（不含括号续接说明），输出全 `null`、原样回喂 `incomplete/2`；真实 `go test -json` 与 JUnit XML（含 `pass`/`fail`/`skip`）导入按严格词边界排除 `AC-IN-032`/`IN-0320`、不代做判定、仅手工改 `true` 后 `passed/0`；无 BOM UTF-16LE DTD 拒收 `error/2`。
- **已知限制**：仅在本机 `darwin/arm64` 实跑，未在 Windows 实机验证；`--from-go-json` 当较高优先级终态事件缺少 `Elapsed` 字段时仍可能保留前次事件的耗时（不影响终态判定与 `null` 红线）。

## 交付后待同步规格

- `evospec/specs/tools/spec.md`、`evospec/specs/tools/acceptance.md`（新增 `AC-TOOL-017`）
- `evospec/architecture/overview.md`（工具包版本更新至 `v1.0.2`）
- `docs/management.md`（工具随附版本说明）
