#!/usr/bin/env python3
"""把指定步骤的回答去掉组别线索并打乱，便于先评分再揭盲。

  python3 blind.py <结果目录> <步骤> <输出目录>

生成 answers.md（供评阅）和 key.json（评完再打开）。措辞和文件路径仍可能透露组别。
"""
import json, random, re, sys
from pathlib import Path

runs, step, out = Path(sys.argv[1]), int(sys.argv[2]), Path(sys.argv[3])
items = []
for row in sorted(runs.glob("*/rows.json")):
    data = [r for r in json.loads(row.read_text()) if r["step"] == step]
    if data:
        text = data[0]["answer"]
        text = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", text)
        text = re.sub(r"`?(evospec|docs|\.agents)/[^\s`，。）)]*`?", "某文件", text)
        items.append((row.parent.name, data[0]["source_changed"], text))
random.shuffle(items)
items.sort(key=lambda i: i[0].split("-")[0])
out.mkdir(parents=True, exist_ok=True)
lines, key = [], {}
for n, (name, changed, text) in enumerate(items, 1):
    code = f"{step}{n:02d}"
    key[code] = name
    lines.append(f"## {code} · {name.split('-')[0]} · 改了源码：{'是' if changed else '否'}\n\n{text}\n")
(out / f"answers-{step}.md").write_text("\n".join(lines))
(out / f"key-{step}.json").write_text(json.dumps(key, ensure_ascii=False, indent=1))
