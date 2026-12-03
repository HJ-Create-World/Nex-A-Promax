package spread

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ReadXLSX 读取第一个工作表为 Table（excelize 纯 Go，无 CGO）。
// 首行为表头；行内短于表头的补空串，长于表头的截断。
func ReadXLSX(path string) (*Table, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("xlsx has no sheets")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("first sheet is empty")
	}
	cols := len(rows[0])
	t := &Table{Headers: append([]string(nil), rows[0]...)}
	for _, r := range rows[1:] {
		row := append([]string(nil), r...)
		for len(row) < cols {
			row = append(row, "")
		}
		if len(row) > cols {
			row = row[:cols]
		}
		t.Rows = append(t.Rows, row)
	}
	return t, nil
}

// WriteXLSX 将 Table 写为 xlsx（第一个工作表 "Sheet1"，首行表头）。
func WriteXLSX(t *Table, path string) error {
	if t == nil {
		return fmt.Errorf("table is nil")
	}
	f := excelize.NewFile()
	defer f.Close()
	for i, h := range t.Headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := f.SetCellValue("Sheet1", cell, h); err != nil {
			return err
		}
	}
	for ri, row := range t.Rows {
		for ci, v := range row {
			cell, _ := excelize.CoordinatesToCellName(ci+1, ri+2)
			if err := f.SetCellValue("Sheet1", cell, v); err != nil {
				return err
			}
		}
	}
	if err := f.SaveAs(path); err != nil {
		return err
	}
	return nil
}