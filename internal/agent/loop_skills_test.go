package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hj/nex-a-promax/internal/skills"
	"github.com/hj/nex-a-promax/internal/provider"
)

func TestLoopSkillsInjectionAndLoad(t *testing.T) {
	work := t.TempDir()
	dir := filepath.Join(work, ".nex-a", "skills")
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "s.md"), []byte("---\nname: helper\ndescription: a helper skill\n---\nSKILL FULL CONTENT 42\n"), 0o644)

	st := skills.NewStore(work)
	if err := st.SetEnabled("helper", true); err != nil {
		t.Fatal(err)
	}
	l := &Loop{tools: fakeExec{}, Skills: st}

	// defs：builtin 1 + load_skill 1
	if defs := l.mergedToolDefs(); len(defs) != 2 {
		t.Fatalf("want 2 defs, got %d", len(defs))
	}
	// 注入块
	if ctx := l.skillsContext(); !strings.Contains(ctx, "helper") {
		t.Fatalf("context: %q", ctx)
	}
	// load_skill 路由
	c := provider.WireToolCall{}
	c.Function.Name = "load_skill"
	c.Function.Arguments = `{"name":"helper"}`
	out, err := l.executeWithApproval(context.Background(), "tab1", c)
	if err != nil || !strings.Contains(out, "SKILL FULL CONTENT 42") {
		t.Fatalf("load: %v %q", err, out)
	}
	// 不存在的技能 → 优雅错误文本
	c2 := provider.WireToolCall{}
	c2.Function.Name = "load_skill"
	c2.Function.Arguments = `{"name":"ghost"}`
	out2, err2 := l.executeWithApproval(context.Background(), "tab1", c2)
	if err2 != nil || !strings.Contains(out2, "skill error") {
		t.Fatalf("ghost: %v %q", err2, out2)
	}
}
