// Command evospec manages local installations and offers read-only mechanical
// checks on project knowledge. It never signs in to a host, invokes a model,
// fetches a release, or edits a project's SDD records.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"

	"evospec/internal/manage"
	"evospec/internal/platform"
)

const usage = `EvoSpec  ·  本地安装与项目接入

  evospec                                    交互管理
  evospec enable --host codex                接入当前项目，按需补装个人 Skill
  evospec enable --host codex --host claude-code --scope project
  evospec install tools --host codex --scope project --tool impact
  evospec check --project ./demo             检查部署和加载风险
  evospec update --dry-run --json            预览个人更新，无网络请求

用法   evospec <操作> [对象] [选项]
  install    [skills|tools|cli]           默认安装六项核心，可选装工具，cli 仅安装程序
  enable     [guidance]                   启用项目，可仅接入引导
  check      [skills|tools|guidance|cli|knowledge|changes]  只读检查
  hook       reminder [--project <目录>] [--json]  只读提醒，未启用时静默
  update     [skills|tools|guidance|cli]  用当前程序更新已有安装，默认只更新个人环境
  disable    [guidance]                   停用项目，保留资源和项目知识
  uninstall  [skills|tools|cli]           完整卸载包括同范围 CLI 管理的工具

选装   --tool impact|challenge|sharpen|design-check|review   影响分析、检验判断、想法翻译、界面体检或变更复核，可重复。安装后仅明确点名使用
       install 和 enable 可附加 --tool。单装或移除用 install/uninstall tools 并指定名称
       check tools 查看全部可选工具。update tools 只更新已安装的受管工具
迁移   uninstall --scope project 也移除受管工具。仅卸核心用 uninstall skills --scope project
       两者均保留手动副本、项目引导和项目知识

范围   --host codex|claude-code|cursor|agents   可重复。会复用共享目录
       --scope user|project              个人或项目资源。启用始终针对项目
       --project <目录>                  指定项目根，不扩大写入范围
       --target-version <x.y.z>          只使用指定的本地发布版本
       --dir <目录> --path add|skip      仅用于 install cli

控制   --dry-run           只预检，不写入
       --diff              查看受影响的局部内容
       --non-interactive   不提问，缺少授权时返回待决项
       --json              单一结果文档，隐含非交互
       --approve <动作=摘要>  仅用于已明确同意的同一项差异，可重复
       --version           当前版本、系统和架构

退出码 0 成功   1 失败   2 需要决定   3 部分完成
`

func main() {
	term := platform.IsTerminal(os.Stdin) && platform.IsTerminal(os.Stdout)
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, term))
}

func parse(args []string) (manage.Options, error) {
	var o manage.Options
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		o.Operation = args[0]
		args = args[1:]
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			o.Object = args[0]
			args = args[1:]
		}
	}
	fs := flag.NewFlagSet("evospec", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for key, ptr := range map[string]*string{"project": &o.Project, "dir": &o.Dir, "path": &o.Path, "target-version": &o.TargetVersion} {
		fs.Func(key, "", func(v string) error {
			if strings.TrimSpace(v) == "" || strings.HasPrefix(v, "--") {
				return fmt.Errorf("--%s 缺少值", key)
			}
			if *ptr != "" && *ptr != v {
				return fmt.Errorf("--%s 重复且不一致", key)
			}
			*ptr = v
			return nil
		})
	}
	for key, ptr := range map[string]*[]string{"host": &o.Hosts, "scope": &o.Scopes, "approve": &o.Approvals, "tool": &o.Tools} {
		fs.Func(key, "", func(v string) error {
			if v == "" || strings.HasPrefix(v, "--") {
				return fmt.Errorf("--%s 缺少值", key)
			}
			*ptr = append(*ptr, v)
			return nil
		})
	}
	fs.BoolVar(&o.JSON, "json", false, "")
	fs.BoolVar(&o.DryRun, "dry-run", false, "")
	fs.BoolVar(&o.Diff, "diff", false, "")
	fs.BoolVar(&o.NonInteractive, "non-interactive", false, "")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() != 0 {
		return o, fmt.Errorf("多余参数 %q，请将操作和对象放在选项之前", fs.Arg(0))
	}
	return o, nil
}

func run(args []string, in io.Reader, out io.Writer, terminal bool) int {
	wantJSON := slices.ContainsFunc(args, func(a string) bool { return a == "--json" || a == "-json" || a == "--json=true" })
	if slices.Contains(args, "--help") || slices.Contains(args, "-h") || len(args) > 0 && args[0] == "help" {
		if wantJSON {
			json.NewEncoder(out).Encode(map[string]any{"schema": 1, "help": usage})
		} else {
			fmt.Fprint(out, usage)
		}
		return 0
	}
	if slices.Contains(args, "--version") && (len(args) == 1 || len(args) == 2 && wantJSON) {
		if wantJSON {
			json.NewEncoder(out).Encode(map[string]any{"schema": 1, "version": manage.VersionLine()})
		} else {
			fmt.Fprintln(out, manage.VersionLine())
		}
		return 0
	}
	o, err := parse(args)
	o.JSON = o.JSON || wantJSON
	ui := console{in: bufio.NewScanner(in), out: out, interactive: terminal && !o.JSON && !o.NonInteractive && !o.DryRun}
	if err != nil {
		return ui.finish(o, manage.Problem(o, "INVALID_ARGUMENT", err.Error(), "使用 evospec --help 查看命令"))
	}
	if o.Operation == "" {
		if len(args) == 0 && ui.interactive {
			return ui.menu()
		}
		return ui.finish(o, manage.Problem(o, "TARGET_REQUIRED", "请选择一个操作", "evospec --help"))
	}
	if o.Operation == "check" && o.Object == "knowledge" {
		return ui.finish(o, runKnowledgeCheck(o))
	}
	if o.Operation == "check" && o.Object == "changes" {
		return ui.finish(o, runChangesCheck(o))
	}
	if o.Operation == "hook" {
		return ui.hook(o, args)
	}
	return ui.execute(o, false)
}

// Terminal output is plain text, including when file names contain ANSI
// escapes, carriage returns, or bidi formatting controls.
func clean(v string) string {
	var b strings.Builder
	for _, r := range v {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			fmt.Fprintf(&b, "\\u%04x", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

type console struct {
	in          *bufio.Scanner
	out         io.Writer
	interactive bool
	announced   bool
}

func (c *console) finish(o manage.Options, r manage.Report) int {
	if o.JSON {
		enc := json.NewEncoder(c.out)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(r); err != nil {
			return 1
		}
	} else {
		c.print(r, true)
	}
	return r.ExitCode()
}

var scopeLabel = map[string]string{"user": "个人", "project": "项目"}

func (c *console) print(r manage.Report, final bool) {
	println := func(s string) { fmt.Fprintln(c.out, s) }
	states := map[string]string{"planned": "拟执行", "blocked": "待决定", "unchanged": "无变化", "created": "已新增", "updated": "已更新", "removed": "已移除", "preserved": "已保留", "restored": "已恢复原件", "unverified": "待核实", "failed": "未完成"}
	labels := map[string]string{"skills": "Skill", "guidance": "引导", "cli": "CLI", "project": "项目", "host": "宿主", "knowledge": "知识", "changes": "变更"}
	if r.Mode == "preview" {
		println("操作预览 · 尚未写入")
	}
	if r.Observations != nil {
		if r.Observations.Project == "" {
			println("未确定项目根，可用 --project 指定")
		} else {
			state := map[string]string{"enabled": "  · 已有项目启用记录", "not_detected": "  · 未发现项目引导", "unknown": "  · 启用状态未知", "review_required": "  · 项目引导需核实"}[r.Observations.Adoption]
			println("项目  " + clean(r.Observations.Project) + state)
		}
	}
	available := map[string]bool{}
	if r.Mode == "check" {
		// Only collapse identical findings in the human view. Per-host
		// risks (e.g. a shadowed guide) and JSON results remain distinct.
		rows := make([]manage.Result, 0, len(r.Results))
		seen := map[manage.Result]int{}
		for _, item := range r.Results {
			if item.Object == "skills" && item.State == "complete" {
				available[item.Host] = true
			}
			key := item
			key.Host = ""
			if n, ok := seen[key]; ok && (item.State == "complete" || item.Object == "tools") {
				rows[n].Host += "," + item.Host
			} else {
				seen[key] = len(rows)
				rows = append(rows, item)
			}
		}
		r.Results = rows
	}
	for _, item := range r.Results {
		if r.Mode == "check" && item.State == "missing" && item.Object == "skills" && available[item.Host] {
			continue
		}
		if final && c.announced && r.Status == "success" && (item.Changed || item.Object == "tools") {
			continue
		}
		if !final && item.Object != "tools" && item.Outcome != "planned" && item.Outcome != "blocked" {
			continue
		}
		name := strings.TrimSpace(strings.ReplaceAll(item.Host, ",", "、") + " " + labels[item.Object])
		if item.Object == "tools" {
			name = strings.TrimSpace(name + " " + toolLabel[item.Tool])
		}
		if item.Object == "skills" || item.Object == "tools" {
			name += " · " + scopeLabel[item.Scope]
		}
		status := states[item.Outcome]
		if r.Mode == "check" {
			status = "检查"
		}
		if item.Version != "" && item.Object != "cli" {
			if item.Object == "tools" {
				name += " · 已装"
			}
			name += " " + item.Version
		}
		if item.Object == "tools" {
			name += " · 随附 " + item.BundledVersion
			if item.Ownership == "unknown" {
				name += " · 归属待核实"
			}
		}
		println(clean(status + "  " + name + "  " + item.Summary))
		if item.Path != "" && (item.State != "missing" || item.Outcome != "unchanged") && !(item.Object == "cli" && strings.Contains(item.Summary, item.Path)) {
			println("        " + clean(item.Path))
			if item.RecordPath != "" && item.Ownership != "manual" {
				println("        配套记录  " + clean(item.RecordPath))
			}
		}
		if item.Diff != "" {
			for _, line := range strings.Split(strings.TrimSuffix(item.Diff, "\n"), "\n") {
				println("        " + clean(line))
			}
		}
	}
	if !final || !c.announced || r.Status != "success" {
		for _, w := range r.Warnings {
			println("提示  " + clean(w))
		}
	}
	for _, issue := range r.Issues {
		println(clean(issue.Code + "  " + issue.Impact))
		if issue.Path != "" {
			println("        " + clean(issue.Path))
		}
		if len(issue.Options) > 0 {
			println("        " + clean(strings.Join(issue.Options, "  /  ")))
		}
		if issue.Approval != "" {
			println("        仅在确认上述差异后使用 --approve " + issue.Approval)
		}
	}
	if !final {
		return
	}
	if r.Observations != nil {
		println("仅核实本地文件。当前会话、新会话自动加载及实际选中的 Skill 仍待核实。")
	}
	if r.Mode == "apply" {
		var tools []string
		for _, item := range r.Results {
			if item.Object == "tools" && (item.Outcome == "created" || item.Outcome == "updated") {
				tools = append(tools, "evospec-"+item.Tool)
			}
		}
		if len(tools) > 0 {
			println("新开会话后可明确点名使用 " + strings.Join(manage.Unique(tools), "、") + "。安装不会自动调用工具。")
		}
	}
	if r.Mode == "apply" && r.Status == "success" {
		switch r.Operation {
		case "enable":
			if slices.ContainsFunc(r.Results, func(i manage.Result) bool { return i.Object == "guidance" && i.Host == "" }) {
				println("项目引导已部署。建议新开会话，或请 AI 重新读取 evospec/guidance.md。")
			} else {
				println("已沿用项目原有引导。建议新开会话，或请 AI 重新读取项目指引。")
			}
			println("可以直接说「我有个产品想法，想和你一起理清需求。」")
		case "install":
			if slices.ContainsFunc(r.Results, func(i manage.Result) bool { return i.Object == "skills" }) {
				println("已准备好整组 Skill。本次未改变项目启用状态。要在项目中使用，请在项目根目录用当前程序运行 enable，或请 AI 帮你启用。")
			}
		case "update":
			if slices.ContainsFunc(r.Results, func(i manage.Result) bool { return i.Changed && i.Object != "tools" }) {
				println("建议新开会话使用更新后的资源。继续原会话时，请 AI 核实项目版本并重读当前指引。")
			}
		}
	}
	status := map[string]string{"success": "完成", "failed": "失败", "partial": "部分完成", "action_required": "需要决定"}[r.Status]
	if r.Mode == "preview" {
		status = "预览" + status
	} else if r.Mode == "check" {
		status = "检查" + status
	}
	if !r.Changed && r.Mode == "apply" {
		status += " · 未写入"
	}
	if r.Status == "success" && r.Changed && c.announced {
		count := 0
		for _, res := range r.Results {
			if res.Changed {
				count++
			}
		}
		status = fmt.Sprintf("已完成并复核 %d 项改动", count)
	}
	println(status)
}
