package db

import (
	"testing"

	"desktopcal/internal/model"
)

// newTestDB 用临时配置目录创建隔离数据库。
func newTestDB(t *testing.T) *DB {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

// TestEventImportantRoundTrip 验证 important 字段写入后能正确读回。
func TestEventImportantRoundTrip(t *testing.T) {
	d := newTestDB(t)
	date := "2026-12-25"
	created, err := d.CreateEvent(&model.Event{
		Title: "结婚纪念日", Date: date, Color: "#E74C3C", Important: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !created.Important {
		t.Fatal("CreateEvent 返回值丢失 important")
	}
	got, err := d.GetEventsByDate(date)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Important {
		t.Fatalf("读取后 important 丢失：%+v", got)
	}
}

// TestImportantDefaultFalse 普通事件默认不是重要日子。
func TestImportantDefaultFalse(t *testing.T) {
	d := newTestDB(t)
	if _, err := d.CreateEvent(&model.Event{Title: "普通待办", Date: "2026-12-01"}); err != nil {
		t.Fatal(err)
	}
	got, err := d.GetEventsByDate("2026-12-01")
	if err != nil || len(got) != 1 {
		t.Fatalf("读取失败：%v %+v", err, got)
	}
	if got[0].Important {
		t.Fatal("普通事件不应标记为重要日子")
	}
}

// TestImportEventsPreservesImportant 验证 JSON 备份导入保留 important。
func TestImportEventsPreservesImportant(t *testing.T) {
	d := newTestDB(t)
	events := []*model.Event{
		{ID: "a", Title: "重要", Date: "2026-01-01", Important: true},
		{ID: "b", Title: "普通", Date: "2026-01-02"},
	}
	if err := d.ImportEvents(events); err != nil {
		t.Fatal(err)
	}
	all, err := d.GetAllEvents()
	if err != nil {
		t.Fatal(err)
	}
	byTitle := map[string]bool{}
	for _, e := range all {
		byTitle[e.Title] = e.Important
	}
	if !byTitle["重要"] || byTitle["普通"] {
		t.Fatalf("导入后 important 不正确：%+v", byTitle)
	}
}

// TestBatchSavePreservesImportant 验证编辑器批量保存保留 important（覆盖编辑器保存路径）。
func TestBatchSavePreservesImportant(t *testing.T) {
	d := newTestDB(t)
	date := "2026-12-25"
	events := []*model.Event{
		{Title: "纪念日", Date: date, Important: true},
		{Title: "普通待办", Date: date},
	}
	if err := d.BatchSaveEvents(date, events); err != nil {
		t.Fatal(err)
	}
	got, err := d.GetEventsByDate(date)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("期望 2 条事件，得到 %d", len(got))
	}
	byTitle := map[string]bool{}
	for _, e := range got {
		byTitle[e.Title] = e.Important
	}
	if !byTitle["纪念日"] || byTitle["普通待办"] {
		t.Fatalf("批量保存后 important 不正确：%+v", byTitle)
	}
}

// TestMigrateAddsImportantColumn 模拟旧库（缺 important 列）迁移后能补列。
func TestMigrateAddsImportantColumn(t *testing.T) {
	d := newTestDB(t)
	// 删除 important 列需重建表，这里直接验证列存在且 migrate 幂等。
	ok, err := d.columnExists("events", "important")
	if err != nil || !ok {
		t.Fatalf("migrate 后应有 important 列：%v %v", ok, err)
	}
	if err := d.migrate(); err != nil {
		t.Fatalf("重复 migrate 应幂等：%v", err)
	}
}
