package manage

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"evospec/internal/hosts"
	"evospec/resources"
)

func TestIndependentSkillLifecycle(t *testing.T) {
	home, root := fixture(t)
	dir := filepath.Join(home, ".agents", "skills")
	o := codex("install", root)
	o.Skills = "domain,evospec-domain"
	o.AutoExplore = "on"
	o.Diff = true
	domain := "evospec-domain"
	business := "evospec-business"
	preview := expect(t, Prepare(o).Preview(), "success", false)
	if hosts.Exists(dir) || !slices.Equal(preview.Results[0].TargetSelection.AutoExplore, []string{domain}) {
		t.Fatal(preview)
	}
	expect(t, Prepare(o).Execute(), "success", true)
	entry := filepath.Join(dir, domain, "SKILL.md")
	natural := read(t, entry)
	if !hosts.Exists(filepath.Join(dir, domain, "references", "shared", "exploration.md")) || hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatal("not independent")
	}
	expect(t, Prepare(o).Execute(), "success", false)
	o.Skills = "core,business"
	o.AutoExplore = ""
	r := expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Results[0].Selection.Skills) != 7 || !slices.Equal(r.Results[0].Selection.AutoExplore, []string{domain}) || !bytes.Equal(natural, read(t, entry)) {
		t.Fatal(r)
	}
	check := codex("check", root)
	check.Object = "skills"
	check.Scopes = []string{hosts.User}
	r = expect(t, Prepare(check).Execute(), "success", false)
	if len(r.Warnings) > 0 || r.Results[0].State != "complete" || !slices.Contains(r.Results[0].Selection.Skills, business) {
		t.Fatal(r)
	}
	r = expect(t, Prepare(codex("enable", root)).Execute(), "success", true)
	if len(r.Results[0].Selection.Skills) != 7 || hosts.Exists(filepath.Join(root, ".agents")) {
		t.Fatal(r)
	}
	expect(t, Prepare(codex("update", root)).Execute(), "success", false)
	r = expect(t, Prepare(Options{Operation: "disable", Project: root}).Execute(), "success", true)
	if !strings.Contains(strings.Join(r.Warnings, " "), domain) || !bytes.Equal(natural, read(t, entry)) {
		t.Fatal(r)
	}
	o.Skills = "domain"
	o.AutoExplore = "off"
	r = expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Results[0].Selection.AutoExplore) != 0 || bytes.Equal(natural, read(t, entry)) {
		t.Fatal("still opted in", r)
	}
	o.Operation = "uninstall"
	o.AutoExplore = ""
	expect(t, Prepare(o).Execute(), "action_required", false, "SHARED_ENTRY")
	o.Hosts = append(o.Hosts, hosts.Cursor)
	r = expect(t, Prepare(o).Execute(), "success", true)
	if r.Results[0].State != "complete" || hosts.Exists(entry) || !hosts.Exists(filepath.Join(dir, business)) {
		t.Fatal(r)
	}
	expect(t, Prepare(o).Execute(), "success", false)
	o.Skills = "core"
	r = expect(t, Prepare(o).Execute(), "success", true)
	if !slices.Equal(r.Results[0].Selection.Skills, []string{business}) {
		t.Fatal(r)
	}
	save(t, filepath.Join(dir, "other", "file"), []byte("mine"))
	o.Skills = "exploration"
	r = expect(t, Prepare(o).Execute(), "success", true)
	if r.Results[0].State != "missing" || hosts.Exists(filepath.Join(dir, selectionFile)) || !hosts.Exists(filepath.Join(dir, "other", "file")) {
		t.Fatal(r)
	}
}

func TestMissingSelectedSkillAndStaleScope(t *testing.T) {
	home, root := fixture(t)
	dir := filepath.Join(home, ".agents", "skills")
	o := codex("install", root)
	o.Skills = "trace"
	o.AutoExplore = "on"
	expect(t, Prepare(o).Execute(), "success", true)
	if err := os.RemoveAll(filepath.Join(dir, "evospec-trace")); err != nil {
		t.Fatal(err)
	}
	r := expect(t, Prepare(codex("check", root)).Execute(), "success", false)
	if r.Results[0].State != "incomplete" || !strings.Contains(r.Results[0].Summary, "缺少 evospec-trace") {
		t.Fatal(r)
	}
	o = codex("update", root)
	r = expect(t, Prepare(o).Execute(), "action_required", false, "SKILLS_INCOMPLETE")
	o.Approvals = []string{r.Issues[0].Approval}
	o.AutoExplore = "off"
	expect(t, Prepare(o).Execute(), "action_required", false, "APPROVAL_STALE")
	o.AutoExplore = ""
	r = expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Results[0].Selection.Skills) != 1 || !slices.Equal(r.Results[0].Selection.AutoExplore, []string{"evospec-trace"}) || hosts.Exists(filepath.Join(dir, "evospec-change")) {
		t.Fatal(r)
	}
}

func TestSelectionProtectsOwnership(t *testing.T) {
	home, root := fixture(t)
	dir := filepath.Join(home, ".agents", "skills")
	receipt := filepath.Join(dir, selectionFile)
	o := codex("install", root)
	o.Skills = "product"
	expect(t, Prepare(o).Execute(), "success", true)
	original := read(t, receipt)
	o.Skills = "data"
	p := Prepare(o)
	save(t, receipt, append(original, '!'))
	expect(t, p.Execute(), "failed", false, "WRITE_FAILED")
	if hosts.Exists(filepath.Join(dir, "evospec-data")) {
		t.Fatal("stale plan")
	}
	for _, raw := range [][]byte{
		append(original, '!'),
		(Selection{[]string{"../other"}, []string{}}).encode(),
		(Selection{[]string{"evospec-product"}, []string{"evospec-product"}}).encode(),
		(Selection{[]string{"evospec-change"}, []string{}}).encode(),
		(Selection{[]string{"evospec-product", "evospec-product"}, []string{}}).encode(),
	} {
		save(t, receipt, raw)
		expect(t, Prepare(o).Execute(), "action_required", false, "SELECTION_CONFLICT")
		expect(t, Prepare(Options{Operation: "uninstall", Object: "skills", Project: root}).Execute(), "action_required", false, "SELECTION_CONFLICT")
		if !bytes.Equal(read(t, receipt), raw) || !hosts.Exists(filepath.Join(dir, "evospec-product")) {
			t.Fatal("overwrote conflict")
		}
	}
	if err := os.Remove(receipt); err != nil {
		t.Fatal(err)
	}
	expect(t, Prepare(o).Execute(), "action_required", false, "SELECTION_CONFLICT")
	save(t, receipt, original)
	p = Prepare(o)
	save(t, filepath.Join(dir, "evospec-product", "references", "shared", "retention.md"), []byte("mine"))
	expect(t, p.Execute(), "failed", false, "WRITE_FAILED")
	expect(t, Prepare(o).Execute(), "action_required", false, "OWNERSHIP_UNKNOWN")
}

func TestSelectionScopesAndVersions(t *testing.T) {
	home, root := fixture(t)
	o := codex("install", root)
	o.Skills = "history"
	o.AutoExplore = "on"
	expect(t, Prepare(o).Execute(), "success", true)
	o.Scopes = []string{hosts.Project}
	o.AutoExplore = ""
	expect(t, Prepare(o).Execute(), "success", true)
	check := expect(t, Prepare(codex("check", root)).Execute(), "success", false)
	if !strings.Contains(strings.Join(check.Warnings, " "), "使用条件不同") {
		t.Fatal(check)
	}
	enable := codex("enable", root)
	enable.Skills = "domain"
	expect(t, Prepare(enable).Execute(), "partial", true, "TARGET_REQUIRED")
	if hosts.Exists(filepath.Join(root, ".agents", "skills", "evospec-domain")) || hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-domain")) {
		t.Fatal("expanded unscoped selection")
	}
	enable.Scopes = []string{hosts.Project}
	expect(t, Prepare(enable).Execute(), "success", true)
	if !hosts.Exists(filepath.Join(root, ".agents", "skills", "evospec-domain")) || hosts.Exists(filepath.Join(home, ".agents", "skills", "evospec-domain")) {
		t.Fatal("wrong selection")
	}
}

func TestSelectionGroupsAndUpdate(t *testing.T) {
	home, root := fixture(t)
	o := codex("install", root)
	o.Skills = "exploration"
	o.AutoExplore = "on"
	r := expect(t, Prepare(o).Execute(), "success", true)
	if !slices.Equal(r.Results[0].Selection.Skills, resources.Exploration) || !slices.Equal(r.Results[0].Selection.AutoExplore, resources.Exploration) {
		t.Fatal(r)
	}
	o.Skills = "all"
	o.AutoExplore = ""
	r = expect(t, Prepare(o).Execute(), "success", true)
	if !slices.Equal(r.Results[0].Selection.Skills, resources.Names) || !slices.Equal(r.Results[0].Selection.AutoExplore, resources.Exploration) {
		t.Fatal(r)
	}
	core := filepath.Join(home, ".agents", "skills", "evospec-change", "SKILL.md")
	before := read(t, core)
	o = codex("update", root)
	o.AutoExplore = "off"
	r = expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Results[0].Selection.AutoExplore) != 0 || !bytes.Equal(before, read(t, core)) {
		t.Fatal(r)
	}
	expect(t, Prepare(o).Execute(), "success", false)
}

func TestMissingRecordIsNotALegacyInstall(t *testing.T) {
	home, root := fixture(t)
	dir := filepath.Join(home, ".agents", "skills")
	expect(t, Prepare(codex("install", root)).Execute(), "success", true)
	if err := os.Remove(filepath.Join(dir, selectionFile)); err != nil {
		t.Fatal(err)
	}
	r := expect(t, Prepare(codex("check", root)).Execute(), "success", false)
	if r.Results[0].State != "conflict" || !strings.Contains(r.Results[0].Summary, selectionFile) {
		t.Fatalf("assumed a valid selection after losing the record: %s", r.Results[0].Summary)
	}
	for _, op := range []string{"install", "update", "uninstall"} {
		expect(t, Prepare(codex(op, root)).Execute(), "action_required", false, "SELECTION_CONFLICT")
	}
}

func TestAutoExplorePreservesCoreOnlySelection(t *testing.T) {
	_, root := fixture(t)
	for _, scope := range []string{hosts.User, hosts.Project} {
		o := codex("install", root)
		o.Scopes, o.Skills = []string{scope}, "core"
		expect(t, Prepare(o).Execute(), "success", true)
		o.Skills, o.AutoExplore = "", "on"
		for _, op := range []string{"install", "update"} {
			o.Operation = op
			r := expect(t, Prepare(o).Execute(), "success", false)
			w := strings.Join(r.Warnings, " ")
			if !strings.Contains(w, "未选择专业") || !strings.Contains(w, "--scope "+scope) ||
				!strings.Contains(w, "--dry-run") || !slices.Equal(r.Results[0].Selection.Skills, resources.Core) {
				t.Fatalf("core-only scope: %v", r.Warnings)
			}
		}
	}
}

func TestInferredHostExplainsSharedOptInAndScopedOptOut(t *testing.T) {
	home, root := fixture(t)
	t.Setenv("CODEX_THREAD_ID", "test")
	o := Options{Operation: "enable", Project: root, Scopes: []string{hosts.Project}, Skills: "domain,trace", AutoExplore: "on"}
	proj := filepath.Join(root, ".agents", "skills")
	user := filepath.Join(home, ".agents", "skills")
	pre := expect(t, Prepare(o).Preview(), "success", false)
	if hosts.Exists(proj) || hosts.Exists(user) {
		t.Fatal("preview changed an installation")
	}
	wantShared := func(r Report) {
		t.Helper()
		if !slices.ContainsFunc(r.Warnings, func(w string) bool {
			return strings.Contains(w, proj) && strings.Contains(w, hosts.Codex) && strings.Contains(w, hosts.Cursor)
		}) {
			t.Errorf("shared effect of implicit host not reported: %v", r.Warnings)
		}
	}
	wantShared(pre)
	wantShared(expect(t, Prepare(o).Execute(), "success", true))
	disable := Options{Operation: "disable", Project: root}
	r := expect(t, Prepare(disable).Execute(), "success", true)
	if !slices.ContainsFunc(r.Warnings, func(w string) bool {
		return strings.Contains(w, proj) && strings.Contains(w, "--scope project") &&
			strings.Contains(w, "--skills evospec-domain,evospec-trace") && strings.Contains(w, "--auto-explore off")
	}) {
		t.Errorf("opt-out must retain the original scope and names: %v", r.Warnings)
	}
	o.Operation, o.AutoExplore = "install", "off"
	r = expect(t, Prepare(o).Execute(), "success", true)
	if len(r.Results) != 1 || r.Results[0].Path != proj || len(r.Results[0].Selection.AutoExplore) != 0 ||
		len(r.Results[0].Selection.Skills) != 2 || hosts.Exists(user) || hosts.Exists(filepath.Join(root, "AGENTS.md")) {
		t.Fatalf("changed unrelated state while closing opt-in: %+v", r)
	}
}

func TestDisableDoesNotSuggestReinstallingUnverifiedSkills(t *testing.T) {
	_, root := fixture(t)
	o := codex("enable", root)
	o.Scopes, o.Skills, o.AutoExplore = []string{hosts.Project}, "domain,metrics", "on"
	expect(t, Prepare(o).Execute(), "success", true)
	dir := filepath.Join(root, ".agents", "skills")
	missing := filepath.Join(dir, "evospec-domain")
	if err := os.RemoveAll(missing); err != nil {
		t.Fatal(err)
	}
	checkWarning := func(r Report) {
		t.Helper()
		w := strings.Join(r.Warnings, " ")
		if !strings.Contains(w, dir) || !strings.Contains(w, "自然使用") ||
			!strings.Contains(w, "check skills --scope project") || strings.Contains(w, "install skills") {
			t.Errorf("expected a read-only check of the original location: %v", r.Warnings)
		}
	}
	disable := Options{Operation: "disable", Project: root}
	checkWarning(expect(t, Prepare(disable).Preview(), "success", false))
	edited := filepath.Join(dir, "evospec-metrics", "SKILL.md")
	save(t, edited, []byte("local edit"))
	checkWarning(expect(t, Prepare(disable).Execute(), "success", true))
	if hosts.Exists(missing) || string(read(t, edited)) != "local edit" {
		t.Fatal("disable touched the skills")
	}
}
