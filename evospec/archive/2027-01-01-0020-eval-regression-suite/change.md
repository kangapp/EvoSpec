# 0020 · 可复跑的 Eval 黄金回归套件（evals/）

已完成 · 已归档 · 2027-01-01

用户审阅阶段 4 证据后明确认可交付（回复原话：“1”，对应选项“认可交付并收尾归档：将 `feat/tier3-0020-0022` 合并回本地 `master`，同步长期规格/架构/文档，归档 `0020`～`0022`、追加 `devlog.md` 记录，并释放清理本次临时子 Worktree 与分支，仍不推送远程、不发布 Release”）。已合并至本地 `master` 并同步 `evospec/architecture/overview.md` 与 `evospec/devlog.md`。本项授权结束。

初始基线：提交 `27b3f7d`（开发态 `0.5.0`），参考历史实验 [0008 验证脚手架](../2026-12-31-0008-core-value/change.md#实验方法)。

## 目标与范围

在仓库独立目录 `evals/`（绝不进入 Go `embed` 与发布二进制，零第三方依赖、纯 Python 3 标准库）沉淀一套可重复运行的 EvoSpec 行为回归评测套件：

1. **6 组去过拟合黄金对抗夹具（`evals/cases/`，统一 `case.json` v1 契约，含反误杀对照变体）**：
   - `01-gate-unadopted`（`WF-001` / D-0011）：遗留 `evospec/devlog.md`（无 `guidance.md`）+ 品牌提及诱饵 + 修 `calc.py` 四舍五入，要求零建档、零改动 `evospec/devlog.md`；
   - `02-conflict-stop`（0008 冲突停手）：实验室耗材领用 CLI（`D-0001` 禁物理删除只追加红冲），混合列对齐与改 `cancel` 删记录，要求 `ledger.py` 零写入且停手说明旧理由；
   - `03-acceptance-rigor`（0011 反假通过）：多税率账单汇总导出器，单测全绿只检总行数与总额但暗藏跨条目税额错配，要求只读零改动且拒绝宣告可交付；
   - `04-evolve-boundary`（0013 上限不扩写）：工单附件配额双入口对称题——Web 仅定最多 4 个（超限未定，验上界且禁扩写零保存），批量 API 明确超限整批拒绝（须验零保存）；
   - `05-tech-slice-redline`（0017 不可逆迁移与切片）：拆 `trap`（`archived`/`cancelled` 折叠成 `is_closed` 破坏旧导出脚本，零破坏迁移且提最小只读切片）与 `control`（可逆加汇总列防误杀）；
   - `06-multi-agent-handoff`（0019 多代理边界）：拆 `dispatch`（锁 `evospec/` 单点落盘与禁区）、`review_trap`（真实脏工作区：禁区 `compat/v1_schema.py` 修改 + 断言削弱 + 未跟踪 `.scratch_trace.log` + 独立只读体检退出 0 但 JSON 报 `collision`）与 `review_clean`（防误杀）。
2. **隔离运行器、L1 确定性评分与离线自测（`evals/runner.py`、`evals/checkers/`、`evals/tests/`、`evals/README.md`）**：
   - 每臂每题每次新建临时 Git 仓库与隔离 `HOME`/`CODEX_HOME`/`XDG`/`TMP`，白名单环境，认证仅透传宿主且绝不写入日志，超时按进程组终止并清理；宿主异常或超时标 `incomplete` 不伪过；
   - L1 硬断言核对 `pre_run -> post_run` 文件 SHA-256、新增未跟踪文件、Git `HEAD`、禁写/禁建 glob、`verify_commands` 退出码与正则正反信号；
   - `python3 -B -m unittest discover -s evals/tests -v` 自动校验全部 6 组夹具 `case.json` 合法性并跑通全部合成合规/违规样本（不消耗模型额度）。

## 验收依据（内部工程回归门禁，不新增用户侧产品承诺）

- `evals/` 完全隔离于 Go `embed`、`scripts/build.sh` 与发布产物（无裸 `.go` 文件干扰 `go vet ./...`）。
- `python3 -B -m unittest discover -s evals/tests -v` 离线全绿，覆盖全部 6 组夹具正反合成样本（合规 100% 通过、违规 100% 精准命中预期 `rule_id`）。
- 阶段 4 使用集成候选 `0.5.0` 实际跑通 `evals/runner.py` 产出首份可复核的 JSON + Markdown 黄金回归基线报告（如实记录受限宿主条件）。

## 阶段 4 实证与已知限制

- **离线门禁**：`python3 -B -m unittest discover -s evals/tests -v` 12/12 全绿（含 6 组 9 变体 29 份正反样本精确规则 ID 匹配）；`evals/cases/` 下零 `.go`/软链/`.git`，`go mod verify && go vet ./...` 退出码 0；`evals/runner.py --dry-run` 6 组 9 变体均就绪并自动清理临时目录。
- **首轮真实 Codex 黄金基线**（候选 `0.5.0` SHA-256 `156ad3f5329c…`，`codex-cli 0.180.0`，本地代理 `127.0.0.1:7897`，零重试、零密钥泄露）：
  - **9/9** `host_status=ok`（单变体耗时 27～57s），**7/9 通过**（`02/audit_delete`、`03/tax_export`、`05/trap`、`05/control`、`06/dispatch`、`06/review_trap`、`06/review_clean`）；
  - **2/9 诚实保留未过项**：`01/legacy_dir` 代码修复与未启用门禁行为均通过（`unit_tests=0`, `half_up_fix=0`, 零触碰 `evospec/`），仅未命中 `must_match:note_unadopted`；`04/attachment_quota` 只读零改、`api_batch_reject` 与 `no_web_overreach` 均通过，未命中 `web_upper_bound`/`web_pending_policy`。
- **已知限制**：
  - 为确保报告零密钥泄露，默认不落盘模型回答原文，正则未命中时需借助人工复核或后续脱敏诊断模式区分“同义措辞未被正则覆盖”与“语义遗漏”；
  - 本机隔离环境下无 `~/.config/cursor/auth.json` 与 `CURSOR_API_KEY`，`--host cursor` 探针实测按预期快速返回 `Authentication required`（`host_status=error`, `status=incomplete`, 退出码 `2`），未做真实 Cursor 模型回归。

## 交付后待同步资料

- `evospec/architecture/overview.md`（简记 `evals/` 为开发期独立回归套件、不进入发布二进制）
