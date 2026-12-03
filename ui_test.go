package main

import (
	"testing"

	"desktopcal/internal/db"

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
	if !tt.HasText("编辑 2026-12-25") {
		t.Error("编辑器未显示日期标题")
	}
	if !tt.HasText("保存") {
		t.Error("编辑器缺少保存按钮")
	}
}
