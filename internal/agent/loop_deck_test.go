package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoopMakeDeck(t *testing.T) {
	out := t.TempDir()
	l := &Loop{tools: fakeExec{}, DeckOutDir: out}

	// defs 里有 make_pptx
	found := false
	for _, d := range l.mergedToolDefs() {
		if d.Name == "make_pptx" { found = true }
	}
	if !found { t.Fatal("make_pptx not in defs") }

	outMsg, err := l.routeExecute(context.Background(), "t", "make_pptx",
		`{"title":"Q3 Review","bullets":["revenue up","risk: supply"],"filename":"q3 review"}`)
	if err != nil { t.Fatal(err) }
	if !strings.Contains(outMsg, "q3-review.pptx") { t.Fatalf("msg: %s", outMsg) }
	// 文件真实生成
	if _, err := os.Stat(filepath.Join(out, "q3-review.pptx")); err != nil {
		t.Fatal(err)
	}

	// 参数校验
	if _, err := l.routeExecute(context.Background(), "t", "make_pptx", `{"title":"","bullets":["x"]}`); err == nil {
		t.Fatal("want title error")
	}
	if _, err := l.routeExecute(context.Background(), "t", "make_pptx", `{"title":"t","bullets":[]}`); err == nil {
		t.Fatal("want bullets error")
	}
	// nil DeckOutDir
	l2 := &Loop{tools: fakeExec{}}
	if _, err := l2.routeExecute(context.Background(), "t", "make_pptx", `{"title":"t","bullets":["x"]}`); err == nil {
		t.Fatal("want not configured")
	}
	// defs 不含 make_pptx（未配置）
	for _, d := range l2.mergedToolDefs() {
		if d.Name == "make_pptx" { t.Fatal("make_pptx should not be in defs") }
	}
}
