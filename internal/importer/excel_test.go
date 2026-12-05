package importer

import (
	"testing"

	"github.com/xuri/excelize/v2"
)

func newTestXlsx(t *testing.T, rows [][]string) []byte {
	t.Helper()
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	for i, row := range rows {
		for j, value := range row {
			cell, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.SetCellValue(sheet, cell, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestParseExcelWithHeader(t *testing.T) {
	data := newTestXlsx(t, [][]string{
		{"日期", "事项名称", "备注", "颜色", "完成状态"},
		{"2026-10-01", "结婚纪念日", "领证日子", "#FF0000", "是"},
		{"2026/12/25", "圣诞节", "", "", "否"},
		{"无效日期", "应被跳过", "", "", ""},
	})
	events, err := ParseExcel(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("期望 2 个日期，得到 %d", len(events))
	}
	first := events["2026-10-01"]
	if len(first) != 1 {
		t.Fatalf("期望 1 条纪念日，得到 %d", len(first))
	}
	e := first[0]
	if e.Title != "结婚纪念日" || e.Color != "#FF0000" {
		t.Fatalf("表头映射错误：%+v", e)
	}
	if !e.Important {
		t.Fatal("Excel 导入的事件应标记为重要日子")
	}
	// 重要日子是纯警示标记：无备注、无完成状态。
	if e.Description != "" || e.Completed {
		t.Fatalf("重要日子不应有备注/完成状态：%+v", e)
	}
	second := events["2026-12-25"]
	if len(second) != 1 || second[0].Color != DefaultImportantColor || second[0].Completed || second[0].Description != "" {
		t.Fatalf("默认颜色/无状态错误：%+v", second)
	}
	if !second[0].Important {
		t.Fatal("Excel 导入的事件应标记为重要日子")
	}
}

func TestParseExcelColorNames(t *testing.T) {
	data := newTestXlsx(t, [][]string{
		{"日期", "名称", "颜色"},
		{"2026-01-01", "红字", "红"},
		{"2026-01-02", "黑字", "黑"},
		{"2026-01-03", "蓝字", "蓝色"},
		{"2026-01-04", "十六进制", "#123456"},
		{"2026-01-05", "乱填", "不认识的颜色"},
	})
	events, err := ParseExcel(data)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"2026-01-01": "#E74C3C", // 红
		"2026-01-02": "#2C3E50", // 黑
		"2026-01-03": "#3498DB", // 蓝色
		"2026-01-04": "#123456", // 原样保留
		"2026-01-05": DefaultImportantColor, // 无法识别回退默认
	}
	for date, color := range want {
		got := events[date]
		if len(got) != 1 {
			t.Fatalf("%s 期望 1 条，得到 %d", date, len(got))
		}
		if got[0].Color != color {
			t.Errorf("%s 颜色期望 %s，得到 %s", date, color, got[0].Color)
		}
		if !got[0].Important || got[0].Completed || got[0].Description != "" {
			t.Errorf("%s 应为无状态的重要日子：%+v", date, got[0])
		}
	}
}

func TestParseExcelWithoutHeader(t *testing.T) {
	data := newTestXlsx(t, [][]string{
		{"2026-10-01", "生日", "妈妈"},
		{"2026-12-25", "圣诞节"},
	})
	events, err := ParseExcel(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := events["2026-10-01"]; len(got) != 1 || got[0].Title != "生日" {
		t.Fatalf("默认列序解析错误：%+v", got)
	}
}

func TestParseExcelHeaderBelowTitle(t *testing.T) {
	data := newTestXlsx(t, [][]string{
		{"重要日期清单", "", ""},
		{"", "", ""},
		{"日期", "名称"},
		{"2026-10-01", "纪念日"},
	})
	events, err := ParseExcel(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := events["2026-10-01"]; len(got) != 1 || got[0].Title != "纪念日" {
		t.Fatalf("非首行表头解析错误：%+v", got)
	}
}

func TestParseExcelInvalid(t *testing.T) {
	if _, err := ParseExcel([]byte("这不是 Excel 文件")); err == nil {
		t.Fatal("期望非 Excel 内容报错")
	}
	if _, err := ParseExcel(nil); err == nil {
		t.Fatal("期望空内容报错")
	}
	data := newTestXlsx(t, [][]string{{"日期", "名称"}, {"无有效日期", ""}})
	if _, err := ParseExcel(data); err == nil {
		t.Fatal("期望无有效行报错")
	}
}

func TestMaxExcelRows(t *testing.T) {
	rows := [][]string{{"日期", "名称"}}
	for i := 0; i < MaxExcelRows+10; i++ {
		rows = append(rows, []string{"2026-10-01", "事项"})
	}
	events, err := ParseExcel(newTestXlsx(t, rows))
	if err != nil {
		t.Fatal(err)
	}
	if got := len(events["2026-10-01"]); got != MaxExcelRows {
		t.Fatalf("期望截断到 %d 行，得到 %d", MaxExcelRows, got)
	}
}
