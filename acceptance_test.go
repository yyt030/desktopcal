package main

import (
	"encoding/base64"
	"strings"
	"testing"

	"desktopcal/internal/model"
	"github.com/egoist/mygo/ui"
	"github.com/xuri/excelize/v2"
)

// makeExcelBase64 生成一个 Excel（首行为表头），返回 base64 编码内容。
func makeExcelBase64(t *testing.T, rows [][]string) string {
	t.Helper()
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	for i, row := range rows {
		for j, v := range row {
			cell, err := excelize.CoordinatesToCellName(j+1, i+1)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.SetCellValue(sheet, cell, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func hasExact(texts []string, want string) bool {
	for _, s := range texts {
		if s == want {
			return true
		}
	}
	return false
}

// TestAcceptance_ExcelImportantShownAfterLunar 端到端验证：
// Excel 导入的自定义行被标记为重要日子，并在农历后面单独渲染彩色标记。
func TestAcceptance_ExcelImportantShownAfterLunar(t *testing.T) {
	app := newTestApp(t)
	b64 := makeExcelBase64(t, [][]string{
		{"日期", "名称"},
		{"2026-12-25", "结婚纪念日"},
	})
	n, err := app.ImportExcelBase64(b64)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("期望导入 1 条，得到 %d", n)
	}
	app.year, app.month = 2026, 12
	app.loadDays()
	tt := ui.NewTester(app.view, 1100, 750)
	texts := tt.Texts()
	if !hasExact(texts, "✦ 结婚纪念日") {
		t.Fatalf("农历后未渲染重要日子标签，实际文本：%v", texts)
	}
	// 重要日子应只在农历后标记，不再进入下方事件列表（避免重复显示）。
	var target *DayView
	for _, d := range app.days {
		if d.Date == "2026-12-25" {
			target = d
			break
		}
	}
	if target == nil {
		t.Fatal("未找到目标日期格子")
	}
	if len(target.Events) != 0 {
		t.Fatalf("重要日子不应出现在事件列表，实际：%+v", target.Events)
	}
}

// TestAcceptance_ToggleHidesImportant 验证关闭开关后重要日子标记被隐藏。
func TestAcceptance_ToggleHidesImportant(t *testing.T) {
	app := newTestApp(t)
	b64 := makeExcelBase64(t, [][]string{
		{"日期", "名称"},
		{"2026-12-25", "结婚纪念日"},
	})
	if _, err := app.ImportExcelBase64(b64); err != nil {
		t.Fatal(err)
	}
	app.settings.ShowImportant = false
	app.year, app.month = 2026, 12
	app.loadDays()
	tt := ui.NewTester(app.view, 1100, 750)
	if hasExact(tt.Texts(), "✦ 结婚纪念日") {
		t.Fatal("关闭 ShowImportant 后仍显示重要日子标签")
	}
}

// TestAcceptance_MultipleImportantShowsPlusN 验证同日多条重要日子追加 +N。
func TestAcceptance_MultipleImportantShowsPlusN(t *testing.T) {
	app := newTestApp(t)
	b64 := makeExcelBase64(t, [][]string{
		{"日期", "名称"},
		{"2026-12-25", "结婚纪念日"},
		{"2026-12-25", "圣诞晚餐"},
	})
	if n, err := app.ImportExcelBase64(b64); err != nil || n != 2 {
		t.Fatalf("期望导入 2 条，得到 %d, err=%v", n, err)
	}
	app.year, app.month = 2026, 12
	app.loadDays()
	tt := ui.NewTester(app.view, 1100, 750)
	found := false
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "✦ ") && strings.Contains(s, "+1") {
			found = true
		}
	}
	if !found {
		t.Fatalf("多条重要日子未显示 +N，实际文本：%v", tt.Texts())
	}
}

// TestAcceptance_DedupMergeImportant 验证导入与已有同名事件去重时，重要标记被 OR 合并。
func TestAcceptance_DedupMergeImportant(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-25"
	if _, err := app.db.CreateEvent(&model.Event{Title: "结婚纪念日", Date: date}); err != nil {
		t.Fatal(err)
	}
	b64 := makeExcelBase64(t, [][]string{
		{"日期", "名称"},
		{date, "结婚纪念日"},
	})
	if _, err := app.ImportExcelBase64(b64); err != nil {
		t.Fatal(err)
	}
	got, err := app.db.GetEventsByDate(date)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("去重失败，期望 1 条，得到 %d", len(got))
	}
	if !got[0].Important {
		t.Fatal("去重合并后未把已有事件标记为重要日子")
	}
}
