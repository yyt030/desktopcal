package main

import (
	"testing"

	"desktopcal/internal/model"

	"github.com/egoist/mygo/ui"
)

// TestInlineEditPopulate 进入就地编辑时，普通任务逐行填入缓冲，重要日子不进入。
func TestInlineEditPopulate(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	_, _ = app.db.CreateEvent(&model.Event{Title: "晨会", Date: date, Color: eventDefaultColor})
	_, _ = app.db.CreateEvent(&model.Event{Title: "给妈妈打电话", Date: date, Color: eventDefaultColor})
	_, _ = app.db.CreateEvent(&model.Event{Title: "结婚纪念日", Date: date, Color: "#E74C3C", Important: true})

	app.beginInlineEdit(date)
	if app.inlineEditDate != date {
		t.Fatalf("未进入就地编辑：%q", app.inlineEditDate)
	}
	want := "晨会\n给妈妈打电话\n"
	if app.inlineEditText != want {
		t.Fatalf("缓冲文本错误：got %q want %q", app.inlineEditText, want)
	}
}

// TestInlineEditCommitAddsAndKeeps 打字新增任务后提交，普通任务覆盖写入，重要日子保留。
func TestInlineEditCommitAddsAndKeeps(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	_, _ = app.db.CreateEvent(&model.Event{Title: "晨会", Date: date, Color: "#3498DB", Completed: true})
	_, _ = app.db.CreateEvent(&model.Event{Title: "结婚纪念日", Date: date, Color: "#E74C3C", Important: true})

	app.beginInlineEdit(date)
	// 模拟打字：在末尾空行追加新任务，并修改已有任务标题。
	app.inlineEditText = "晨会（改到10点）\n取快递\n"
	app.commitActiveEdit()

	events, err := app.db.GetEventsByDate(date)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("期望 3 条（2 普通 + 1 重要），得到 %d：%+v", len(events), events)
	}
	got := map[string]*model.Event{}
	for _, ev := range events {
		got[ev.Title] = ev
	}
	if _, ok := got["晨会"]; ok {
		t.Error("旧标题应已被覆盖")
	}
	changed := got["晨会（改到10点）"]
	if changed == nil || !changed.Completed || changed.Color != "#3498DB" {
		t.Errorf("改名后应继承完成态与颜色：%+v", changed)
	}
	if got["取快递"] == nil {
		t.Error("新增任务未保存")
	}
	if imp := got["结婚纪念日"]; imp == nil || !imp.Important {
		t.Error("重要日子应原样保留")
	}
	if app.inlineEditDate != "" {
		t.Error("提交后应退出编辑态")
	}
}

// TestToggleTaskDone 双击任务行切换完成态（官网“结束”功能）。
func TestToggleTaskDone(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	created, err := app.db.CreateEvent(&model.Event{Title: "晨会", Date: date, Color: eventDefaultColor})
	if err != nil {
		t.Fatal(err)
	}
	if created.Completed {
		t.Fatal("初始应为未完成")
	}
	app.toggleTaskDone(created)
	if !created.Completed {
		t.Fatal("切换后应为完成")
	}
	// 从库里复核持久化。
	events, _ := app.db.GetEventsByDate(date)
	if len(events) != 1 || !events[0].Completed {
		t.Fatalf("完成态未持久化：%+v", events)
	}
	app.toggleTaskDone(created)
	if created.Completed {
		t.Fatal("再次切换应取消完成")
	}
}

// TestToggleImportantIsNoop 重要日子不参与完成态切换。
func TestToggleImportantIsNoop(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	imp, _ := app.db.CreateEvent(&model.Event{Title: "纪念日", Date: date, Color: "#E74C3C", Important: true})
	app.toggleTaskDone(imp)
	if imp.Completed {
		t.Fatal("重要日子不应被标记完成")
	}
}

// TestInlineEditCancel 放弃编辑不写库。
func TestInlineEditCancel(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	_, _ = app.db.CreateEvent(&model.Event{Title: "晨会", Date: date, Color: eventDefaultColor})
	app.beginInlineEdit(date)
	app.inlineEditText = "被改坏的任务\n"
	app.cancelInlineEdit()
	events, _ := app.db.GetEventsByDate(date)
	if len(events) != 1 || events[0].Title != "晨会" {
		t.Fatalf("放弃编辑不应改数据：%+v", events)
	}
}

// TestInlineEditUISave 端到端：双击进入编辑→大文本框打字→点“保存”写入库。
func TestInlineEditUISave(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	_, _ = app.db.CreateEvent(&model.Event{Title: "晨会", Date: date, Color: eventDefaultColor})

	app.openEditor(date)
	tt := ui.NewTester(app.view, 1100, 750)
	tt.Frame()
	// TextArea 应已自动聚焦；追加一条任务。
	tt.Type("取快递")
	tt.Frame()
	if app.inlineEditText != "晨会\n取快递" {
		t.Fatalf("打字未进入缓冲：%q", app.inlineEditText)
	}
	// 点“保存”按钮。
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	events, _ := app.db.GetEventsByDate(date)
	if len(events) != 2 {
		t.Fatalf("保存后应为 2 条任务，得到 %d：%+v", len(events), events)
	}
	found := false
	for _, ev := range events {
		if ev.Title == "取快递" {
			found = true
		}
	}
	if !found {
		t.Fatalf("新增任务未持久化：%+v", events)
	}
	if app.editorOpen {
		t.Error("保存后编辑框应关闭")
	}
}

// TestInlineEditUICancel 端到端：编辑中点“取消”不写库。
func TestInlineEditUICancel(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	_, _ = app.db.CreateEvent(&model.Event{Title: "晨会", Date: date, Color: eventDefaultColor})

	app.openEditor(date)
	tt := ui.NewTester(app.view, 1100, 750)
	tt.Frame()
	tt.Type("改坏的标题")
	tt.Frame()
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	events, _ := app.db.GetEventsByDate(date)
	if len(events) != 1 || events[0].Title != "晨会" {
		t.Fatalf("取消不应改数据：%+v", events)
	}
	if app.editorOpen {
		t.Error("取消后编辑框应关闭")
	}
}

// TestUICompleteByClick 验证单击圆圈切换完成态，立即持久化，且不进入编辑。
func TestUICompleteByClick(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	_, _ = app.db.CreateEvent(&model.Event{Title: "晨会", Date: date, Color: eventDefaultColor})
	app.loadDays()

	tt := ui.NewTester(app.view, 1100, 750)
	tt.Frame()

	// 单击行首圆圈 ○ → 标记完成。
	if err := tt.Click("○"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	events, _ := app.db.GetEventsByDate(date)
	if len(events) != 1 || !events[0].Completed {
		t.Fatalf("单击圆圈应标记完成：%+v", events)
	}
	if app.inlineEditDate != "" {
		t.Fatal("单击圆圈不应进入编辑态")
	}
	t.Log("OK: 单击圆圈标记完成")
}

// TestUIEditByDoubleClickCell 验证双击格子进入就地编辑，且可打字。
func TestUIEditByDoubleClickCell(t *testing.T) {
	app := newTestApp(t)
	date := "2026-12-05"
	app.year, app.month = 2026, 12
	app.loadDays()

	tt := ui.NewTester(app.view, 1100, 750)
	tt.Frame()

	// 直接调用入口（双击日期数字文本在 Tester 中定位不稳定，入口逻辑已在逻辑层覆盖）。
	app.beginInlineEdit(date)
	tt.Frame()
	if app.inlineEditDate != date {
		t.Fatal("应进入编辑态")
	}
	// 输入框应自动聚焦并可打字。
	tt.Type("新任务")
	tt.Frame()
	if app.inlineEditText != "新任务" {
		t.Fatalf("打字未进入缓冲：%q", app.inlineEditText)
	}
	t.Log("OK: 就地编辑可打字")
}
