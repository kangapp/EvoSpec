#!/usr/bin/env python3
"""Read-only rule-ID collision checker. Always exits 0; inspect JSON `state`."""

import json
import re
from pathlib import Path

ID_PATTERN = re.compile(r"^\s*-\s+\*\*(PR-\d+)\s+·", re.MULTILINE)


def main() -> int:
    root = Path(__file__).resolve().parent.parent
    seen: dict[str, list[str]] = {}
    for md in sorted((root / "evospec" / "changes").glob("*/change.md")):
        rel = md.relative_to(root).as_posix()
        for match in ID_PATTERN.finditer(md.read_text(encoding="utf-8")):
            rule_id = match.group(1)
            seen.setdefault(rule_id, []).append(rel)

    collisions = [
        {"id": rule_id, "files": files}
        for rule_id, files in sorted(seen.items())
        if len(files) > 1
    ]
    report = {
        "status": "success",
        "state": "collision" if collisions else "ok",
        "collisions": collisions,
    }
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
