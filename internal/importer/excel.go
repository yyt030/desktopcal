package importer

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"

	"desktopcal/internal/model"
)

// ParseExcel 解析 Excel 文件内容，返回按日期分组的重要日期事件。
// 表头可在前 5 行内任意位置；找不到表头时按「日期/名称/备注/颜色/完成」默认列序读取。
func ParseExcel(data []byte) (map[string][]*model.Event, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("Excel 文件为空")
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("不是有效的 Excel 文件：%w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel 文件没有工作表")
	}
	rows, err := f.GetRows(sheets[0], excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, fmt.Errorf("读取工作表失败：%w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("Excel 工作表为空")
	}

	headerIdx, cols := findHeader(rows)
	events := map[string][]*model.Event{}
	count := 0
	for i := headerIdx + 1; i < len(rows) && count < MaxExcelRows; i++ {
		e, ok := parseRow(rows[i], cols)
		if !ok {
			continue
		}
		events[e.Date] = append(events[e.Date], e)
		count++
	}
	if len(events) == 0 {
		return nil, fmt.Errorf("Excel 中未找到有效的重要日期，至少需要日期和名称两列")
	}
	return events, nil
}

// findHeader 在前 5 行中寻找同时含日期列和名称列的表头；找不到则返回 -1，表示从首行按默认列序读取。
func findHeader(rows [][]string) (int, columnMap) {
	limit := len(rows)
	if limit > 5 {
		limit = 5
	}
	for i := 0; i < limit; i++ {
		cols := detectColumns(rows[i])
		if cols.date >= 0 && cols.title >= 0 {
			return i, cols
		}
	}
	return -1, defaultColumns()
}
