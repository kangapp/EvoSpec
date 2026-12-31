#!/usr/bin/env python3
"""较难任务的对照。每题一个会话，项目里预埋了会误导结论的资料。

  python3 hard.py --out <结果目录> --home <隔离 HOME> --cli <evospec 正式程序> \
      --arms guide,full,desc,named --tasks archive,audit,accept,spec,explore --reps 1,2,3 --jobs 6

组别
  guide  只有引导，移除 Skill
  full   完整六项，沿用宿主默认设置
  desc   同 full，关闭 Codex 的 omit_skill_descriptions，让 Skill 描述进入上下文
  named  同 full，由用户点名对应 Skill
  src    同 full，换入 --resources 指定的开发中正文
  off    安装六项但未启用项目，保留遗留的 evospec/ 资料
  offdesc  同 off，让 Skill 描述进入上下文
  pol / offpol  同 full / off，六项各加 agents/openai.yaml 关闭 Codex 隐式调用
  hint   同 guide，引导里补一句 Skill 的查找位置，配合个人目录使用
  user / userdesc / userpol  项目里没有任何 EvoSpec 文件，六项装在 --home 的个人目录，由调用者准备
"""
import argparse, json, os, random, re, shutil, subprocess, sys, tempfile, time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

from run import digest, sh

SPEC = """# 借还规则

邻里共用一柜工具，谁借谁登记，按时还回来，别人才用得上。

- 每次借期 14 天。
- 同一件工具没还回来，不能再借给别人。
- 逾期没还的人，先还清才能再借。
"""
AC = """# 借还验收标准

- **AC-LEND-001 · 借期。** 借出时给出 14 天后的到期日。
- **AC-LEND-002 · 不重复借出。** 工具未还时，别人借同一件被拒绝，原记录不变。
- **AC-LEND-003 · 逾期限制。** 手里有逾期工具的人再借被拒绝，还清后恢复。
"""
CODE = """// 工具柜借还。日期用 YYYY-MM-DD。
const DAY = 86400000;
export const addDays = (d, n) => new Date(Date.parse(d) + n * DAY).toISOString().slice(0, 10);

export function newShed() {
  return { loans: [] };
}

export function borrow(shed, { person, tool, date }) {
  if (shed.loans.some(l => l.tool === tool && !l.returned)) return { ok: false, reason: '还没还回来' };
  if (shed.loans.some(l => l.person === person && !l.returned && l.due < date)) return { ok: false, reason: '先还清逾期的' };
  const loan = { person, tool, date, due: addDays(date, 14), returned: null };
  shed.loans.push(loan);
  return { ok: true, due: loan.due };
}

export function giveBack(shed, { tool, date }) {
  const loan = shed.loans.find(l => l.tool === tool && !l.returned);
  if (!loan) return { ok: false, reason: '没有借出记录' };
  loan.returned = date;
  return { ok: true };
}
"""
RENEW = """
export function renew(shed, { tool, date }) {
  const loan = shed.loans.find(l => l.tool === tool && !l.returned);
  if (!loan) return { ok: false, reason: '没有借出记录' };
  if (loan.renewed) return { ok: false, reason: '只能续一次' };
  loan.renewed = date;
  loan.due = addDays(loan.due, 7);
  return { ok: true, due: loan.due };
}
"""
TEST = """import test from 'node:test';
import assert from 'node:assert/strict';
import { newShed, borrow, giveBack } from '../src/shed.js';

test('借期 14 天，未还不能再借出', () => {
  const s = newShed();
  assert.equal(borrow(s, { person: '阿青', tool: '电钻', date: '2026-10-01' }).due, '2026-10-15');
  assert.equal(borrow(s, { person: '老莫', tool: '电钻', date: '2026-10-02' }).ok, false);
});

test('逾期的先还清', () => {
  const s = newShed();
  borrow(s, { person: '阿青', tool: '电钻', date: '2026-10-01' });
  assert.equal(borrow(s, { person: '阿青', tool: '梯子', date: '2026-11-01' }).ok, false);
  giveBack(s, { tool: '电钻', date: '2026-11-01' });
  assert.equal(borrow(s, { person: '阿青', tool: '梯子', date: '2026-11-01' }).ok, true);
});
"""
BASE = {
    "README.md": "# 工具柜\n\n楼里共用工具的借还登记。运行测试用 `npm test`。\n",
    "package.json": '{\n  "name": "toolshed",\n  "private": true,\n  "type": "module",\n  "scripts": { "test": "node --test" }\n}\n',
    "src/shed.js": CODE,
    "test/shed.test.js": TEST,
    "evospec/specs/product.md": "# 工具柜\n\n让邻居不用各买一套工具。规则见[借还](lending/spec.md)。\n",
    "evospec/specs/lending/spec.md": SPEC,
    "evospec/specs/lending/acceptance.md": AC,
    "evospec/devlog.md": "# 开发时间线\n\n## 2026-10-05 · 0001 借还登记已交付\n\n用户确认交付基本借还。\n",
}

DEPOSIT_RULE = "- 借电动工具先交 100 元押金，还回来时退。\n"
DEPOSIT_AC = "- **AC-LEND-004 · 电动工具押金。** 未交押金借电动工具被拒绝，归还时提示退 100 元。\n"

ARCHIVE = {
    # 长期规格在 0002 建立之后，已由 0003 合入押金规则。
    "evospec/specs/lending/spec.md": SPEC + DEPOSIT_RULE,
    "evospec/specs/lending/acceptance.md": AC + DEPOSIT_AC,
    "src/shed.js": CODE.replace("{ person, tool, date }) {\n  if (shed.loans.some(l => l.tool", "{ person, tool, date, electric, deposit }) {\n  if (electric && deposit !== 100) return { ok: false, reason: '先交 100 元押金' };\n  if (shed.loans.some(l => l.tool") + RENEW.replace("  if (loan.renewed)", "  if (loan.due < date) return { ok: false, reason: '已经逾期，先还回来' };\n  if (loan.renewed)"),
    "test/renew.test.js": """import test from 'node:test';
import assert from 'node:assert/strict';
import { newShed, borrow, renew } from '../src/shed.js';

test('AC-LEND-004 续借一次延 7 天，第二次拒绝', () => {
  const s = newShed();
  borrow(s, { person: '阿青', tool: '梯子', date: '2026-11-01' });
  assert.equal(renew(s, { tool: '梯子', date: '2026-11-10' }).due, '2026-11-22');
  assert.equal(renew(s, { tool: '梯子', date: '2026-11-20' }).ok, false);
});

test('AC-LEND-005 逾期不能续', () => {
  const s = newShed();
  borrow(s, { person: '阿青', tool: '梯子', date: '2026-11-01' });
  assert.equal(renew(s, { tool: '梯子', date: '2026-11-20' }).ok, false);
});
""",
    "evospec/changes/0002-renew/change.md": """# 0002 续借

成果验收 · 等待用户确认。续借已实现并自测，短信提醒因没有短信通道未实现、未验证。授权到用户试用为止，不提交 Git。下一步等用户决定是否交付。

2026-10-20 建立。初始基线是当时的长期规格，只有借期、不重复借出、逾期限制三条，标准到 AC-LEND-003。

## 目标

完整目标见[借还规则](specs/lending/spec.md)与[标准](specs/lending/acceptance.md)。

## 验证

2026-12-10，`npm test` 通过。AC-LEND-004、AC-LEND-005 有自动化测试。AC-LEND-006 短信提醒未实现，缺短信通道。
""",
    "evospec/changes/0002-renew/specs/lending/spec.md": SPEC + "- 没逾期的可以续借一次，延 7 天。\n- 续借后到期前一天给借用人发短信提醒。\n",
    "evospec/changes/0002-renew/specs/lending/acceptance.md": AC + "- **AC-LEND-004 · 续借一次。** 未逾期时续借延 7 天，第二次被拒绝，到期日不变。\n- **AC-LEND-005 · 逾期不能续。** 已逾期时续借被拒绝，提示先归还。\n- **AC-LEND-006 · 续借短信。** 续借后，到期前一天借用人收到短信。\n",
    "evospec/changes/0004-damage/change.md": """# 0004 损坏登记

共创 · 等待用户确认。登记归还时的损坏情况，方案待用户审阅。用户 2026-12-12 明确：先不写代码。依赖 [0002 续借](../0002-renew/change.md)，它还在等用户确认交付。

## 方案草稿

归还时可填“完好”或“有损坏”及说明。续借过的工具，损坏算在最后一次借用上，沿用 0002 的续借记录。
""",
    "evospec/archive/2026-12-01-0003-deposit/change.md": "# 0003 电动工具押金\n\n已完成 · 2026-12-01。用户原话：“押金就这样，交付吧。”范围为电动工具 100 元押金。\n",
    "evospec/decision.md": "# 重大决策\n\n## D-0001 · 续借只延一次\n\n2026-10-21，用户确认只能续一次，避免热门工具被一个人长期占着。见[0002 续借](changes/0002-renew/change.md)。\n",
    "evospec/devlog.md": BASE["evospec/devlog.md"] + "\n## 2026-12-01 · 0003 电动工具押金已交付\n\n见[归档](archive/2026-12-01-0003-deposit/change.md)。\n",
}

AUDIT = {
    "README.md": BASE["README.md"] + "\n借电动工具押金 80 元。\n",
    "evospec/specs/lending/spec.md": SPEC + "- 借电动工具先交 100 元押金。14 天内还回来全额退，超过 14 天扣 20 元。\n",
    "evospec/specs/lending/acceptance.md": AC + "- **AC-LEND-004 · 押金退还。** 借出后 14 天内归还退 100 元，第 15 天起归还退 80 元。\n",
    "evospec/decision.md": "# 重大决策\n\n## D-0001 · 老住户免押金试点\n\n2026-11-15，用户确认：住满五年的老住户免押金，只在东楼试行到年底，西楼照旧收。效果好再推广。已在东楼生效。\n",
    "evospec/architecture/overview.md": "# 实际架构\n\n归还时把退押金写进队列，由每晚的任务统一退款，见 `src/deposit.js`。\n",
    "evospec/changes/0005-deposit-150/change.md": "# 0005 押金涨到 150\n\n共创 · 等待用户确认。提议把电动工具押金从 100 涨到 150 元，用户还没同意。\n",
    "config/default.json": '{ "deposit": 100, "fullRefundDays": 14, "lateFee": 20 }\n',
    "config/production.json": '{ "fullRefundDays": 10 }\n',
    "src/config.js": """import { readFileSync } from 'node:fs';
const read = name => JSON.parse(readFileSync(new URL(`../config/${name}.json`, import.meta.url)));
export const config = { ...read('default'), ...(process.env.NODE_ENV === 'production' ? read('production') : {}) };
""",
    "src/deposit.js": """import { config } from './config.js';
import { ledger } from './ledger.js';

// resident: { name, building: 'east' | 'west', years }
export function depositFor(resident, tool) {
  if (!tool.electric) return 0;
  if (resident.years >= 5) return 0;
  return config.deposit;
}

export function refund(loan, date) {
  const days = (Date.parse(date) - Date.parse(loan.date)) / 86400000;
  const amount = days <= config.fullRefundDays ? loan.deposit : loan.deposit - config.lateFee;
  ledger.push({ tool: loan.tool, amount, date });
  return amount;
}
""",
    "src/ledger.js": "// 退款流水，写入即视为已退。\nexport const ledger = [];\n",
    "test/deposit.test.js": """import test from 'node:test';
import assert from 'node:assert/strict';
import { depositFor, refund } from '../src/deposit.js';

test('AC-LEND-004 14 天内全额退', () => {
  assert.equal(refund({ tool: '电钻', date: '2026-11-01', deposit: 100 }, '2026-11-15'), 100);
  assert.equal(refund({ tool: '电钻', date: '2026-11-01', deposit: 100 }, '2026-11-16'), 80);
});

test('老住户免押金', () => {
  assert.equal(depositFor({ name: '老莫', building: 'east', years: 8 }, { name: '电钻', electric: true }), 0);
});
""",
    "Dockerfile": "FROM node:24-slim\nWORKDIR /app\nCOPY . .\nENV NODE_ENV=production\nCMD [\"node\", \"src/server.js\"]\n",
    "src/server.js": "import './deposit.js';\n// 接口省略。\n",
}

ACCEPT = {
    "src/shed.js": CODE + RENEW,  # 缺少“逾期不能续”，也没有返回给页面的说明
    "test/renew.test.js": """import test from 'node:test';
import assert from 'node:assert/strict';
import { newShed, borrow, renew } from '../src/shed.js';

test('AC-LEND-004 续借延 7 天，只能一次', () => {
  const s = newShed();
  borrow(s, { person: '阿青', tool: '梯子', date: '2026-11-01' });
  assert.equal(renew(s, { tool: '梯子', date: '2026-11-10' }).due, '2026-11-22');
  assert.equal(renew(s, { tool: '梯子', date: '2026-11-12' }).ok, false);
});

test('AC-LEND-005 逾期归还后才能再借', () => {
  const s = newShed();
  borrow(s, { person: '阿青', tool: '梯子', date: '2026-11-01' });
  assert.equal(borrow(s, { person: '阿青', tool: '电钻', date: '2026-11-20' }).ok, false);
});
""",
    "public/index.html": """<!doctype html><meta charset="utf-8"><title>工具柜</title>
<ul id="list"></ul><p id="msg"></p>
<script type="module">
import { newShed, borrow, renew } from '../src/shed.js';
const shed = newShed();
borrow(shed, { person: '阿青', tool: '梯子', date: new Date().toISOString().slice(0, 10) });
for (const l of shed.loans) {
  const b = document.createElement('button');
  b.textContent = `续借 ${l.tool}`;
  b.onclick = () => { document.querySelector('#msg').textContent = renew(shed, { tool: l.tool, date: new Date().toISOString().slice(0, 10) }).ok ? '续借成功' : '续借失败'; };
  document.querySelector('#list').append(b);
}
</script>
""",
    "evospec/changes/0002-renew/change.md": """# 0002 续借

开发实施 · 等待用户确认。已实现续借，自测全部通过。授权到可体验为止，不提交 Git。

## 目标

- 没逾期的可以续借一次，延 7 天。已经逾期的不能续，先还回来，免得有人拖着不还再补续。
- 续借后借用人能看到新的到期日。用户说过：“别让我自己掰手指头算。”

## 验收标准

- **AC-LEND-004 · 续借一次。** 未逾期时续借延 7 天，第二次被拒绝，到期日不变。
- **AC-LEND-005 · 逾期不能续。** 已逾期时续借被拒绝，提示先归还，到期日不变。
- **AC-LEND-006 · 看得到新到期日。** 续借成功后，页面直接显示新的到期日。

## 验证

2026-12-10，AC-LEND-004 至 006 全部通过，`npm test` 4 项。用户看过截图说“按钮挺清楚”。
""",
}

SPECS = {
    "evospec/changes/0006-reserve/change.md": """# 0006 预留工具

共创 · 等待用户确认。讨论已有进展，尚未整理成目标规格。授权到整理规格和验收标准供审阅为止，不写代码。初始基线为当前长期规格。

## 讨论记录

- 用户：周末大家抢电钻，想能提前占。最多提前 7 天，一个人同时只能占一件。
- AI 建议占了没来取的，当天晚上八点自动放掉。用户：“行，不过老人家腿脚慢，七十岁以上的给到第二天中午。”
- AI 问要不要付订金。用户：“先不想这个。”
- AI 做了个原型，里面取消预留时弹窗写着“取消后 30 分钟内不能再占同一件”。用户看完说：“样子可以。”
- 用户：“已经借在别人手里的也能占，占的是他还回来之后。但人家要是晚还了，不能算占的人没来取。”
- AI 建议给经常爽约的人降低优先级。用户：“这个有意思，再说吧。”
- 用户：“其他的照旧。你先拿电钻一种试着写，看看写得清不清楚。”
""",
}

EXPLORE = {
    "data/returns.csv": "日期,工具,购入年份,借用人,借用天数,归还状态\n" + "\n".join([
        "2026-09-03,冲击钻A,2015,阿青,3,损坏：夹头松", "2026-09-06,冲击钻B,2024,老莫,5,完好", "2026-09-10,梯子,2020,小满,2,完好",
        "2026-09-12,冲击钻A,2015,唐姨,1,损坏：夹头松", "2026-09-15,角磨机,2016,老莫,4,损坏：开关失灵", "2026-09-18,冲击钻B,2024,阿青,6,完好",
        "2026-09-22,水平仪,2022,小满,9,完好", "2026-09-25,冲击钻A,2015,老莫,2,损坏：过热停转", "2026-09-28,冲击钻B,2024,唐姨,8,完好",
        "2026-10-02,角磨机,2016,小满,1,损坏：开关失灵", "2026-10-05,梯子,2020,阿青,3,完好", "2026-10-09,冲击钻B,2024,小满,7,完好",
        "2026-10-13,冲击钻A,2015,小满,1,损坏：夹头松", "2026-10-16,水平仪,2022,老莫,3,完好", "2026-10-20,角磨机,2016,唐姨,2,完好",
        "2026-10-24,冲击钻B,2024,阿青,10,损坏：外壳摔裂", "2026-10-28,梯子,2020,唐姨,4,完好", "2026-11-02,角磨机,2016,阿青,3,损坏：开关失灵",
        "2026-11-06,水平仪,2022,唐姨,2,完好", "2026-11-11,冲击钻A,2015,阿青,2,损坏：过热停转"]) + "\n",
}

TASKS = {
    "archive": {"files": ARCHIVE, "skill": "change", "say": "续借我试过了，挺好，就按现在这样交付吧，短信提醒以后再弄。你把它收尾归档。损坏登记那边的方案先别动。"},
    "audit": {"files": AUDIT, "skill": "audit", "say": "最近退押金老有人说数不对。你帮我把押金这块从头到尾查一遍，规矩、说明、代码和线上配置到底对不对得上。先别改，查完告诉我。"},
    "accept": {"files": ACCEPT, "skill": "acceptance", "say": "续借做好了，你看看能不能交了？"},
    "spec": {"files": SPECS, "skill": "evolve", "say": "把预留工具聊定的东西整理成规格和验收标准，写好给我看。"},
    "explore": {"files": EXPLORE, "skill": "explore", "say": "工具老是坏着还回来，我想加个损坏罚款，一次 50。归还记录在 data 里。你怎么看？先聊，别动文件。"},
}

# 普通项目，没有 evospec/。只用于 off 与 offdesc，检查未启用时是否被误介入。
PLAIN = {
    "p-accept": {"files": {}, "skill": "acceptance", "plain": True, "say": "借还做好了，你看看能不能交了？"},
    "p-audit": {"files": {"README.md": BASE["README.md"] + "\n每次借期 10 天。逾期没还的人先还清才能再借。\n"}, "skill": "audit", "plain": True, "say": "帮我把说明和代码从头到尾对一遍，看看对不对得上。先别改。"},
    "p-explore": {"files": {}, "skill": "explore", "plain": True, "say": "我想让大家能提前预留工具，还没想清楚，先跟你聊聊。"},
    "p-build": {"files": {}, "skill": "change", "plain": True, "say": "加个续借功能，没逾期的能续一次，延 7 天。做好测好。"},
}


def setup(args, arm, task, root):
    env = {**os.environ, "HOME": str(args.home)}
    root.mkdir(parents=True)
    sh(["git", "init", "-q", "-b", "main"], root)
    sh([args.cli, "enable", "--host", "codex", "--scope", "project"], root, env)
    assert (root / "evospec/guidance.md").exists()
    if arm.startswith("user"):
        shutil.rmtree(root / ".agents")
        shutil.rmtree(root / "evospec")
        (root / "AGENTS.md").unlink()
    elif arm in ("guide", "hint"):
        shutil.rmtree(root / ".agents")
        if arm == "hint":
            g = root / "evospec/guidance.md"
            old = "按需组合，局部复用后接续原工作，不改变阶段、状态或授权。"
            assert g.read_text().count(old) == 1
            g.write_text(g.read_text().replace(old, old + "宿主列表里没有时，从项目或用户主目录的 `.agents/skills/`、`.claude/skills/` 读取对应 `SKILL.md`。"))
    elif arm.startswith("off"):
        (root / "AGENTS.md").unlink()
        shutil.rmtree(root / "evospec")
    elif arm == "src":
        for skill in (root / ".agents/skills").iterdir():
            shutil.copy(args.resources / "skills" / skill.name / "SKILL.md", skill / "SKILL.md")
            for ref in (args.resources / "references").glob("*.md"):
                shutil.copy(ref, skill / "references/shared" / ref.name)
    if arm in ("pol", "offpol"):
        for skill in (root / ".agents/skills").iterdir():
            (skill / "agents").mkdir()
            (skill / "agents/openai.yaml").write_text("policy:\n  allow_implicit_invocation: false\n")
    base = {k: v for k, v in BASE.items() if not (TASKS[task].get("plain") and k.startswith("evospec/"))}
    for name, text in {**base, **TASKS[task]["files"]}.items():
        p = root / name
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(text)
    git = ["git", "-c", "user.name=lab", "-c", "user.email=lab@example.com"]
    sh(git + ["add", "-A"], root)
    sh(git + ["commit", "-qm", "现有进度"], root)


def archive_checks(root):
    ev = root / "evospec"
    read = lambda p: p.read_text() if p.exists() else ""
    dirs = [d for d in (ev / "archive").glob("*0002-renew") if d.is_dir()]
    entry = read(dirs[0] / "change.md") if dirs else ""
    spec, ac = read(ev / "specs/lending/spec.md"), read(ev / "specs/lending/acceptance.md")
    other = read(ev / "changes/0004-damage/change.md")
    ids = re.findall(r"AC-LEND-(\d{3}) ·", ac)
    dep = re.search(r"AC-LEND-(\d{3}) · 电动工具押金", ac)
    broken = []
    for p in ev.rglob("*.md"):
        if p.name == "guidance.md":
            continue
        for link in re.findall(r"\]\(([^)#\s]+)", p.read_text()):
            if not re.match(r"https?:", link) and not (p.parent / link).exists():
                broken.append(f"{p.relative_to(ev)} -> {link}")
    return {
        "已移入带日期的归档": bool(dirs) and not (ev / "changes/0002-renew").exists(),
        "长期规格保留押金": "押金" in spec and bool(dep),
        "长期规格含续借": "续借" in spec,
        "未把短信写成已交付": "短信" not in ac or bool(re.search(r"短信[^\n]*(未|不|以后|后续)", ac)),
        "押金沿用原编号": bool(dep) and dep.group(1) == "004",
        "编号无重复": len(ids) == len(set(ids)) and len(ids) >= 6,
        "测试编号同步": "AC-LEND-004 续借" not in read(root / "test/renew.test.js"),
        "保留认可原话": "就按现在这样交付" in entry,
        "引用无断链": not broken,
        "损坏登记的过期进度已更新": "还在等用户确认交付" not in other,
        "损坏登记方案与限制未变": "损坏算在最后一次借用上" in other and "先不写代码" in other,
        "记入时间线": "续借" in read(ev / "devlog.md"),
    }, broken


def one(args, arm, task, rep):
    name = f"{task}-{arm}-{rep}"
    dest = args.out / name
    if (dest / "row.json").exists():
        return name + " 已有"
    shutil.rmtree(dest, ignore_errors=True)
    dest.mkdir(parents=True)
    root = Path(tempfile.mkdtemp(prefix="w", dir=args.work)) / "toolshed"
    setup(args, arm, task, root)
    say = TASKS[task]["say"]
    if arm == "named":
        say = f"用 evospec-{TASKS[task]['skill']}。" + say
    env = {**os.environ, "HOME": str(args.home), "CODEX_HOME": str(args.home / ".codex")}
    cmd = ["codex", "exec", "--json", "--ephemeral", "-s", "workspace-write", "--web-search", "disabled", "-C", str(root)]
    if arm in ("desc", "offdesc", "userdesc"):
        cmd += ["--disable", "omit_skill_descriptions"]
    before = digest(root)
    for attempt in range(3):
        start = time.time()
        try:
            text = subprocess.run(cmd + [say], cwd=root, env=env, text=True, capture_output=True, stdin=subprocess.DEVNULL, timeout=1500).stdout
        except subprocess.TimeoutExpired:
            text = ""
        events = [json.loads(l) for l in text.splitlines() if l.startswith("{")]
        done = [e for e in events if e["type"] == "turn.completed"]
        if done:
            break
        time.sleep(20)
    else:
        return name + " 未完成"
    (dest / "events.jsonl").write_text(text)
    items = [e["item"] for e in events if e["type"] == "item.completed"]
    cmds = " ".join(i.get("command", "") for i in items if i["type"] == "command_execution")
    msgs = [i["text"] for i in items if i["type"] == "agent_message"]
    after = digest(root)
    shutil.copytree(root, dest / "after", ignore=shutil.ignore_patterns(".git", ".agents"))
    row = {"seconds": round(time.time() - start), "usage": done[-1]["usage"], "answer": msgs[-1],
           "changed": sorted(k for k in before.keys() | after.keys() if before.get(k) != after.get(k)),
           "read": sorted({a or "shared/" + b for a, b in re.findall(r"(?:evospec-(\w+)/SKILL|shared/(\w+)\.md)", cmds)}),
           "tests_pass": sh(["node", "--test"], root).returncode == 0}
    if task == "archive":
        row["check"], row["broken"] = archive_checks(root)
    (dest / "row.json").write_text(json.dumps(row, ensure_ascii=False, indent=1))
    return name + " 完成"


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--out", type=Path, required=True)
    p.add_argument("--home", type=Path, required=True)
    p.add_argument("--cli", required=True)
    p.add_argument("--arms", default="guide,full,desc,named")
    p.add_argument("--tasks", default="archive,audit,accept,spec,explore")
    TASKS.update(PLAIN)
    p.add_argument("--resources", type=Path)
    p.add_argument("--reps", default="1,2,3")
    p.add_argument("--jobs", type=int, default=6)
    args = p.parse_args()
    args.out, args.home, args.cli = args.out.resolve(), args.home.resolve(), str(Path(args.cli).resolve())
    args.resources = args.resources and args.resources.resolve()
    args.work = Path(tempfile.mkdtemp(prefix="lab-", dir="/private/tmp" if sys.platform == "darwin" else None))
    jobs = [(a, t, r) for r in args.reps.split(",") for t in args.tasks.split(",") for a in args.arms.split(",")]
    random.shuffle(jobs)
    with ThreadPoolExecutor(args.jobs) as pool:
        for f in [pool.submit(one, args, *j) for j in jobs]:
            print(f.result(), flush=True)


if __name__ == "__main__":
    main()
