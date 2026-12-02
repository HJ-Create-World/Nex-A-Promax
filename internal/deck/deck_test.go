package deck

import (
	"archive/zip"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeckSaveAndStructure(t *testing.T) {
	d := NewDeck()
	d.Add("季度汇报 <Q3>", "营收增长 30%", "重点风险：供应链", "下一步：扩产")
	d.Add("第二页", "要点 A", "要点 B")

	p := filepath.Join(t.TempDir(), "out.pptx")
	if err := d.Save(p); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil { t.Fatal(err) }
	defer f.Close()
	st, err := f.Stat()
	if err != nil { t.Fatal(err) }
	z, err := zip.NewReader(f, st.Size())
	if err != nil { t.Fatalf("not a zip: %v", err) }

	// 必备部件齐全
	want := []string{"[Content_Types].xml", "_rels/.rels", "ppt/presentation.xml",
		"ppt/slides/slide1.xml", "ppt/slides/slide2.xml",
		"ppt/slideMasters/slideMaster1.xml", "ppt/slideLayouts/slideLayout1.xml"}
	for _, w := range want {
		found := false
		for _, zf := range z.File {
			if zf.Name == w { found = true; break }
		}
		if !found { t.Fatalf("missing part: %s", w) }
	}

	// 每个部件 XML 良构（decoder 全量读）
	for _, zf := range z.File {
		if !strings.HasSuffix(zf.Name, ".xml") && !strings.HasSuffix(zf.Name, ".rels") { continue }
		rc, err := zf.Open()
		if err != nil { t.Fatal(err) }
		dec := xml.NewDecoder(rc)
		for {
			_, err = dec.Token()
			if err == io.EOF { break }
			if err != nil { t.Fatalf("%s: bad xml: %v", zf.Name, err) }
		}
		rc.Close()
	}

	// 标题转义生效（<Q3> 不破坏 XML，但解码后原样在文本里）
	rc, _ := z.Open("ppt/slides/slide1.xml")
	raw, _ := io.ReadAll(rc)
	rc.Close()
	if !strings.Contains(string(raw), "&lt;Q3&gt;") { t.Fatal("xml escape missing") }
	if !strings.Contains(string(raw), "营收增长 30%") { t.Fatal("CJK lost") }
}

func TestDeckEmpty(t *testing.T) {
	d := NewDeck()
	if err := d.Save(filepath.Join(t.TempDir(), "x.pptx")); err == nil {
		t.Fatal("want error for empty deck")
	}
}
