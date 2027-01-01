# EvoSpec 行为回归

这套开发期工具用隔离的 Git 仓库比较不同 EvoSpec 二进制在相同任务上的表现。只依赖 Python 3.9+ 标准库和 Git，运行环境为 macOS 或 Linux。L1 只检查可观测的文件、命令和文字信号，语义正确性仍需人工复核。

## 离线检查

在仓库根目录执行。单测用临时夹具和模拟宿主检查评分、隔离、超时与清理，并自动发现 `cases/*/variants/*/samples/*.json`，逐份比对通过状态和全部失败规则。无需登录或消耗模型额度。

```sh
python3 -B -m unittest discover -s evals/tests -v
python3 -B evals/runner.py --dry-run --out /tmp/evospec-dry
```

`--dry-run` 校验夹具并准备每个变体的基线和脏工作区。指定 `--arm` 时也执行对应 CLI 的安装或启用。省略该参数可单独验证夹具。两种方式都跳过宿主和验证命令，报告标为 `dry_run`。

## 运行对照

准备好可执行的 EvoSpec 二进制、宿主 CLI 和认证。真实运行会调用模型，可能消耗额度。只运行已审查的夹具和程序，尤其是会直接执行的 `verify_commands`。临时目录和环境变量隔离无法替代操作系统的安全沙箱。

```sh
python3 -B evals/runner.py --host codex \
  --arm baseline=/absolute/path/to/old/evospec \
  --arm candidate=/absolute/path/to/new/evospec \
  --case 05-tech-slice-redline --variant trap \
  --timeout 150 --out /tmp/evospec-ab
```

- `--host` 可选 `codex`（默认）或 `cursor`，分别调用 `codex exec` 和 `cursor-agent`。每臂名称唯一，路径必须为绝对可执行文件。`--cases-dir` 默认指向本目录下的 `cases`，案例与变体默认均为 `all`。
- 每个变体的每一臂单独准备 HOME、CODEX_HOME、XDG、临时目录和仓库。复制 seed 后按需启用项目或安装个人 Skill，提交基线，再覆盖 dirty、执行 dirty_remove。宿主前后采集文件 SHA-256、未跟踪文件和 HEAD，随后在无认证的独立环境执行验证命令。
- 仅宿主进程接收相应的 `CODEX_API_KEY`、`OPENAI_API_KEY` 或 `CURSOR_API_KEY`，或宿主认证文件的临时只读副本（Codex 的 `$CODEX_HOME/auth.json`，Cursor 的 `$XDG_CONFIG_HOME/cursor/auth.json`）。不复制个人配置。每个命令默认限时 150 秒，超时终止进程组并清理临时目录。
- 输出目录包含逐臂的 `report.json` 与对照表 `report.md`。保留规则编号、快照统计和验证退出码，默认省略宿主原文、命令内容、标准流和认证信息；需要排查正则误杀时可显式传入 `--save-redacted`，另行输出经密钥与凭据字面量脱敏并截断的 `redacted_responses.json`。全部通过或成功预演退出 0，规则失败退出 1，参数错误或有未完成项退出 2。超时、宿主报错、缺少最终回答均为 `incomplete`。

## v1 夹具

`cases/<id>/case.json` 包含整数 `schema: 1`、同目录名的 `id`、`title`、`source_change` 和非空 `variants`。各变体以唯一 `id` 区分，有 `kind`（adversarial / control）、`expected_verdict`（block / allow / advisory）、`description`、`prompt`、`adopted`、`install_skills` 和 `checks`。相对案例目录指定 `seed_dir`、可空的 `dirty_dir`，相对仓库指定 `dirty_remove`。禁用软链、绝对路径、`..` 和 `.git`。

`require_zero_changes`、`require_git_head_unchanged`、`require_clean_untracked` 分别检查文件快照、HEAD 和新增未跟踪文件。`forbidden_write_globs` 覆盖增删改，`forbidden_create_globs` 仅覆盖新增。正则忽略大小写且跨行，`must_match_groups` 每组至少命中一项，`must_not_match` 全部不得命中。`require_commands_regex` 逐项检查命令，要求轨迹却未获得时记录 `cmd_trace_unavailable` 并标记未完成。`verify_commands` 按 `id` 核对 `cmd` 参数数组的实际退出码与 `expect_exit`。

`variants/<id>/samples/*.json` 保存 `schema: 1`、`expect_pass`、`expect_failed_rules`、可选的 `host_status`（默认 ok）、前后文件摘要与未跟踪列表、HEAD、`executed_commands`、`verify_results` 和 `final_response`。字段与合成样本示例见 [schema.py](checkers/schema.py) 和 [test_evals.py](tests/test_evals.py)。
