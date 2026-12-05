package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// openEditor 双击日期格子时打开大编辑框，把该日期的普通任务逐行填入缓冲区。
// 重要日子由 Excel 导入、在农历后单独标记，不进入本编辑器，保持原样。
func (a *App) openEditor(date string) {
	a.inlineEditDate = date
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
	a.inlineEditText = strings.Join(lines, "\n")
	a.editorBgColor = a.getDayBackground(date)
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

// renderEditor 渲染大编辑框（模态覆盖层）。
// 仿官网：单个纯文本框，每行一条任务，无逐行小按钮；完成态在日历格子上单击圆圈切换。
func (a *App) renderEditor(c *ui.Context, t ThemeColors) {
	ui.Modal(c, &a.editorOpen, func() {
		ui.Column(c).Width(560).Padding(22).Gap(12).Background(t.Surface).Radius(12).Children(func() {
			// 标题 + 农历信息
			ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
				ui.Text(c, "编辑 "+a.inlineEditDate).FontSize(18).Bold().TextColor(t.Text)
				if day := a.findDay(a.inlineEditDate); day != nil && day.LunarText != "" {
					ui.Text(c, day.LunarText).FontSize(12).TextColor(t.TextMuted)
				}
			})
			// 大文本框：每行一条任务。
			input := ui.TextArea(c, &a.inlineEditText).MinHeight(300).Grow(1).FontSize(14).AutoFocus()
			// Esc 放弃编辑。
			if input.Shortcut(0, ui.KeyEscape) {
				a.cancelInlineEdit()
				a.editorOpen = false
			}
			ui.Text(c, "每行一条任务 · 回车换行 · 点击「保存」生效，Esc 放弃").FontSize(11).TextColor(t.TextMuted)

			// 背景色选择
			ui.Text(c, "背景色").FontSize(12).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Children(func() {
				for _, bg := range presetBackgrounds {
					label := "● " + bg.Name
					if ui.Button(c, label).Clicked() {
						a.editorBgColor = bg.Color
					}
				}
				if ui.Button(c, "清除").Clicked() {
					a.editorBgColor = ""
				}
			})

			// 底部按钮
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.cancelInlineEdit()
					a.editorOpen = false
				}
				if ui.PrimaryButton(c, "保存").Clicked() {
					date := a.inlineEditDate
					// 先写背景色，commitActiveEdit 内部的 loadDays 会一并刷新显示。
					_ = a.SetDayBackground(date, a.editorBgColor)
					a.commitActiveEdit()
					a.editorOpen = false
				}
			})
		})
	})
}
