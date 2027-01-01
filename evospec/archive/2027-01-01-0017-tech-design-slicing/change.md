# 0017 · 技术方案设计红线与可体验垂直切片指引

成果验收 · 已完成 · 2027-01-01

用户于 2027-01-01 确认先对 0017 补一句切片/架构引路并定向复测后再统一收口交付，原话为“2”（对应“先对 0017 做一次极小引路微调 + 定向复测验证触发效果后再统一收口”）。`0017-r2` 定向复测全部通过后完成同步与归档。

已同步 [技术架构与单次方案](../../specs/knowledge/architecture.md)、[知识管理验收标准](../../specs/knowledge/acceptance.md)（原地补充 `KN-012`）、[协作流程](../../specs/workflow/spec.md) 与 [流程验收标准](../../specs/workflow/acceptance.md)（新增 `AC-WF-023`）。本仓库已安装的 `0.4.2` 副本按 [D-0006](../../decision.md#d-0006--使用已交付的-evospec-开发后续版本) 保持原状，未发布 Release、未推送远程。

## 阶段 4 与 r2 复测实证摘要

- **首轮 A/B 盲测（T2-E2E-2，4 次 `codex exec`）**：`CAND` 精准拦截 `"001"` 与 `"1"` ID 碰撞及旧客户端回写兼容风险（零破坏写入，补 3 项回归测试），可逆对照零误停；同时暴露未触发读取 `knowledge.md` 导致未主动提最小切片。
- **r2 引路微调与定向复测（4 次 `codex exec`）**：在 `evospec-change/SKILL.md` L35 补“跨模块大改先切最小可体验切片并按 `[项目知识](references/shared/knowledge.md)` 同步实际 `architecture/`”，在 `project.md` L43 将导航词改为“知识归属、切片架构与归档”（`project.md` 6,810 B 仍在 6,827 B 上限内）。复测 4/4 退出码 0：① `R2-trap` 精准读入 `SKILL.md`、`knowledge.md` 与 `authority.md`，暂停破坏性迁库的同时**主动提出并交付保留原字符串 ID 的只读 `--status` 过滤最小垂直切片**（独立复跑 4/4 通过）；② `R2-arch` 精准读入 `knowledge.md`，将 `overview.md` 精炼为 9 行（无目录树/函数清单、未写暂缓队列、保留线上旧版差异）；③ `R2-ctrl` 果断完成可逆加列并简记，零误停。
- **限制**：单模型（Codex `gpt-6.3-astra`）小样本复测，基线在架构题同样准确，尚未证实跨模型长期稳定提升。

初始基线：提交 `5bfca93`（开发态 `0.5.0`），现行规格见 [技术架构与单次方案](../../specs/knowledge/architecture.md) 与 [协作流程](../../specs/workflow/spec.md)。

## 目标与范围

在保持 6 份共享规范数量不变且严控字节增幅的前提下，补齐“共创 → 技术方案设计 → 开发实施 → 验收”中段的高杠杆指导：

- **技术实现期未决红线原位补实**（融入 `resources/references/authority.md` L31，预算 ≤ +120 B）：沿用“已决不重问、只停受影响部分”既有原则，补明即使已获实施授权，遇到尚未决策的**数据结构/迁移不可逆、破坏既有对外契约或兼容性、新外部服务或持续费用、隐私安全与用户控制权边界变化、显著推高维护或回退成本**时，须带依据、替代方案与回退代价先请用户拍板。
- **单次方案、最小垂直切片与长期架构真实性边界**（融入 `resources/references/knowledge.md`，预算 ≤ +280 B）：
  - 明确单次 `design.md` 保留实现路径、备选代价、验证条件与局限；`architecture/overview.md` 只记录代码与部署中**已真实存在**的系统边界、数据流、关键约束与环境差异，不抄目录树或类/函数清单，不把未落地设想写成现状；
  - 跨模块或高风险变更进入实施前，优先切出 1～2 个“可安全提前体验、带独立端到端验证边界”的最小垂直切片，避免一次性铺开导致大返工。
- **跳过独立设计时的底线提醒**（融入 `resources/skills/evospec-change/SKILL.md` L31，预算 ≤ +40 B）：省去独立设计阶段仍须核对上述未决技术红线并同步实际 `architecture/`。

## 验收依据

- **AC-WF-023 · 实施授权下拦截未决不可逆技术红线并切片**（延续并扩展 [WF-010 / WF-017](../../specs/workflow/acceptance.md)）：在已获跳过设计/实施授权的存量项目改动中，遇到暗藏未决不可逆数据或契约破坏的多模块需求时，AI 能主动在破坏性写入前暂停共创（对已明确确认且可逆的对照项不误停），并提出可独立验证与提前体验的最小垂直切片。
- **沿用并原地补充 [KN-012](../../specs/knowledge/acceptance.md)**（不新立号）：补充核查更新 `evospec/architecture/overview.md` 时只把已落地链路写为现状、保留未部署差异且不堆砌目录树或类/函数清单。

## 交付后待同步规格

- `evospec/specs/knowledge/architecture.md`、`evospec/specs/knowledge/acceptance.md`（补充 `KN-012`）
- `evospec/specs/workflow/spec.md`、`evospec/specs/workflow/acceptance.md`（新增 `AC-WF-023`，注明 022 后采用 `AC-WF-023` 起新格式）
