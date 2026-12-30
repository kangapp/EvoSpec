# 可复用对照

从受影响的下游决定要保住什么。先指出改变前留下的状态、预期和一个足以改变建议的观察。优先选择真实入口。保持授权和原件不变。

在已有隔离环境里写一份短的 Python 3 验证程序。只读材料放在 source，选小型普通文件快照，不含链接。每次复制一份，略过 .git。临时项目建在当前空目录。比较器为每次调用提供独立工作目录、HOME 和临时目录。它没有操作系统级的访问限制，只执行已审阅、获准、安全离线的程序。不要传入密钥、私人材料、真实用户数据或有外部作用的命令。优先复用项目的本地测试。

~~~python
# probe.py 的最小示意。换成项目的真实操作和可判别的值。
def run(source, changed, mark):
    from pathlib import Path
    import json
    p = Path("settings.json")
    p.write_text('{"mode":"old"}')
    mark("start", json.loads(p.read_text()))
    if changed:
        p.write_text('{"mode":"new"}')
    mark("action", p.exists())
    mark("next", json.loads(p.read_text())["mode"])
~~~

用 python3 <工具目录>/scripts/compare.py <probe.py> --source <离线材料目录>。source 是绝对路径的 pathlib.Path。程序内从 source 读材料，操作工作目录下的副本。先调用 start，只有本次变化由 changed 控制。action 在实际写入或阻断后立即记录，next 记录重试、后续读取或下次使用。可以一次记录多个场景。标记值必须是稳定的 JSON 数据。避免把随机路径、时间或整份命令输出当成判据。操作失败须区分预期阻断和实验环境失败。

工具按原状、变化、变化、原状各自重建，记录三个时点的观测，以及工作目录内文件内容、路径、权限和链接的差异数量与前 12 个路径。其他目录与内存状态请主动取值。退出 0 的 comparable 只表示起点相同且结果可重复，差异是否重要仍由主张决定。退出 1 表示初态不同或结果不稳，退出 2 表示程序错误。每次最长 90 秒。不能在这些条件下安全复现就说明具体缺口。

交付验证程序和重跑方法。要做[行为断言](regression.md)，只从 comparable 的 steps 中取相应时点的 base、change 实测字段。核对重试是否保留原件等承诺，别把文件差异总数当作承诺。若第一步被拦，先核对原件。人为绕过后才有的后果单独标注，确认替代做法能否生效。仅有部署证据时保留真实使用的未知项。
