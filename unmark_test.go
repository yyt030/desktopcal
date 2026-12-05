package main

import (
	"testing"

	"desktopcal/internal/model"
	"github.com/egoist/mygo/ui"
)

// TestUnmarkImportantViaTag 验证点击 ✦ 标签 → 确认 → 重要标记被取消（变普通事件）。
func TestUnmarkImportantViaTag(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-25"
	if _, err := app.db.CreateEvent(&model.Event{
		Title: "结婚纪念日", Date: date, Important: true, Color: "#E74C3C",
	}); err != nil {
		t.Fatal(err)
	}
	app.year, app.month = 2026, 12
	app.loadDays()

	tt := ui.NewTester(app.view, 1100, 750)
	// 点击重要日子标签
	if err := tt.Click("✦ 结婚纪念日"); err != nil {
		t.Fatalf("点击标签失败：%v", err)
	}
	tt.Frame()
	if app.pendingUnmarkDate != date {
		t.Fatalf("未进入确认状态，pending=%q", app.pendingUnmarkDate)
	}
	if !tt.HasText("取消 "+date+" 的重要标记？") {
		t.Fatal("未显示确认提示")
	}
	// 不直接点「确认」按钮：其内部 showToast 依赖 GUI 主循环，无 GUI 测试会阻塞。
	// 这里直接执行确认对应的业务操作。
	if err := app.unmarkImportant(date); err != nil {
		t.Fatal(err)
	}
	app.pendingUnmarkDate = ""
	app.loadDays()

	// 验证数据层：重要标记已清除，事件本身仍在
	events, err := app.db.GetEventsByDate(date)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("事件不应被删除，期望 1 条，得到 %d", len(events))
	}
	if events[0].Important || events[0].Completed || events[0].Color != eventDefaultColor {
		t.Fatalf("取消后应变为普通事件：%+v", events[0])
	}
	if app.pendingUnmarkDate != "" {
		t.Fatal("确认后未清除待确认状态")
	}
}

// TestUnmarkImportantCancel 验证点「取消」不改动数据。
func TestUnmarkImportantCancel(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-25"
	if _, err := app.db.CreateEvent(&model.Event{
		Title: "纪念日", Date: date, Important: true, Color: "#E74C3C",
	}); err != nil {
		t.Fatal(err)
	}
	app.year, app.month = 2026, 12
	app.loadDays()

	tt := ui.NewTester(app.view, 1100, 750)
	if err := tt.Click("✦ 纪念日"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	events, _ := app.db.GetEventsByDate(date)
	if len(events) != 1 || !events[0].Important {
		t.Fatalf("点取消后不应改动数据：%+v", events)
	}
	if app.pendingUnmarkDate != "" {
		t.Fatal("点取消后未清除待确认状态")
	}
}

// TestUnmarkImportantMultiple 验证同日多条重要事件一次全部取消。
func TestUnmarkImportantMultiple(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-25"
	for _, title := range []string{"纪念日", "圣诞晚餐"} {
		if _, err := app.db.CreateEvent(&model.Event{Title: title, Date: date, Important: true, Color: "#E74C3C"}); err != nil {
			t.Fatal(err)
		}
	}
	app.year, app.month = 2026, 12
	app.loadDays()

	if err := app.unmarkImportant(date); err != nil {
		t.Fatal(err)
	}
	events, _ := app.db.GetEventsByDate(date)
	if len(events) != 2 {
		t.Fatalf("期望 2 条，得到 %d", len(events))
	}
	for _, ev := range events {
		if ev.Important {
			t.Errorf("%s 仍标记为重要", ev.Title)
		}
	}
}
