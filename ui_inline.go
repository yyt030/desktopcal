package main

import (
	"strings"

	"desktopcal/internal/model"
)

// 仿官网 DesktopCal 的就地编辑：双击日期格子直接在格子里打字，每行一条任务；
// 点击格子外（输入框失焦）自动保存，Esc 放弃。双击任务行切换完成态（划掉变灰）。

// beginInlineEdit 进入指定日期的就地编辑，把该日期的普通任务逐行填入缓冲区。
// 重要日子由 Excel 导入、在农历后单独标记，不进入本编辑器，保持原样。
func (a *App) beginInlineEdit(date string) {
	// 若正在编辑别的日期，先提交，避免丢失上一条的输入。
	a.commitActiveEdit()

	events, err := a.db.GetEventsByDate(date)
	if err != nil {
		events = nil
	}
	lines := make([]string, 0, len(events)+1)
	for _, ev := range events {
		if ev.Important {
			continue
		}
		lines = append(lines, ev.Title)
	}
	// 末尾留一个空行，光标可直接落在此处新增任务。
	lines = append(lines, "")
	a.inlineEditDate = date
	a.inlineEditText = strings.Join(lines, "\n")
	a.inlineEditFocusSeen = false
	a.markDirty()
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
	a.inlineEditFocusSeen = false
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
	a.inlineEditFocusSeen = false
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
