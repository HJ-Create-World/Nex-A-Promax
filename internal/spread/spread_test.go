package spread

import (
	"strings"
	"testing"
)

const oldCSV = `PartNo,Description,Qty
A-100,Capacitor 10uF,50
B-200,Resistor 1k,100
C-300,Inductor 22uH,20
`

const newCSV = `PartNo,Description,Qty
A-100,Capacitor 10uF,80
B-200,Resistor 1k,100
D-400,Diode 1N4148,30
`

func TestParseCSV(t *testing.T) {
	tbl, err := ParseCSV(oldCSV)
	if err != nil {
		t.Fatal(err)
	}
	if len(tbl.Headers) != 3 || len(tbl.Rows) != 3 {
		t.Fatalf("parse: %d %d", len(tbl.Headers), len(tbl.Rows))
	}
}

func TestDiffBOM(t *testing.T) {
	old, _ := ParseCSV(oldCSV)
	nw, _ := ParseCSV(newCSV)
	changes := DiffBOM(old, nw, []string{"PartNo"})
	adds, mods, dels := 0, 0, 0
	var modChange *Change
	for i := range changes {
		switch changes[i].Kind {
		case Added:
			adds++
		case Modified:
			mods++
			modChange = &changes[i]
		case Removed:
			dels++
		}
	}
	if adds != 1 || mods != 1 || dels != 1 {
		t.Fatalf("counts: +%d ~%d -%d", adds, mods, dels)
	}
	if modChange == nil || len(modChange.FieldDiffs) != 1 {
		t.Fatalf("mod: %+v", modChange)
	}
	fd := modChange.FieldDiffs[0]
	if fd.Column != "Qty" || fd.Before != "50" || fd.After != "80" {
		t.Fatalf("field: %+v", fd)
	}
}

func TestDiffNoKeyUsesAllColumns(t *testing.T) {
	old, _ := ParseCSV(oldCSV)
	nw, _ := ParseCSV(oldCSV) // 相同
	changes := DiffBOM(old, nw, nil)
	if len(changes) != 0 {
		t.Fatalf("identical tables should have no changes: %+v", changes)
	}
}

func TestRenderDiff(t *testing.T) {
	old, _ := ParseCSV(oldCSV)
	nw, _ := ParseCSV(newCSV)
	md := RenderDiff(DiffBOM(old, nw, []string{"PartNo"}))
	if !strings.Contains(md, "+1") || !strings.Contains(md, "~1") || !strings.Contains(md, "-1") {
		t.Fatalf("summary line: %s", md)
	}
	if !strings.Contains(md, "+ D-400") || !strings.Contains(md, "- C-300") || !strings.Contains(md, "Qty \"50\"→\"80\"") {
		t.Fatalf("body: %s", md)
	}
}

func TestParseTSV(t *testing.T) {
	tbl, err := ParseTSV("a\tb\n1\t2")
	if err != nil {
		t.Fatal(err)
	}
	if tbl.Headers[0] != "a" || tbl.Rows[0][1] != "2" {
		t.Fatalf("tsv: %+v", tbl)
	}
}
