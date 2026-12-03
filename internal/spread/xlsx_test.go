package spread

import (
	"path/filepath"
	"testing"
)

func TestXLSXRoundTrip(t *testing.T) {
	in := &Table{
		Headers: []string{"位号", "物料", "值"},
		Rows: [][]string{
			{"R1", "C-0402-10K", "10kΩ"},
			{"C2", "C-0402-100N", "100nF"},
		},
	}
	p := filepath.Join(t.TempDir(), "bom.xlsx")
	if err := WriteXLSX(in, p); err != nil {
		t.Fatal(err)
	}
	out, err := ReadXLSX(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Headers) != 3 || out.Headers[0] != "位号" {
		t.Fatalf("headers = %v", out.Headers)
	}
	if len(out.Rows) != 2 || out.Rows[1][2] != "100nF" {
		t.Fatalf("rows = %v", out.Rows)
	}

	// ragged 行：短行补空、长行截断
	in2 := &Table{Headers: []string{"a", "b", "c"}, Rows: [][]string{{"1"}, {"1", "2", "3", "4"}}}
	p2 := filepath.Join(t.TempDir(), "ragged.xlsx")
	if err := WriteXLSX(in2, p2); err != nil {
		t.Fatal(err)
	}
	out2, err := ReadXLSX(p2)
	if err != nil {
		t.Fatal(err)
	}
	if len(out2.Rows[0]) != 3 || out2.Rows[0][1] != "" || len(out2.Rows[1]) != 3 {
		t.Fatalf("ragged rows = %v", out2.Rows)
	}

	// 空表报错
	if err := WriteXLSX(nil, filepath.Join(t.TempDir(), "nil.xlsx")); err == nil {
		t.Fatal("want error for nil table")
	}
}