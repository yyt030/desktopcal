package main

import (
	"strings"

	"desktopcal/internal/model"
)

// 仿官网 DesktopCal 的任务编辑：双击日期格子弹出大编辑框，单个纯文本框每行一条任务；
// 保存写入、Esc 放弃。重要日子在农历后单独标记，不进入本编辑器。
// 任务的完成态在日历格子上单击行首圆圈切换（划掉变灰）。

// beginInlineEdit 测试辅助：与 openEditor 一样进入编辑态并填充缓冲。
func (a *App) beginInlineEdit(date string) {
	a.openEditor(date)
}

// commitActiveEdit 若当前有正在编辑的日期，则解析缓冲文本并覆盖写入该日期的普通任务。
// 重要日子原样保留；普通任务按行号继承原有的完成态与颜色（改文字仍是同一条任务）。幂等：无编辑时直接返回。
func (a *App) commitActiveEdit() {
	if a.inlineEditDate == "" {
		return
	}
	date := a.inlineEditDate

	existing, err := a.db.GetEventsByDate(date)
	if err != nil {
		existing = nil
	}
	// 只有普通任务参与就地编辑；按显示顺序取出来，按行号继承完成态与颜色。
	// 这样即使改了文字，仍是同一行任务，完成态/颜色不会丢（符合官网行为）。
	var normal []*model.Event
	for _, ev := range existing {
		if !ev.Important {
			normal = append(normal, ev)
		}
	}

	newEvents := make([]*model.Event, 0, len(existing))
	lineIdx := 0
	for _, raw := range strings.Split(a.inlineEditText, "\n") {
		title := strings.TrimSpace(strings.TrimRight(raw, "\r"))
		if title == "" {
			continue
		}
		ev := &model.Event{
			Title:     title,
			Date:      date,
			Color:     eventDefaultColor,
			Completed: false,
		}
		if lineIdx < len(normal) {
			ev.Completed = normal[lineIdx].Completed
			ev.Color = normal[lineIdx].Color
		}
		lineIdx++
		newEvents = append(newEvents, ev)
	}
	// 重要日子不参与就地编辑，原样追加，避免被覆盖丢失。
	for _, ev := range existing {
		if ev.Important {
			newEvents = append(newEvents, ev)
		}
	}

	_ = a.BatchSaveEvents(date, newEvents)
	a.inlineEditDate = ""
	a.inlineEditText = ""
	a.loadDays()
	a.markDirty()
}

// cancelInlineEdit 放弃本次编辑，直接退出，不写库。
func (a *App) cancelInlineEdit() {
	if a.inlineEditDate == "" {
		return
	}
	a.inlineEditDate = ""
	a.inlineEditText = ""
	a.markDirty()
}

// toggleTaskDone 切换某条普通任务的完成态（官网的“结束”功能：划掉变灰）。
// 直接改内存中的事件指针并写库，无需重建整个月的数据。
func (a *App) toggleTaskDone(ev *model.Event) {
	if ev == nil || ev.Important {
		return
	}
	// 若正在编辑其它格子，先提交再切换，保证数据一致。
	a.commitActiveEdit()
	ev.Completed = !ev.Completed
	_ = a.UpdateEvent(ev)
	a.markDirty()
}
