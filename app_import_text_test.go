package main

import "testing"

const sampleText = `[2026-10-01]
--------------------------------------------------------------------------------
1. 任务-处理事务1
2. 任务-处理事务2(已完成)
3. 任务-处理事务3（已完成）


[2026-09-30]
--------------------------------------------------------------------------------
1. 任务1-处理事务1
2. ✓ 已完成的任务
3. √ 另一个已完成
`

func TestParseTextEvents(t *testing.T) {
	events, err := parseTextEvents(sampleText)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("期望 2 个日期，得到 %d", len(events))
	}
	if got := events["2026-10-01"]; len(got) != 3 {
		t.Fatalf("期望 2026-10-01 有 3 条任务，得到 %d", len(got))
	} else {
		if got[0].Title != "任务-处理事务1" || got[0].Completed {
			t.Fatalf("第一条任务解析错误：%+v", got[0])
		}
		if got[1].Title != "任务-处理事务2" || !got[1].Completed {
			t.Fatalf("第二条任务(英文括号已完成)解析错误：%+v", got[1])
		}
		if got[2].Title != "任务-处理事务3" || !got[2].Completed {
			t.Fatalf("第三条任务(中文括号已完成)解析错误：%+v", got[2])
		}
	}
	if got := events["2026-09-30"]; len(got) != 3 {
		t.Fatalf("期望 2026-09-30 有 3 条任务，得到 %d", len(got))
	} else {
		if got[1].Title != "已完成的任务" || !got[1].Completed {
			t.Fatalf("✓ 前缀解析错误：%+v", got[1])
		}
		if got[2].Title != "另一个已完成" || !got[2].Completed {
			t.Fatalf("√ 前缀解析错误：%+v", got[2])
		}
	}
}

func TestParseTextEventsInvalid(t *testing.T) {
	if _, err := parseTextEvents("没有任何日期的普通文本"); err == nil {
		t.Fatal("期望无日期文本报错")
	}
	if _, err := parseTextEvents("[2026-13-99]\n----\n1. 任务"); err == nil {
		t.Fatal("期望非法日期报错")
	}
}

func TestParseTextEventsBOMAndCRCRLF(t *testing.T) {
	// 桌面日历老版本文件：UTF-8 BOM 头 + CRCRLF（\\r\\r\\n）行分隔
	text := "\ufeff[2026-10-12]\r\r\n------------------\r\r\n1. 任务A\r\r\n2. 任务B(已完成)\r\r\n"
	events, err := parseTextEvents(text)
	if err != nil {
		t.Fatal(err)
	}
	got := events["2026-10-12"]
	if len(got) != 2 {
		t.Fatalf("期望 2 条任务，得到 %d", len(got))
	}
	if got[0].Title != "任务A" || got[0].Completed {
		t.Fatalf("第一条解析错误：%+v", got[0])
	}
	if got[1].Title != "任务B" || !got[1].Completed {
		t.Fatalf("第二条解析错误：%+v", got[1])
	}
}

// TestImportJSONBackupStrict 验证 JSON 备份严格解析：合法备份成功，文本/无效 JSON 报错。
func TestImportJSONBackupStrict(t *testing.T) {
	app := newTestApp(t)
	backup := `{"events":[{"id":"a","title":"重要","date":"2026-01-01","important":true}],"backgrounds":{},"exportedAt":"2026-01-01T00:00:00Z"}`
	if err := app.ImportJSONBackup(backup); err != nil {
		t.Fatalf("合法 JSON 备份应导入成功：%v", err)
	}
	all, err := app.db.GetAllEvents()
	if err != nil || len(all) != 1 || !all[0].Important {
		t.Fatalf("JSON 备份导入结果错误：%v %+v", err, all)
	}
	// 桌面日历文本不应被当作 JSON 备份导入
	if err := app.ImportJSONBackup(sampleText); err == nil {
		t.Fatal("文本格式传给 JSON 入口应报错")
	}
	// 无关 JSON（无 events/backgrounds）应报错
	if err := app.ImportJSONBackup(`{"foo":"bar"}`); err == nil {
		t.Fatal("无 events/backgrounds 的 JSON 应报错")
	}
}

// TestImportCalendarTextStrict 验证文本严格解析：合法文本成功，JSON 备份报错。
func TestImportCalendarTextStrict(t *testing.T) {
	app := newTestApp(t)
	if err := app.ImportCalendarText(sampleText); err != nil {
		t.Fatalf("合法文本应导入成功：%v", err)
	}
	all, err := app.db.GetAllEvents()
	if err != nil || len(all) != 6 {
		t.Fatalf("文本导入条数错误：%v %d", err, len(all))
	}
	// JSON 备份不应被当作文本导入
	if err := app.ImportCalendarText(`{"events":[]}`); err == nil {
		t.Fatal("JSON 格式传给文本入口应报错")
	}
}
