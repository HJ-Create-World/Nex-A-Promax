// Package spread 表格引擎（M3-W3）：CSV/TSV 解析、BOM 两版 diff、行级变更报告。
// 纯 Go 无 CGO。xlsx 读取后续接 excelize；diff 核心 csv 无关。
package spread

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// Table 二维表格（Row0 = 表头）
type Table struct {
	Headers []string
	Rows    [][]string
}

// ParseCSV 解析 CSV（rune 宽 BOM 剥离）
func ParseCSV(data string) (*Table, error) {
	data = strings.TrimPrefix(data, "\ufeff")
	r := csv.NewReader(strings.NewReader(data))
	r.FieldsPerRecord = -1 // 宽松：列数可变
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty csv")
	}
	return &Table{Headers: rows[0], Rows: rows[1:]}, nil
}

// ParseTSV TSV
func ParseTSV(data string) (*Table, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(data, "\ufeff")))
	r.Comma = '\t'
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty tsv")
	}
	return &Table{Headers: rows[0], Rows: rows[1:]}, nil
}

// ReadCSVFrom io.Reader
func ReadCSVFrom(rd io.Reader) (*Table, error) {
	b, err := io.ReadAll(rd)
	if err != nil {
		return nil, err
	}
	return ParseCSV(string(b))
}

// keyOf 行主键：主键列值拼接（默认全列）
func (t *Table) keyOf(row []string, keyCols []int) string {
	var b strings.Builder
	for _, i := range keyCols {
		if i < len(row) {
			b.WriteString(row[i])
		}
		b.WriteString("\x1f")
	}
	return b.String()
}

// keyColsOf 主键列索引（按表头名匹配；找不到或未指定 → 全列）
func (t *Table) keyColsOf(keyHeaders []string) []int {
	if len(keyHeaders) == 0 {
		all := make([]int, len(t.Headers))
		for i := range all {
			all[i] = i
		}
		return all
	}
	var cols []int
	for _, h := range keyHeaders {
		for i, th := range t.Headers {
			if strings.EqualFold(th, h) {
				cols = append(cols, i)
				break
			}
		}
	}
	if len(cols) == 0 {
		all := make([]int, len(t.Headers))
		for i := range all {
			all[i] = i
		}
		return all
	}
	return cols
}

// ChangeKind 变更类型
type ChangeKind string

const (
	Added    ChangeKind = "added"
	Removed  ChangeKind = "removed"
	Modified ChangeKind = "modified"
)

// Change 一条行级变更
type Change struct {
	Kind   ChangeKind `json:"kind"`
	Key    string     `json:"key"`
	Before []string   `json:"before,omitempty"`
	After  []string   `json:"after,omitempty"`
	// FieldDiffs 仅 modified：列名 → (旧值, 新值)
	FieldDiffs []FieldDiff `json:"fieldDiffs,omitempty"`
}

// FieldDiff 字段级差异
type FieldDiff struct {
	Column string `json:"column"`
	Before string `json:"before"`
	After  string `json:"after"`
}

// DiffBOM 两版表格 diff（按主键列对齐行）
func DiffBOM(old, new *Table, keyHeaders []string) []Change {
	oldKeys := old.keyColsOf(keyHeaders)
	newKeys := new.keyColsOf(keyHeaders)

	oldIdx := map[string][]string{}
	for _, r := range old.Rows {
		oldIdx[old.keyOf(r, oldKeys)] = r
	}
	newIdx := map[string][]string{}
	for _, r := range new.Rows {
		newIdx[new.keyOf(r, newKeys)] = r
	}

	var out []Change
	// 顺序：new 里新增/修改（按新表行序）
	for _, r := range new.Rows {
		k := new.keyOf(r, newKeys)
		o, ok := oldIdx[k]
		if !ok {
			out = append(out, Change{Kind: Added, Key: k, After: r})
			continue
		}
		// 逐列比（只比两表共有列宽内的值）
		var fds []FieldDiff
		n := len(o)
		if len(r) < n {
			n = len(r)
		}
		for i := 0; i < n; i++ {
			if o[i] != r[i] && i < len(old.Headers) && i < len(new.Headers) {
				fds = append(fds, FieldDiff{Column: old.Headers[i], Before: o[i], After: r[i]})
			}
		}
		if len(fds) > 0 {
			out = append(out, Change{Kind: Modified, Key: k, Before: o, After: r, FieldDiffs: fds})
		}
	}
	// 删除
	for _, r := range old.Rows {
		k := old.keyOf(r, oldKeys)
		if _, ok := newIdx[k]; !ok {
			out = append(out, Change{Kind: Removed, Key: k, Before: r})
		}
	}
	return out
}

// RenderDiff diff 渲染 markdown 报告
func RenderDiff(changes []Change) string {
	var b strings.Builder
	adds, mods, dels := 0, 0, 0
	for _, c := range changes {
		switch c.Kind {
		case Added:
			adds++
		case Modified:
			mods++
		case Removed:
			dels++
		}
	}
	fmt.Fprintf(&b, "## BOM Diff — +%d ~%d -%d\n\n", adds, mods, dels)
	for _, c := range changes {
		switch c.Kind {
		case Added:
			fmt.Fprintf(&b, "+ %s\n", strings.Join(c.After, " | "))
		case Removed:
			fmt.Fprintf(&b, "- %s\n", strings.Join(c.Before, " | "))
		case Modified:
			fmt.Fprintf(&b, "~ %s:", c.Key)
			for _, f := range c.FieldDiffs {
				fmt.Fprintf(&b, " %s %q→%q;", f.Column, f.Before, f.After)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}
