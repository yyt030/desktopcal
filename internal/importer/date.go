package importer

import (
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"desktopcal/internal/model"
)

// excelDateLayouts 覆盖 Excel 中常见的日期字符串写法。
var excelDateLayouts = []string{
	"2006-01-02",
	"2006-1-2",
	"2006/01/02",
	"2006/1/2",
	"2006.01.02",
	"2006.1.2",
	"2006年01月02日",
	"2006年1月2日",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006/1/2 15:04",
	"01/02/06",
	"1/2/06",
}

// shortDateLayouts 缺年份的写法，按当前年份补全。
var shortDateLayouts = []string{
	"01月02日", "1月2日", "01-02", "1-2", "01/02", "1/2",
}

// parseExcelDate 把单元格原始值转成 YYYY-MM-DD；无法识别时返回 false。
func parseExcelDate(raw string) (string, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(raw), "\ufeff")
	if s == "" {
		return "", false
	}

	for _, layout := range excelDateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format(model.DateLayout), true
		}
	}
	for _, layout := range shortDateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			now := time.Now()
			return time.Date(now.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local).Format(model.DateLayout), true
		}
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return parseNumericDate(v)
	}
	return "", false
}

// parseNumericDate 处理 8 位 yyyymmdd 与 Excel 日期序列号两种数字写法。
func parseNumericDate(v float64) (string, bool) {
	if v >= 10000101 && v <= 99991231 {
		s := strconv.FormatInt(int64(v), 10)
		if t, err := time.Parse("20060102", s); err == nil {
			return t.Format(model.DateLayout), true
		}
	}
	// 1900-01-01 至 2100-12-31 的 Excel 序列号大致落在 1~80000。
	if v > 0 && v < 80000 {
		if t, err := excelize.ExcelDateToTime(v, false); err == nil {
			if y := t.Year(); y >= 1900 && y <= 2100 {
				return t.Format(model.DateLayout), true
			}
		}
	}
	return "", false
}
