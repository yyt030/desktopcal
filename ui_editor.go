package main

import (
	"strings"

	"desktopcal/internal/importer"
	"desktopcal/internal/model"

	"github.com/egoist/mygo/ui"
)

// openEditor 打开指定日期的事件编辑器，把已有事件转为可编辑行。
func (a *App) openEditor(date string) {
	a.editingDate = date
	events, err := a.GetEventsByDate(date)
	if err != nil {
		events = nil
	}
	lines := make([]*editorLine, 0, len(events)+1)
	for _, ev := range events {
		lines = append(lines, &editorLine{Text: ev.Title, Completed: ev.Completed, Important: ev.Important})
	}
	lines = append(lines, &editorLine{}) // 末尾追加空行
	a.editorLines = lines
	a.editorBgColor = a.getDayBackground(date)
	a.editorDirty = false
	a.editorOpen = true
}

// getDayBackground 读取指定日期的背景色。
func (a *App) getDayBackground(date string) string {
	for _, d := range a.days {
		if d.Date == date {
			return d.BgColor
		}
	}
	return ""
}

// saveEditor 把编辑器内容事务覆盖写入指定日期。
func (a *App) saveEditor() {
	date := a.editingDate
	events := make([]*model.Event, 0, len(a.editorLines))
	for _, line := range a.editorLines {
		title := strings.TrimSpace(line.Text)
		if title == "" {
			continue
		}
		completed := line.Completed
		color := eventDefaultColor
		if line.Important {
			// 重要日子是纯警示标记，无完成状态，固定用重要色。
			completed = false
			color = importer.DefaultImportantColor
		}
		events = append(events, &model.Event{
			Title:     title,
			Date:      date,
			Color:     color,
			Completed: completed,
			Important: line.Important,
		})
	}
	if err := a.BatchSaveEvents(date, events); err != nil {
		a.showToast("保存失败：" + err.Error())
	} else {
		if a.editorBgColor != "" {
			_ = a.SetDayBackground(date, a.editorBgColor)
		}
		a.showToast("已保存")
	}
	a.editorOpen = false
	a.loadDays()
}

// renderEditor 渲染事件编辑器（模态覆盖层）。
func (a *App) renderEditor(c *ui.Context, t ThemeColors) {
	ui.Modal(c, &a.editorOpen, func() {
		ui.Column(c).Width(360).Padding(20).Gap(12).Background(t.Surface).Radius(12).Children(func() {
			ui.Text(c, "编辑 "+a.editingDate).FontSize(17).Bold().TextColor(t.Text)
			// 农历/节气信息
			if day := a.findDay(a.editingDate); day != nil {
				if day.LunarText != "" {
					ui.Text(c, day.LunarText).FontSize(12).TextColor(t.TextMuted)
				}
			}
			// 事件行（每行：完成切换 + 文本输入）
			removeIdx := -1
			for i, line := range a.editorLines {
				idx := i
				row := ui.Row(c).Gap(6).AlignItems(ui.Center)
				row.Children(func() {
					// 重要日子是纯警示标记，无完成状态，不显示完成按钮。
					if !line.Important {
						if ui.Button(c, boolMark(line.Completed)).Clicked() {
							line.Completed = !line.Completed
							a.editorDirty = true
						}
					}
					// 重要日子切换：星标。
					if ui.Button(c, importantMark(line.Important)).Clicked() {
						line.Important = !line.Important
						if line.Important {
							line.Completed = false
						}
						a.editorDirty = true
					}
					if ui.TextInput(c, &line.Text).Grow(1).Submitted() {
						// 回车：插入新行
						a.editorLines = insertLine(a.editorLines, idx+1)
						a.editorDirty = true
					}
					if ui.Button(c, "×").Clicked() {
						removeIdx = idx
					}
				})
			}
			if removeIdx >= 0 && len(a.editorLines) > 1 {
				a.editorLines = append(a.editorLines[:removeIdx], a.editorLines[removeIdx+1:]...)
				a.editorDirty = true
			}
			// 背景色选择
			ui.Text(c, "背景色").FontSize(12).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Children(func() {
				for _, bg := range presetBackgrounds {
					label := "● " + bg.Name
					if ui.Button(c, label).Clicked() {
						a.editorBgColor = bg.Color
						a.editorDirty = true
					}
				}
				if ui.Button(c, "清除").Clicked() {
					a.editorBgColor = ""
					a.editorDirty = true
				}
			})
			// 底部按钮
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.editorOpen = false
				}
				if ui.PrimaryButton(c, "保存").Clicked() {
					a.saveEditor()
				}
			})
		})
	})
}
