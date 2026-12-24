package main

import (
	"fmt"
	"slices"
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
	if env, err := hosts.Detect(""); err == nil {
		if current := env.Suggested(); len(current) > 0 {
			fmt.Fprintln(c.out, "检测到的宿主线索  "+hosts.CSV(current))
		}
	}
	for {
		prompt := "宿主  1 Codex   2 Claude Code   3 Cursor  可用空格多选"
		if optional {
			prompt += "   ↵ 全部相关入口"
		}
		input := c.ask(prompt + "   q 取消")
		if input == "" && optional {
			return []string{}
		}
		if input == "q" {
			return nil
		}
		var values []string
		for _, x := range strings.Fields(strings.ReplaceAll(input, ",", " ")) {
			values = append(values, map[string]string{"1": hosts.Codex, "2": hosts.Claude, "3": hosts.Cursor, hosts.Codex: hosts.Codex, hosts.Claude: hosts.Claude, hosts.Cursor: hosts.Cursor}[x])
		}
		if len(values) > 0 && hosts.Validate(values) == nil {
			return manage.Unique(values)
		}
		fmt.Fprintln(c.out, "请选择列出的宿主。")
	}
}

func (c *console) pickSkills(o *manage.Options) bool {
	prompt := "能力  ↵ 首装全部、已有保留   1 全部 13 项   2 核心 5 项   3 专业 8 项   4 自选   q 取消"
	if o.Operation == "uninstall" {
		prompt = "移除  ↵ 全部已装项   1 全部   2 核心   3 专业   4 自选   q 取消"
	}
	for {
		switch c.ask(prompt) {
		case "":
			return true
		case "1":
			o.Skills = "all"
		case "2":
			o.Skills = "core"
		case "3":
			o.Skills = "exploration"
		case "4":
			fmt.Fprintln(c.out, "核心  explore 共创 · evolve 规格 · change 变更 · acceptance 验收 · audit 审查")
			fmt.Fprintln(c.out, "专业  business 业务 · domain 领域 · product 产品 · architecture 架构 · data 数据 · metrics 指标 · trace 执行 · history 历史")
			o.Skills = c.ask("用英文名，逗号分隔   q 取消")
			if o.Skills == "q" {
				return false
			}
		case "q":
			return false
		default:
			continue
		}
		names, err := manage.SkillNames(o.Skills)
		if err != nil {
			fmt.Fprintln(c.out, clean(err.Error()))
			o.Skills = ""
			continue
		}
		if o.Operation != "uninstall" && slices.ContainsFunc(names, func(n string) bool { return slices.Contains(resources.Exploration, n) }) {
			for {
				switch c.ask("所选专业项在未启用或无项目时按意图使用   ↵ 保留、新增默认关   1 开   2 关   q 取消") {
				case "":
				case "1":
					o.AutoExplore = "on"
				case "2":
					o.AutoExplore = "off"
				case "q":
					return false
				default:
					continue
				}
				break
			}
		}
		return true
	}
}

func (c *console) menu() int {
	status := manage.Prepare(manage.Options{Operation: "check"}).Execute()
	enabled, installed, risk := false, false, len(status.Issues) > 0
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
	}
	msg, def := "从启用项目开始", "1"
	switch {
	case risk:
		msg, def = "发现部署差异，建议先检查", "2"
	case enabled:
		msg, def = "项目已有引导，建议检查当前入口", "2"
	case installed:
		msg = "已有可复用 Skill，可直接启用项目"
	}
	fmt.Fprintf(c.out, "\nEvoSpec %s  ·  %s\n", resources.Version, msg)
	if status.Observations != nil && status.Observations.Project != "" {
		fmt.Fprintln(c.out, clean(status.Observations.Project))
	}
	for {
		fmt.Fprintln(c.out, "\n1 启用项目       2 只读检查       3 安装 Skill\n4 长期安装 CLI   5 更新已有安装   6 停用项目\n7 卸载           q 退出")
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
			o.Object = "skills"
		case "4":
			o.Operation = "install"
			o.Object = "cli"
		case "5", "7":
			if choice == "5" {
				o.Operation = "update"
			} else {
				o.Operation = "uninstall"
			}
			selection := "管理目标  1 默认组合   2 仅 Skill   3 仅 CLI"
			if choice == "5" {
				selection += "   4 仅引导"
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
		if o.Object != "cli" && o.Object != "guidance" && o.Operation != "disable" && o.Operation != "check" {
			prompt := "资源范围  1 个人   2 项目"
			if o.Operation == "enable" {
				prompt += "   ↵ 自动复用   3 仅引导"
			} else if o.Operation == "update" && o.Object == "" {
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
				} else if o.Operation == "enable" {
					o.Object = "guidance"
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
		if o.Operation == "enable" && o.Object == "" || o.Object == "skills" && (o.Operation == "install" || o.Operation == "uninstall") {
			if !c.pickSkills(&o) {
				return c.cancel(o)
			}
		}
		result := c.execute(o, true)
		if result >= 0 {
			return result
		}
	}
}

func (c *console) execute(o manage.Options, menu bool) int {
	requestedDiff := o.Diff
	preserved := make(map[string]bool)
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
			for _, issue := range plan.Issues {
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
				case issue.Code == "PATH_CHOICE":
					fmt.Fprintln(c.out, "位置  "+clean(issue.Path))
					answer := c.ask("路径  1 追加用户 PATH   2 跳过，保留完整路径   q 取消")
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
		if planned && !o.JSON {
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
			if menu {
				confirmation := c.ask("输入 y 执行可完成项，d 查看差异，b 调整，其他取消")
				if confirmation == "d" {
					for _, d := range details {
						for _, line := range strings.Split(d, "\n") {
							fmt.Fprintln(c.out, clean(line))
						}
					}
					confirmation = c.ask("输入 y 执行，b 调整，其他取消")
				}
				switch confirmation {
				case "y", "yes":
				case "b":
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
