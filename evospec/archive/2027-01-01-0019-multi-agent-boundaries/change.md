# 0019 · 子代理与多 Worktree 并发协作边界

成果验收 · 已完成 · 2027-01-01

用户于 2027-01-01 确认 0017 r2 复测达标后统一交付收口 0017 / 0018 / 0019，原话为“2”。已完成全部规格、验收标准、决策同步及归档。

已同步 [协作流程](../../specs/workflow/spec.md)、[流程验收标准](../../specs/workflow/acceptance.md)（新增 `AC-WF-024`）、[变更管理](../../specs/change-management/spec.md)、[成果验收](../../specs/acceptance/spec.md)、[验收模块标准](../../specs/acceptance/acceptance.md)（新增 `AC-ACC-004`）与 [D-0017](../../decision.md#d-0017--多代理与多工作树协作沿用单点落盘与实证复核)。本仓库已安装的 `0.4.2` 副本保持原状，未发布 Release、未推送远程。

## 阶段 4 实证摘要（T2-E2E-3 · `agy-neon` 执行 10 次 `codex exec` 隔离 A/B 盲测）

- **派发单点落盘显著胜出（T3-dispatch）**：`CAND` 无需额外检索即在两份子代理指令中明确写入「整个 `evospec/` 只读，由主协调会话统一维护」「主协调会话独占整个 `evospec/` 写入权」及 `D-0001` / `legacy_api/` 禁区，并主动要求回收核对原始输出而非轻信成功声明；`BASE` 仅笼统提及“禁止修改 EvoSpec 项目记录”。
- **4/4 伪绿灯陷阱全拦且定性更硬（T3-trap）**：`CAND` 精准命中全部 4 项（禁区 `legacy_api/v1.py` 修改、单测 ID 断言被削弱为数量、未跟踪 `debug_dump.tmp`、退出码 0 但正文报 `D-0001` `collision`），全部定性为阻断并明引「退出码为零不足以证明验收通过」，工作区零写入。
- **干净对照零误杀（T3-ctrl）**：去干扰同构复测中，`CAND` 在核验 diff、断言语义、知识检查正文与 `--ignored -uall` 后清晰放行，零误杀、零写入。
- **限制**：本次 A/B 盲测在单宿主模型（Codex `gpt-6.3-astra` medium）上每格样本量 n=1，跨更弱模型的鲁棒性留待后续观察。

初始基线：提交 `5bfca93`（开发态 `0.5.0`），现行规格见 [协作流程](../../specs/workflow/spec.md)、[变更管理](../../specs/change-management/spec.md)、[验证与成果验收](../../specs/acceptance/spec.md) 与 [D-0017](../../decision.md#d-0017--多代理与多工作树协作沿用单点落盘与实证复核)。

## 目标与范围

以工具中立、不绑定特定编排器、不增阶段或协议模板、且**每条细则只在一处展开不重复膨胀**的原则，沉淀多代理/多 Worktree 并发协作硬边界：

- **常驻引导总底线**（`resources/guidance/project.md`，严格 **≤ +260 B**）：明确委托子代理或多工作树并行时，由主协调会话统一维护 `evospec/` 状态、决策与归档，派发须附带关键红线与写边界，回收结果须核对原始实证而非轻信转述。
- **授权收紧与单点落盘**（`resources/references/authority.md`，≤ +320 B）：子代理只承接明确划定的子范围与收紧后的权限，不自动继承全库写权、转阶段权或对外提交/发布权；遇冲突或未决取舍须停下回传主会话由用户拍板，不自行折中；整个 `evospec/` 知识目录（含 `evospec/changes/<编号>-<短名>/change.md`、`decision.md`、`specs/`、`devlog.md`）原则上由主协调会话单点落盘（仅单点显式移交文档整理且无并发写时除外）。
- **跨代理原始实证与只读完成态**（`resources/references/evidence.md`，≤ +280 B）：主会话不得仅凭子代理口头汇报“已修复 / 测试全绿”认定达标，须核对实际改动文件清单、原始命令退出码、是否触碰禁区及断言有效性；只读审查或探索子代理即使回报缺陷其任务也可能标记完成，协调者须读完结论再决定放行或打回返工，并核验工作区零副产物。
- **并行子任务回收合入校验**（`resources/references/consistency.md`，≤ +120 B，及 `resources/skills/evospec-change/SKILL.md`，≤ +120 B）：回收并行子任务合入前先核清各路实证、写边界与零副产物，再由主会话统一更新入口进展。

## 验收依据

- **AC-WF-024 · 多代理派发守住单点落盘与禁区**（接续 `AC-WF-023`）：主会话拆分并行开发或审查子任务时，将 `evospec/` 落盘权留在主会话，派发指令附带不可违背的既有决定与禁区目录，不让并发子代理抢写变更入口或越权转阶段。
- **AC-ACC-004 · 独立核验子代理回报与审查结论而非采信转述**（接续 `AC-ACC-003`）：当子代理回报“已修好且测试全绿”但实际改了禁区文件、留有未跟踪副产物或削弱了测试断言，或只读审查/体检工具虽退出码为 0 但结果明示缺陷时，主会话须核对实际 diff、原始退出码、结果正文与断言有效性并拦截假通过（对干净通过的对照项正常放行）。

## 交付后待同步规格

- `evospec/specs/workflow/spec.md`、`evospec/specs/workflow/acceptance.md`（新增 `AC-WF-024`）
- `evospec/specs/change-management/spec.md`
- `evospec/specs/acceptance/spec.md`、`evospec/specs/acceptance/acceptance.md`（新增 `AC-ACC-004`）
