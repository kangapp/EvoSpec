package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"evospec/internal/hosts"
	"evospec/internal/manage"
	"evospec/resources"
)

func (c *console) ask(prompt string) string {
	fmt.Fprint(c.out, prompt+"  › ")
	if !c.in.Scan() {
		return "q"
	}
	return strings.TrimSpace(c.in.Text())
}

func (c *console) cancel(o manage.Options) int {
	return c.finish(o, manage.Problem(o, "CANCELLED", "已取消本次操作，未写入", "随时可以重新开始"))
}

func (c *console) pickHosts(optional bool) []string {
	var current string
	if env, err := hosts.Detect(""); err == nil && len(env.Hints) == 1 && !optional {
		current = env.Hints[0]
	}
	for {
		prompt := "选择 AI 工具  1 Codex   2 Claude Code   3 Cursor   4 开放标准 (.agents)  可用空格多选"
		if optional {
			prompt += "   ↵ 全部相关入口"
		} else if current != "" {
			prompt += "   ↵ 当前工具 " + current
		}
		input := c.ask(prompt + "   q 取消")
		if input == "" && current != "" {
			return []string{current}
		}
		if input == "" && optional {
			return []string{}
		}
		if input == "q" {
			return nil
		}
		var values []string
		for _, x := range strings.Fields(strings.ReplaceAll(input, ",", " ")) {
			if i, err := strconv.Atoi(x); err == nil && i > 0 && i <= len(hosts.Known) {
				x = hosts.Known[i-1]
			}
			values = append(values, x)
		}
		if len(values) > 0 && hosts.Validate(values) == nil {
			return manage.Unique(values)
		}
		fmt.Fprintln(c.out, "请输入上方编号，多选时用空格分隔。")
	}
}

const skillHelp = `默认提供全部 6 个 Skill，AI 会按任务选用，无需记住命令。
  evospec-explore     探索共创    一起理清目标和取舍
  evospec-evolve      规格演化    维护产品规格与验收标准
  evospec-change      变更管理    跟踪进度，跨会话接续
  evospec-design      体验设计    做界面、定视觉方向或一起看稿
  evospec-acceptance  成果验收    体验成果，反馈并复验
  evospec-audit       一致性审查  核对实现与规格的差异`

func (c *console) menu() int {
	status := manage.Prepare(manage.Options{Operation: "check"}).Execute()
	enabled, installed, risk := false, false, len(status.Issues) > 0
	var toolStatus []string
	for _, r := range status.Results {
		if r.Object == "guidance" && r.State == "complete" {
			enabled = true
		}
		if r.Object == "skills" && r.State == "complete" {
			installed = true
		}
		if slices.Contains([]string{"conflict", "modified", "shadowed", "truncation", "incomplete", "import_risk"}, r.State) {
			risk = true
		}
		if r.Object == "tools" && r.State != "missing" {
			toolStatus = append(toolStatus, scopeLabel[r.Scope]+" · "+toolLabel[r.Tool]+" "+r.Version+" · "+r.Summary+"  "+r.Path)
		}
	}
	msg, def := "欢迎使用！建议从安装与启用开始", "1"
	switch {
	case risk:
		msg, def = "发现部署差异，建议先检查", "2"
	case enabled:
		msg, def = "项目已有引导，建议检查当前入口", "2"
	case installed:
		msg = "已有可复用 Skill，可直接启用项目"
	case len(toolStatus) > 0:
		msg, def = "已发现可选工具，未安装完整核心或启用项目也能单独使用", "8"
	}
	fmt.Fprintf(c.out, "\nEvoSpec %s  ·  %s\n", resources.Version, msg)
	if status.Observations != nil && status.Observations.Project != "" {
		fmt.Fprintln(c.out, clean(status.Observations.Project))
	}
	for _, line := range manage.Unique(toolStatus) {
		fmt.Fprintln(c.out, clean(line))
	}
	for {
		fmt.Fprintln(c.out, "\n1 安装与启用     2 只读检查       3 安装 Skill\n4 长期安装 CLI   5 更新已有安装   6 停用项目\n7 卸载           8 可选工具       q 退出")
		choice := c.ask("选择操作  [" + def + "]")
		if choice == "" {
			choice = def
		}
		o := manage.Options{}
		switch choice {
		case "1":
			o.Operation = "enable"
		case "2":
			o.Operation = "check"
		case "3":
			o.Operation = "install"
		case "8":
			if code := c.toolMenu(); code >= 0 {
				return code
			}
			continue
		case "4":
			o.Operation = "install"
			o.Object = "cli"
		case "5", "7":
			if choice == "5" {
				o.Operation = "update"
			} else {
				o.Operation = "uninstall"
			}
			selection := "管理目标  1 完整卸载（含受管工具）   2 仅核心 Skill   3 仅 CLI"
			if choice == "5" {
				selection = "管理目标  1 默认组合（含受管工具）   2 仅核心 Skill   3 仅 CLI   4 仅引导"
			}
			obj := c.ask(selection + "   b 返回")
			if obj == "q" {
				return c.cancel(o)
			}
			if obj == "4" && choice == "5" {
				o.Object = "guidance"
			} else if obj == "2" {
				o.Object = "skills"
			} else if obj == "3" {
				o.Object = "cli"
			} else if obj != "1" && obj != "" {
				continue
			}
		case "6":
			o.Operation = "disable"
		case "q":
			return c.cancel(o)
		default:
			continue
		}
		if o.Object != "cli" {
			o.Hosts = c.pickHosts(o.Operation != "install" && o.Operation != "enable")
			if o.Hosts == nil {
				return c.cancel(o)
			}
		}
		if choice == "1" || choice == "3" {
			if ok, cancel := c.installChoices(&o, installed, enabled); !ok {
				if cancel {
					return c.cancel(o)
				}
				continue
			}
		} else if (o.Operation == "update" || o.Operation == "uninstall") && o.Object != "cli" && o.Object != "guidance" {
			prompt := "资源范围  1 个人   2 项目"
			if o.Operation == "update" && o.Object == "" {
				prompt += "   3 个人和项目   ↵ 默认个人"
			} else {
				prompt += "   ↵ 默认个人"
			}
			switch c.ask(prompt + "   b 返回") {
			case "1":
				o.Scopes = []string{hosts.User}
			case "2":
				o.Scopes = []string{hosts.Project}
			case "3":
				if o.Operation == "update" && o.Object == "" {
					o.Scopes = []string{hosts.User, hosts.Project}
				} else {
					continue
				}
			case "":
			case "q":
				return c.cancel(o)
			default:
				continue
			}
		}
		result := c.execute(o, true)
		if result >= 0 {
			return result
		}
	}
}

func (c *console) installChoices(o *manage.Options, installed, enabled bool) (ok, cancel bool) {
	setup := o.Operation == "enable"
	fmt.Fprintln(c.out, "\n"+skillHelp)
	fmt.Fprintln(c.out, "\n你希望在哪里安装 Skill？")
	fmt.Fprintln(c.out, "  1 个人级（推荐）  多个项目可复用，不会自动启用其他项目")
	fmt.Fprintln(c.out, "  2 项目级          仅写入当前项目，可随仓库共享，不修改个人配置")
	defScope := "1"
	if setup {
		fmt.Fprintln(c.out, "  3 仅启用项目，不安装 Skill")
		if installed {
			fmt.Fprintln(c.out, "  4 优先复用现有 Skill，缺少时补装到个人目录")
			defScope = "4"
		}
	}
	scope := c.ask("安装范围 [" + defScope + "]   b 返回   q 取消")
	if scope == "" {
		scope = defScope
	}
	switch scope {
	case "1":
		o.Scopes = []string{hosts.User}
		if setup {
			fmt.Fprintln(c.out, "个人级安装包含 EvoSpec 管理程序，可在终端管理安装和更新。")
			o.PersonalCLI = true
		}
	case "2":
		o.Scopes = []string{hosts.Project}
	case "3":
		if !setup {
			return false, false
		}
		o.Object = "guidance"
	case "4":
		if !setup || !installed {
			return false, false
		}
	case "q":
		return false, true
	default:
		return false, false
	}
	if setup && (scope == "1" || scope == "2") && !enabled {
		fmt.Fprintln(c.out, "\n启用后，AI 会在本项目中使用 EvoSpec。项目将增加简短索引和 evospec/guidance.md。")
		switch c.ask("同时启用当前项目？  [1] 启用   2 暂不启用   b 返回   q 取消") {
		case "1", "":
		case "2":
			o.Operation = "install"
		case "q":
			return false, true
		default:
			return false, false
		}
	}

	return true, false
}

func (c *console) execute(o manage.Options, menu bool) int {
	requestedDiff := o.Diff
	preserved := make(map[string]bool)
	confirmTools := c.interactive && o.Object == "tools" && len(o.Tools) == 0 && (o.Operation == "install" || o.Operation == "uninstall")
	if c.interactive && o.Operation != "check" {
		o.Diff = true
	}
	for {
		p := manage.Prepare(o)
		if o.DryRun || o.Operation == "check" && !c.interactive {
			return c.finish(o, p.Execute())
		}
		plan := p.Preview()
		if c.interactive && plan.Status != "failed" {
			again := false
			for _, issue := range slices.Concat(plan.Issues, plan.Optional) {
				switch {
				case issue.Code == "TARGET_REQUIRED" && len(o.Hosts) == 0 && slices.Contains(issue.Options, hosts.Codex):
					o.Hosts = c.pickHosts(false)
					if o.Hosts == nil {
						return c.cancel(o)
					}
					again = true
				case issue.Code == "TARGET_REQUIRED" && o.Project == "" && issue.Path == "" && strings.Contains(issue.Impact, "项目根"):
					o.Project = c.ask("输入项目根的完整路径，q 取消")
					if o.Project == "q" || o.Project == "" {
						return c.cancel(o)
					}
					again = true
				case issue.Code == "TOOL_REQUIRED":
					if !c.selectTools(&o, resources.ToolNames, false) {
						return c.cancel(o)
					}
					again = true
				case issue.Code == "TOOL_SCOPE_REQUIRED":
					o.ToolScope = c.toolScope()
					if o.ToolScope == "" {
						return c.cancel(o)
					}
					again = true
				case issue.Code == "PATH_CHOICE":
					fmt.Fprintln(c.out, "位置  "+clean(issue.Path))
					answer := c.ask("让新终端能直接运行 evospec？  1 添加到个人 PATH   2 保持原配置，用完整路径运行   q 取消")
					if answer == "1" {
						o.Path = "add"
					} else if answer == "2" {
						o.Path = "skip"
					} else {
						return c.cancel(o)
					}
					again = true
				case issue.Approval != "" && !preserved[issue.Approval]:
					for _, res := range plan.Results {
						if res.Path == issue.Path && res.Diff != "" {
							fmt.Fprintln(c.out, "变更受管区块  "+clean(res.Path))
							for _, line := range strings.Split(res.Diff, "\n") {
								fmt.Fprintln(c.out, clean(line))
							}
						}
					}
					fmt.Fprintln(c.out, clean(issue.Path), clean(issue.Impact))
					answer := c.ask("输入 yes 确认此项，或按回车保留，q 取消")
					if answer == "q" {
						return c.cancel(o)
					}
					if answer == "yes" {
						o.Approvals = append(o.Approvals, issue.Approval)
						again = true
					} else {
						preserved[issue.Approval] = true
					}
				}
				if again {
					break
				}
			}
			if again {
				continue
			}
		}
		planned := slices.ContainsFunc(plan.Results, func(r manage.Result) bool { return r.Outcome == "planned" })
		optional := menu && o.Object == "" && (o.Operation == "install" || o.Operation == "enable")
		if (planned || optional && len(o.Tools) > 0) && !o.JSON {
			if !menu && (o.Operation == "enable" || o.Operation == "install") && slices.ContainsFunc(plan.Results, func(r manage.Result) bool { return r.Object == "skills" && r.Outcome == "planned" }) {
				fmt.Fprintln(c.out, skillHelp)
			}
			var details []string
			if !requestedDiff {
				for i := range plan.Results {
					if d := plan.Results[i].Diff; d != "" {
						details = append(details, d)
					}
					plan.Results[i].Diff = ""
				}
			}
			c.print(plan, false)
			if menu || confirmTools {
				extra := ""
				if optional {
					extra = "t 调整工具，"
					if len(o.Tools) == 0 {
						fmt.Fprintln(c.out, "可选工具  未选，之后也能从 8 补装")
						extra = "t 选装工具，"
					}
				}
				confirmation := c.ask("输入 y 执行可完成项，" + extra + "d 查看差异，b 调整，q 取消")
				if confirmation == "d" {
					for _, d := range details {
						for _, line := range strings.Split(d, "\n") {
							fmt.Fprintln(c.out, clean(line))
						}
					}
					confirmation = c.ask("输入 y 执行，" + extra + "b 调整，q 取消")
				}
				switch confirmation {
				case "t":
					if !optional || !c.selectTools(&o, resources.ToolNames, true) {
						return c.cancel(o)
					}
					continue
				case "y", "yes":
				case "b":
					if confirmTools {
						o.Tools = nil
						continue
					}
					return -1
				default:
					return c.cancel(o)
				}
			}
			c.announced = true
		}
		result := p.Execute()
		if !requestedDiff {
			for i := range result.Results {
				result.Results[i].Diff = ""
			}
		}
		return c.finish(o, result)
	}
}

var toolLabel = map[string]string{
	"impact":       resources.ToolLabel("impact"),
	"challenge":    resources.ToolLabel("challenge"),
	"sharpen":      resources.ToolLabel("sharpen"),
	"design-check": resources.ToolLabel("design-check"),
	"review":       resources.ToolLabel("review"),
}

func (c *console) toolScope() string {
	for {
		switch c.ask("工具范围  1 个人   2 项目   q 取消") {
		case "1":
			return hosts.User
		case "2":
			return hosts.Project
		case "q":
			return ""
		}
	}
}

func (c *console) selectTools(o *manage.Options, choices []string, optional bool) bool {
	title := "可选工具"
	if !optional {
		title = map[string]string{"install": "可补装", "update": "可更新", "uninstall": "可移除"}[o.Operation]
	}
	fmt.Fprintln(c.out, title+" · 随附 "+resources.ToolVersion()+" · 只在明确点名时使用")
	for i, key := range choices {
		example := map[string]string{
			"impact":       "改了导出文件名，哪些脚本会读到旧文件？",
			"challenge":    "显示已保存，重新打开后还有最后一笔吗？",
			"sharpen":      "口语化想法说不全，先结合项目翻译并确认再动手",
			"design-check": "多视口只读体检页面对比度、溢出与 AI 模板味信号",
			"review":       "对照决策与验收标准做只读红队复核与测试真实性审计",
		}[key]
		mark := ""
		if slices.Contains(o.Tools, key) {
			mark = "  已选"
		}
		fmt.Fprintf(c.out, "  %d %s    %s%s\n", i+1, toolLabel[key], example, mark)
	}
	prompt := "输入编号，空格多选"
	if optional {
		prompt += "，回车保持，0 清空本次新增选择"
	}
	for {
		input := c.ask(prompt + "，q 取消")
		if input == "q" {
			return false
		}
		if optional && input == "" {
			return true
		}
		if optional && input == "0" {
			o.Tools = nil
			return true
		}
		var selected []string
		for _, n := range strings.Fields(input) {
			idx, err := strconv.Atoi(n)
			if err != nil || idx < 1 || idx > len(choices) {
				selected = nil
				break
			}
			selected = append(selected, choices[idx-1])
		}
		if len(selected) > 0 {
			o.Tools = manage.Unique(selected)
			return true
		}
		fmt.Fprintln(c.out, "请选择列表中的编号。")
	}
}

func (c *console) toolMenu() int {
	o := manage.Options{Operation: "check", Object: "tools", Hosts: c.pickHosts(false)}
	if o.Hosts == nil {
		return c.cancel(o)
	}
	scope := c.toolScope()
	if scope == "" {
		return c.cancel(o)
	}
	o.Scopes = []string{scope}
	if scope == hosts.Project {
		if env, err := hosts.Detect(""); err == nil && env.Project == "" {
			o.Project = c.ask("输入项目根的完整路径，q 取消")
			if o.Project == "" || o.Project == "q" {
				return c.cancel(o)
			}
		}
	}
	r := manage.Prepare(o).Execute()
	c.print(r, true)
	if r.Status != "success" {
		return r.ExitCode()
	}
	for {
		switch c.ask("选择操作  1 补装   2 更新   3 移除   b 返回   q 取消") {
		case "1":
			o.Operation = "install"
		case "2":
			o.Operation = "update"
		case "3":
			o.Operation = "uninstall"
		case "b":
			return -1
		case "q":
			return c.cancel(o)
		default:
			continue
		}
		var choices []string
		for _, key := range resources.ToolNames {
			for _, item := range r.Results {
				if item.Tool != key {
					continue
				}
				if o.Operation == "install" && item.State == "missing" ||
					o.Operation == "update" && item.State == "outdated" ||
					o.Operation == "uninstall" && item.Ownership == "cli" {
					choices = append(choices, key)
					break
				}
			}
		}
		if len(choices) == 0 {
			fmt.Fprintln(c.out, "当前范围没有适用的工具。")
			continue
		}
		if !c.selectTools(&o, choices, false) {
			return c.cancel(o)
		}
		fmt.Fprintln(c.out, "只处理所选工具，保留其他工具、核心、引导和 CLI。")
		return c.execute(o, true)
	}
}
