package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// openEditor 双击日期格子时打开编辑框，把该日期的普通任务逐行填入缓冲区。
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
	a.editorOpen = true
}

// renderEditor 渲染编辑框（模态覆盖层）。
// 仿官网 DesktopCal：单个纯文本框，每行一条任务，无标题/说明/背景色等多余层次；
// 完成态在日历格子上单击圆圈切换。文本框用 Modal 自带面板，仅一层容器。
func (a *App) renderEditor(c *ui.Context, t ThemeColors) {
	ui.Modal(c, &a.editorOpen, func() {
		ui.Column(c).Width(520).Gap(12).Children(func() {
			// 唯一的输入框：每行一条任务，自动聚焦。
			input := ui.TextArea(c, &a.inlineEditText).MinHeight(300).Grow(1).FontSize(15).AutoFocus()
			// Esc 放弃编辑。
			if input.Shortcut(0, ui.KeyEscape) {
				a.cancelInlineEdit()
				a.editorOpen = false
			}
			// 底部仅保留取消/保存。
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "取消").Clicked() {
					a.cancelInlineEdit()
					a.editorOpen = false
				}
				if ui.PrimaryButton(c, "保存").Clicked() {
					a.commitActiveEdit()
					a.editorOpen = false
				}
			})
		})
	})
}
