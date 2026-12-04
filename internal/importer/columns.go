package importer

import (
	"strings"

	"desktopcal/internal/model"
)

const (
	// DefaultImportantColor 是 Excel 导入的重要日期默认颜色，醒目但不刺眼。
	DefaultImportantColor = "#E74C3C"
	// MaxExcelRows 单次导入的行数上限，防止误选大文件拖垮界面。
	MaxExcelRows = 10000
)

// columnMap 记录各语义列在表格中的索引，-1 表示该列不存在。
type columnMap struct {
	date        int
	title       int
	description int
	color       int
	completed   int
}

func defaultColumns() columnMap {
	return columnMap{date: 0, title: 1, description: 2, color: 3, completed: 4}
}

// detectColumns 根据表头关键字推断列映射。
func detectColumns(header []string) columnMap {
	m := columnMap{date: -1, title: -1, description: -1, color: -1, completed: -1}
	replacer := strings.NewReplacer(" ", "", "　", "", "\t", "")
	for i, raw := range header {
		key := strings.ToLower(replacer.Replace(strings.TrimPrefix(raw, "\ufeff")))
		switch {
		case containsAny(key, "日期", "date", "day"):
			m.date = i
		case containsAny(key, "标题", "名称", "事项", "事件", "重要", "title", "name", "event", "subject"):
			m.title = i
		case containsAny(key, "备注", "说明", "描述", "详情", "description", "note", "remark"):
			m.description = i
		case containsAny(key, "颜色", "color"):
			m.color = i
		case containsAny(key, "完成", "状态", "completed", "done", "status"):
			m.completed = i
		}
	}
	return m
}

func containsAny(s string, keys ...string) bool {
	for _, k := range keys {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

// parseRow 把一行表格转成事件；日期或名称缺失时跳过该行。
func parseRow(row []string, cols columnMap) (*model.Event, bool) {
	date, ok := parseExcelDate(cellAt(row, cols.date))
	if !ok {
		return nil, false
	}
	title := cellAt(row, cols.title)
	if title == "" {
		return nil, false
	}
	color := cellAt(row, cols.color)
	if !isHexColor(color) {
		color = DefaultImportantColor
	}
	return &model.Event{
		Title:       title,
		Description: cellAt(row, cols.description),
		Date:        date,
		Color:       color,
		Completed:   isCompleted(cellAt(row, cols.completed)),
		Important:   true, // Excel 导入的自定义日期一律视为重要日子
	}, true
}

func isHexColor(s string) bool {
	if !strings.HasPrefix(s, "#") {
		return false
	}
	body := s[1:]
	if len(body) != 6 && len(body) != 3 {
		return false
	}
	for _, r := range body {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

func isCompleted(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	return s == "1" || s == "true" || s == "yes" || s == "y" ||
		s == "是" || s == "√" || s == "✓" ||
		strings.Contains(s, "完成") || strings.Contains(s, "done")
}
