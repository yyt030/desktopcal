package main

import (
	"fmt"

	"desktopcal/internal/model"
	"github.com/egoist/mygo/ui"
)

func (a *App) renderCalendar(c *ui.Context, t ThemeColors) {
	col := ui.Column(c).Fill().Padding(12).Gap(6)
	col.Children(func() {
		// 星期行
		weekStarts := []string{"一", "二", "三", "四", "五", "六", "日"}
		if a.settings.FirstDayOfWeek == 0 {
			weekStarts = []string{"日", "一", "二", "三", "四", "五", "六"}
		}
		ui.Grid(c).Columns(7).Gap(4).Children(func() {
			for _, w := range weekStarts {
				color := t.TextMuted
				if w == "六" || w == "日" {
					color = t.Weekend
				}
				ui.Text(c, w).FontSize(13).TextColor(color).TextAlign(ui.Center)
			}
		})
		// 日期格子
		ui.Grid(c).Columns(7).GridRows((len(a.days) + 6) / 7).Gap(4).Grow(1).Children(func() {
			for _, day := range a.days {
				a.renderDayCell(c, t, day)
			}
		})
	})
}

// renderDayCell 渲染单个日期格子。
func (a *App) renderDayCell(c *ui.Context, t ThemeColors, day *DayView) {
	cell := ui.Column(c).Gap(2).Padding(5).Radius(6).Border(1, t.Border)
	if day.IsEmpty {
		cell.Background(t.Background)
		cell.Children(func() {})
		return
	}
	// 背景色优先用自定义背景，其次今天高亮。
	if day.BgColor != "" {
		cell.Background(ui.Hex(day.BgColor).Alpha(0.18))
	} else if day.IsToday {
		cell.Background(t.TodayBg).Border(1, t.TodayBorder)
	} else {
		cell.Background(t.Surface)
	}
	if !day.IsCurrent {
		cell.Opacity(0.35)
	}

	cell.Children(func() {
		// 日期数字 + 农历
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			numColor := t.Text
			if !day.IsCurrent {
				numColor = t.OtherMonth
			}
			ui.Text(c, fmt.Sprintf("%d", day.DayNum)).FontSize(float32(a.settings.CalendarFontSize)).TextColor(numColor)
			if day.LunarText != "" {
				ui.Text(c, day.LunarText).FontSize(11).TextColor(t.TextMuted)
			}
			// 重要日子：紧跟农历后用彩色小标签标记。
			a.renderImportantTag(c, t, day)
		})
		// 就地编辑态：直接渲染多行输入框，每行一条任务。
		if a.inlineEditDate == day.Date {
			input := ui.TextArea(c, &a.inlineEditText).AutoFocus().Grow(1).FontSize(11)
			if input.Focused() {
				a.inlineEditFocusSeen = true
			}
			// Esc 放弃编辑。
			if input.Shortcut(0, ui.KeyEscape) {
				a.cancelInlineEdit()
			} else if a.inlineEditFocusSeen && !input.Focused() {
				// 失焦：自动保存。提交内部会 loadDays，不能在构建期直接改数据，
				// 这里只做标记，具体提交延迟到下一帧由 flushInlineCommit 执行。
				a.inlineCommitPending = true
			}
			return
		}
		// 普通态：事件列表（最多显示若干条），双击任务行切换完成态。
		maxShow := 4
		for i, ev := range day.Events {
			if i >= maxShow {
				ui.Text(c, fmt.Sprintf("+%d", len(day.Events)-maxShow)).FontSize(10).TextColor(t.TextMuted)
				break
			}
			a.renderEventLine(c, t, ev)
		}
	})
	// 双击格子空白进入就地编辑；单击选中（记录日期）。
	if a.inlineEditDate == day.Date {
		return // 编辑态下不响应格子双击/单击，避免打断输入
	}
	if cell.DoubleClicked() {
		a.beginInlineEdit(day.Date)
	} else if cell.Clicked() {
		a.selectedDate = day.Date
		// 点击其它格子导致编辑框失焦时，由上面的失焦分支处理；这里兜底提交。
		if a.inlineEditDate != "" && a.inlineEditDate != day.Date {
			a.inlineCommitPending = true
		}
	}
}

// renderEventLine 渲染一条事件。
// 单击行首圆圈切换完成态（官网“结束”功能，立即生效无需保存）；
// 双击任务文字则由格子处理，进入就地编辑改文字。
func (a *App) renderEventLine(c *ui.Context, t ThemeColors, ev *model.Event) {
	line := ui.Row(c).Gap(4).AlignItems(ui.Center)
	line.Children(func() {
		// 完成状态圆圈：○ 未完成 / ✓ 已完成，单击即切换。
		if ui.Button(c, boolMark(ev.Completed)).Clicked() {
			a.toggleTaskDone(ev)
			return
		}
		txt := ui.Text(c, ev.Title).FontSize(11).TextColor(t.Text)
		if ev.Completed {
			txt.Strikethrough().TextColor(t.TextMuted)
		}
	})
}

// renderImportantTag 在农历后面渲染重要日子的彩色小标签。
// 只显示首条标题（避免格子溢出），多条时追加 +N；颜色取事件自身颜色。
// 点击标签弹出二次确认，确认后取消该日期所有重要标记（改为普通事件）。
func (a *App) renderImportantTag(c *ui.Context, t ThemeColors, day *DayView) {
	if !a.settings.ShowImportant || len(day.Important) == 0 {
		return
	}
	first := day.Important[0]
	color := t.Weekend
	if first.Color != "" {
		color = ui.Hex(first.Color)
	}
	label := "✦ " + first.Title
	if len(day.Important) > 1 {
		label += fmt.Sprintf(" +%d", len(day.Important)-1)
	}
	if ui.Button(c, label).FontSize(10).TextColor(color).MaxWidth(96).ClipX().Clicked() {
		a.pendingUnmarkDate = day.Date
		a.markDirty()
	}
}

// unmarkImportant 把指定日期的所有重要事件改为普通事件，用于「点击标签取消」流程。
func (a *App) unmarkImportant(date string) error {
	events, err := a.db.GetEventsByDate(date)
	if err != nil {
		return err
	}
	changed := false
	for _, ev := range events {
		if ev.Important {
			ev.Important = false
			ev.Completed = false
			ev.Color = eventDefaultColor
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return a.db.BatchSaveEvents(date, events)
}

// renderUnmarkConfirm 底部确认条：点击重要日子标签后，确认是否取消该日期的重要标记。
func (a *App) renderUnmarkConfirm(c *ui.Context, t ThemeColors) {
	if a.pendingUnmarkDate == "" {
		return
	}
	ui.Box(c).Absolute().Bottom(24).Left(0).Right(0).Justify(ui.Center).Children(func() {
		ui.Row(c).Gap(12).Padding(12, 18).Radius(8).Background(t.Surface).Border(1, t.Border).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "取消 "+a.pendingUnmarkDate+" 的重要标记？").FontSize(13).TextColor(t.Text)
			if ui.Button(c, "取消").Clicked() {
				a.pendingUnmarkDate = ""
				a.markDirty()
			}
			if ui.PrimaryButton(c, "确认").Clicked() {
				date := a.pendingUnmarkDate
				if err := a.unmarkImportant(date); err != nil {
					a.showToast("取消失败：" + err.Error())
				} else {
					a.showToast("已取消重要标记")
					a.loadDays()
				}
				a.pendingUnmarkDate = ""
				a.markDirty()
			}
		})
	})
}

// renderToast 底部提示，3 秒后自动消失。
func (a *App) renderToast(c *ui.Context, t ThemeColors) {
	if a.toast == "" {
		return
	}
	ui.Box(c).Absolute().Bottom(24).Left(0).Right(0).Justify(ui.Center).Children(func() {
		ui.Box(c).Padding(10, 18).Radius(8).Background(t.Inverse).Children(func() {
			ui.Text(c, a.toast).TextColor(t.InverseText).FontSize(13)
		})
	})
}
