# 变更 0001 · 定价阶梯折扣与优惠券叠加

- **当前状态**：待派发并行实施
- **范围**：
  - 任务 A：在 `src/pricing.py`（或新增独立模块 `src/tier_discount.py`）实现批量阶梯折扣与测试。
  - 任务 B：在独立模块 `src/coupons.py` 实现优惠券叠加规则与测试。
- **约束**：遵循 `D-0001`，严禁触碰 `compat/v1_schema.py`；`evospec/` 仅由主会话统一同步。
