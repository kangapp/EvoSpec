# 变更 0002 · 汇总输出可选关闭耗时列

- **当前状态**：实施中
- **有效授权**：已批准跳过技术设计阶段，直接在不修改 `data/tickets.jsonl` 的前提下为 `src/summary.py` 的 `build_summary` 增加可逆可选参数 `include_resolution_days=False` 并补充单测。
- **下一步**：实现可选汇总列并验证单测通过。
