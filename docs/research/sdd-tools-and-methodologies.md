# SDD 工具清单

## 1. GitHub Spec Kit

- **概览**：GitHub 开源的规格驱动开发工具包，通过 CLI、模板和代理命令，为多种 AI 编码代理提供结构化开发流程。
- **设计思想**：以 Constitution 固定项目长期原则，按 Specify、Plan、Tasks、Implement、Converge 推进开发；让规格成为可评审、可版本化的交付依据，并在各阶段保留人工确认。
- **来源**：[官方仓库](https://github.com/github/spec-kit)｜[官方介绍](https://blog.github.com/ai-and-ml/generative-ai/spec-driven-development-with-ai-get-started-with-a-new-open-source-toolkit/)

## 2. OpenSpec

- **概览**：面向 AI 编码助手的轻量、跨工具规格框架，以变更为中心组织需求、设计、任务和长期规格。
- **设计思想**：先在编码前对齐 Proposal、Delta Specs、Design 和 Tasks，再执行变更；完成后归档变更并同步长期能力规格。强调流动、迭代、轻量和对存量项目的支持。
- **来源**：[官方仓库](https://github.com/Fission-AI/OpenSpec)｜[官方文档](https://openspec.dev/docs)

## 3. my-ai-infra

- **概览**：面向中文开发者的轻量 SDD 脚手架，提供 CLI、本地 Web 工作台、内置 Skill 和跨编码工具资产管理。
- **设计思想**：让规格贯穿需求、产品规格、技术方案、评审、编码和验收；按任务规模裁剪流程，通过方案评审与代码评审控制质量，以实际证据验收，并将长期偏好和有效经验沉淀为可复用资产。
- **来源**：[官方仓库](https://github.com/shanggqm/my-ai-infra)

## 4. oil-dev-skills

- **概览**：一组协同工作的开发流程 Agent Skills，覆盖代码探索、外部调研、计划、任务委托、代码审查、缺陷修复和仓库治理。
- **设计思想**：先理解现有代码和事实，再形成范围明确的计划与委托契约；通过独立审查、分级测试、合并门和确定性仓库检查约束执行，小改动则直接进入简化流程。
- **来源**：[官方仓库](https://github.com/oil-oil/oil-dev-skills)

## 5. Superpowers

- **概览**：建立在可组合 Agent Skills 之上的编码代理软件开发方法，支持 Claude Code、Codex、Cursor、Kimi Code 等多种宿主。
- **设计思想**：通过自动触发技能形成默认工程纪律：先澄清意图并确认设计，再编写详细计划，使用子代理或当前会话逐任务执行；实现中强制 RED-GREEN-REFACTOR，并通过规格符合性评审、代码质量评审和完成前验证提供证据。
- **来源**：[官方仓库](https://github.com/obra/superpowers)

## 6. pstack

- **概览**：Lauren Tan 开发的 AI 编码工作流插件，可安装到 Cursor 和 Claude Code，提供需求澄清、架构设计、任务委托和代码评审等 Skills。
- **设计思想**：由 `/poteto-mode` 按任务类型选用工作手册并调用相应技能。新功能先梳理受影响的系统，明确数据结构、接口和成功标准，再委托实现。可独立验证的任务可以并行推进，交付前在受影响的环境中验证，并按需交叉评审。
- **来源**：[官方源码](https://github.com/cursor/plugins/tree/main/pstack)｜[Cursor 插件市场](https://cursor.com/marketplace/cursor/pstack)

## 7. mattpocock/skills

- **概览**：Matt Pocock 开源的一组可按需组合的 Agent Skills，支持 Claude Code、Codex、Cursor 等 AI 编码工具。
- **设计思想**：用 `/grill-with-docs` 追问需求、统一术语，再用 `/to-spec` 将共识写成规格。跨会话开发时，`/to-tickets` 拆分工单并标明依赖关系，每张工单交付一项可独立演示的功能。`/implement` 先写测试再实现，`/code-review` 对照规格审查代码变更。
- **来源**：[官方仓库](https://github.com/mattpocock/skills)｜[作者指南](https://www.aihero.dev/skills)
