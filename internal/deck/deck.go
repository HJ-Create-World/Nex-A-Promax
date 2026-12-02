// Package deck 纯 Go 最小 .pptx 生成器（M3-W3 PPT 引擎，无外部依赖）。
// 生成 PowerPoint 可打开的最小 OOXML 包：母版/版式/幻灯片/文本占位。
package deck

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Slide 一页：标题 + 要点
type Slide struct {
	Title   string
	Bullets []string
}

// Deck 演示文稿
type Deck struct {
	Slides []Slide
}

// NewDeck 空演示文稿
func NewDeck() *Deck { return &Deck{} }

// Add 加一页
func (d *Deck) Add(title string, bullets ...string) {
	d.Slides = append(d.Slides, Slide{Title: title, Bullets: bullets})
}

// xmlEsc XML 转义
func xmlEsc(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

// Save 写 .pptx（zip 容器）
func (d *Deck) Save(path string) error {
	if len(d.Slides) == 0 {
		return fmt.Errorf("deck has no slides")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	z := zip.NewWriter(f)
	write := func(name, body string) error {
		w, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write([]byte(body))
		return err
	}

	// [Content_Types].xml
	ct := new(strings.Builder)
	ct.WriteString(XMLHDR)
	ct.WriteString("<Types xmlns=\"http://schemas.openxmlformats.org/package/2006/content-types\">")
	ct.WriteString("<Default Extension=\"rels\" ContentType=\"application/vnd.openxmlformats-package.relationships+xml\"/>")
	ct.WriteString("<Default Extension=\"xml\" ContentType=\"application/xml\"/>")
	ct.WriteString("<Override PartName=\"/ppt/presentation.xml\" ContentType=\"application/vnd.openxmlformats-officedocument.presentationml.presentation.main+xml\"/>")
	for i := range d.Slides {
		fmt.Fprintf(ct, "<Override PartName=\"/ppt/slides/slide%d.xml\" ContentType=\"application/vnd.openxmlformats-officedocument.presentationml.slide+xml\"/>", i+1)
	}
	ct.WriteString("<Override PartName=\"/ppt/slideMasters/slideMaster1.xml\" ContentType=\"application/vnd.openxmlformats-officedocument.presentationml.slideMaster+xml\"/>")
	ct.WriteString("<Override PartName=\"/ppt/slideLayouts/slideLayout1.xml\" ContentType=\"application/vnd.openxmlformats-officedocument.presentationml.slideLayout+xml\"/>")
	ct.WriteString("</Types>")
	if err := write("[Content_Types].xml", ct.String()); err != nil {
		return err
	}

	// _rels/.rels
	if err := write("_rels/.rels", RELS_PKG); err != nil {
		return err
	}

	// ppt/presentation.xml
	pres := new(strings.Builder)
	pres.WriteString(XMLHDR)
	pres.WriteString("<p:presentation xmlns:p=\"http://schemas.openxmlformats.org/presentationml/2006/main\" xmlns:r=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships\">")
	pres.WriteString("<p:sldIdLst>")
	for i := range d.Slides {
		fmt.Fprintf(pres, "<p:sldId id=\"%d\" r:id=\"rId%d\"/>", 256+i, i+2)
	}
	pres.WriteString("</p:sldIdLst>")
	pres.WriteString("<p:sldSz cx=\"12192000\" cy=\"6858000\"/><p:notesSz cx=\"6858000\" cy=\"9144000\"/></p:presentation>")
	if err := write("ppt/presentation.xml", pres.String()); err != nil {
		return err
	}

	// ppt/_rels/presentation.xml.rels
	pr := new(strings.Builder)
	pr.WriteString(XMLHDR)
	pr.WriteString("<Relationships xmlns=\"http://schemas.openxmlformats.org/package/2006/relationships\">")
	for i := range d.Slides {
		fmt.Fprintf(pr, "<Relationship Id=\"rId%d\" Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide\" Target=\"slides/slide%d.xml\"/>", i+2, i+1)
	}
	fmt.Fprintf(pr, "<Relationship Id=\"rId%d\" Type=\"http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster\" Target=\"slideMasters/slideMaster1.xml\"/>", len(d.Slides)+2)
	pr.WriteString("</Relationships>")
	if err := write("ppt/_rels/presentation.xml.rels", pr.String()); err != nil {
		return err
	}

	// 每页 slideN.xml + rels
	for i, s := range d.Slides {
		if err := write(fmt.Sprintf("ppt/slides/slide%d.xml", i+1), slideXML(i+1, s)); err != nil {
			return err
		}
		if err := write(fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", i+1), RELS_LAYOUT); err != nil {
			return err
		}
	}

	if err := write("ppt/slideMasters/slideMaster1.xml", MASTER_XML); err != nil {
		return err
	}
	if err := write("ppt/slideMasters/_rels/slideMaster1.xml.rels", RELS_LAYOUT); err != nil {
		return err
	}
	if err := write("ppt/slideLayouts/slideLayout1.xml", LAYOUT_XML); err != nil {
		return err
	}
	if err := write("ppt/slideLayouts/_rels/slideLayout1.xml.rels", RELS_MASTER); err != nil {
		return err
	}
	return z.Close()
}

const XMLHDR = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`

const RELS_PKG = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="ppt/presentation.xml"/>
</Relationships>`

const RELS_LAYOUT = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout" Target="../slideLayouts/slideLayout1.xml"/>
</Relationships>`

const RELS_MASTER = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster" Target="../slideMasters/slideMaster1.xml"/>
</Relationships>`

// slideXML 单页：标题占位（type=title）+ 正文占位（type=body idx=1）要点列表
func slideXML(n int, s Slide) string {
	var b strings.Builder
	b.WriteString(XMLHDR)
	b.WriteString("<p:sld xmlns:p=\"http://schemas.openxmlformats.org/presentationml/2006/main\" xmlns:a=\"http://schemas.openxmlformats.org/drawingml/2006/main\"><p:cSld><p:spTree><p:nvGrpSpPr><p:cNvPr id=\"1\" name=\"\"/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/></p:spTree>")
	fmt.Fprintf(&b, "<p:sp><p:nvSpPr><p:cNvPr id=\"2\" name=\"Title %d\"/><p:cNvSpPr><a:spLocks noGrp=\"1\"/></p:cNvSpPr><p:nvPr><p:ph type=\"title\"/></p:nvPr></p:nvSpPr><p:spPr><a:xfrm><a:off x=\"838200\" y=\"365125\"/><a:ext cx=\"10515600\" cy=\"1325563\"/></a:xfrm><a:prstGeom prst=\"rect\"><a:avLst/></a:prstGeom></p:spPr><p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:r><a:rPr lang=\"zh-CN\" sz=\"4000\" b=\"1\"/><a:t>%s</a:t></a:r></a:p></p:txBody></p:sp>", n, xmlEsc(s.Title))
	var body strings.Builder
	for _, bl := range s.Bullets {
		body.WriteString(fmt.Sprintf("<a:p><a:pPr lvl=\"0\"/><a:r><a:rPr lang=\"zh-CN\" sz=\"2000\"/><a:t>%s</a:t></a:r></a:p>", xmlEsc(bl)))
	}
	if body.Len() == 0 {
		body.WriteString("<a:p><a:endParaRPr lang=\"zh-CN\"/></a:p>")
	}
	fmt.Fprintf(&b, "<p:sp><p:nvSpPr><p:cNvPr id=\"3\" name=\"Content %d\"/><p:cNvSpPr><a:spLocks noGrp=\"1\"/></p:cNvSpPr><p:nvPr><p:ph type=\"body\" idx=\"1\"/></p:nvPr></p:nvSpPr><p:spPr><a:xfrm><a:off x=\"838200\" y=\"1825625\"/><a:ext cx=\"10515600\" cy=\"4351333\"/></a:xfrm><a:prstGeom prst=\"rect\"><a:avLst/></a:prstGeom></p:spPr><p:txBody><a:bodyPr/><a:lstStyle/>%s</p:txBody></p:sp>", n, body.String())
	b.WriteString("</p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>")
	return b.String()
}

// MASTER_XML 最小母版（白底 + title/body 占位）
const MASTER_XML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldMaster xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><p:cSld><p:bg><p:bgPr><a:solidFill><a:srgbClr val="FFFFFF"/></a:solidFill><a:effectLst/></p:bgPr></p:bg><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/>
<p:sp><p:nvSpPr><p:cNvPr id="2" name="Title Placeholder"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="title"/></p:nvPr></p:nvSpPr><p:spPr><a:xfrm><a:off x="838200" y="365125"/><a:ext cx="10515600" cy="1325563"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr><p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:endParaRPr lang="zh-CN"/></a:p></p:txBody></p:sp>
<p:sp><p:nvSpPr><p:cNvPr id="3" name="Body Placeholder"/><p:cNvSpPr><a:spLocks noGrp="1"/></p:cNvSpPr><p:nvPr><p:ph type="body" idx="1"/></p:nvPr></p:nvSpPr><p:spPr><a:xfrm><a:off x="838200" y="1825625"/><a:ext cx="10515600" cy="4351333"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr><p:txBody><a:bodyPr/><a:lstStyle/><a:p><a:endParaRPr lang="zh-CN"/></a:p></p:txBody></p:sp>
</p:spTree></p:cSld><p:clrMap><a:masterClrMapping/></p:clrMap><p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"/></p:sldLayoutIdLst></p:sldMaster>`

// LAYOUT_XML 最小版式
const LAYOUT_XML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<p:sldLayout xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" type="obj"><p:cSld name="Title and Content"><p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr><p:grpSpPr/></p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>`
