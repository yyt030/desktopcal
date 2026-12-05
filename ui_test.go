package main

import (
	"testing"

	"desktopcal/internal/db"
	"desktopcal/internal/model"

	"github.com/egoist/mygo/ui"
)

// newTestApp 创建使用临时数据库的 App，避免污染真实数据。
func newTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	database, err := db.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return NewApp(database)
}

// TestCalendarView 验证主日历视图能渲染，且关键控件存在。
func TestCalendarView(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.view, 1100, 750)
	texts := tt.Texts()
	if len(texts) == 0 {
		t.Fatal("日历视图没有任何文本")
	}
	// 标题栏与导航按钮应存在。
	if !tt.HasText("桌面日历") {
		t.Error("缺少应用标题")
	}
	if !tt.HasText("今天") || !tt.HasText("设置") {
		t.Error("缺少导航按钮：今天/设置")
	}
	// 不应遗留未处理的帧请求。
	if tt.FramePending() {
		t.Error("日历视图持续请求重绘")
	}
}

// TestNavigateMonths 测试上一月/下一月导航。
func TestNavigateMonths(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.view, 1100, 750)
	y, m := app.year, app.month
	if err := tt.Click("▶"); err != nil {
		t.Fatal(err)
	}
	if app.month == m && app.year == y {
		t.Error("点击下一月后月份未变化")
	}
	if err := tt.Click("◀"); err != nil {
		t.Fatal(err)
	}
	if app.month != m || app.year != y {
		t.Errorf("上一月后未回到原点：%d-%d", app.year, app.month)
	}
}

// TestSettingsView 测试设置面板能渲染并切换分页。
func TestSettingsView(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.view, 1100, 750)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if app.screen != "settings" {
		t.Fatal("点击设置后未进入设置页")
	}
	if !tt.HasText("布局") || !tt.HasText("外观") {
		t.Error("设置页缺少分页导航")
	}
	if err := tt.Click("外观"); err != nil {
		t.Fatal(err)
	}
	if app.settingsPage != 1 {
		t.Errorf("点击外观后页码应为 1，实际 %d", app.settingsPage)
	}
}

// TestEditorView 测试事件编辑器能打开并渲染。
func TestEditorView(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.view, 1100, 750)
	app.openEditor("2026-12-25")
	if !app.editorOpen {
		t.Fatal("编辑器未打开")
	}
	tt.Frame()
	if !tt.HasText("保存") {
		t.Error("编辑器缺少保存按钮")
	}
	if !tt.HasText("取消") {
		t.Error("编辑器缺少取消按钮")
	}
	// 纯编辑框：不应再有标题、提示文字、背景色等多余层次。
	if tt.HasText("背景色") || tt.HasText("每行一条任务") {
		t.Error("编辑器应只保留纯文本框与保存/取消")
	}
}

// TestImportantDayFiltering 验证重要日子被收集到 DayView.Important。
func TestImportantDayFiltering(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-25"
	if _, err := app.db.CreateEvent(&model.Event{Title: "结婚纪念日", Date: date, Important: true, Color: "#E74C3C"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.db.CreateEvent(&model.Event{Title: "普通待办", Date: date}); err != nil {
		t.Fatal(err)
	}
	app.year, app.month = 2026, 12
	app.loadDays()
	var found *DayView
	for _, d := range app.days {
		if d.Date == date {
			found = d
			break
		}
	}
	if found == nil {
		t.Fatal("未找到目标日期格子")
	}
	if len(found.Important) != 1 || found.Important[0].Title != "结婚纪念日" {
		t.Fatalf("重要日子过滤错误：%+v", found.Important)
	}
}

// TestEditorKeepsImportantOutOfBuffer 验证大编辑框不含重要日子，
// 重要日子由农历后标签单独管理，避免误改。
func TestEditorKeepsImportantOutOfBuffer(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-25"
	_, _ = app.db.CreateEvent(&model.Event{Title: "普通任务", Date: date, Color: eventDefaultColor})
	_, _ = app.db.CreateEvent(&model.Event{Title: "纪念日", Date: date, Color: "#E74C3C", Important: true})

	app.openEditor(date)
	if app.inlineEditDate != date || !app.editorOpen {
		t.Fatal("编辑框未打开")
	}
	want := "普通任务\n"
	if app.inlineEditText != want {
		t.Fatalf("编辑框不应含重要日子：got %q want %q", app.inlineEditText, want)
	}
}
