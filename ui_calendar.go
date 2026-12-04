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
		// 事件列表（最多显示若干条）
		maxShow := 4
		for i, ev := range day.Events {
			if i >= maxShow {
				ui.Text(c, fmt.Sprintf("+%d", len(day.Events)-maxShow)).FontSize(10).TextColor(t.TextMuted)
				break
			}
			a.renderEventLine(c, t, ev)
		}
	})
	// 双击打开编辑器；单击选中（记录日期）。
	if cell.DoubleClicked() {
		a.openEditor(day.Date)
	} else if cell.Clicked() {
		a.selectedDate = day.Date
	}
}

// renderEventLine 渲染一条事件（完成态删除线 + 颜色点）。
func (a *App) renderEventLine(c *ui.Context, t ThemeColors, ev *model.Event) {
	line := ui.Row(c).Gap(4).AlignItems(ui.Center)
	line.Children(func() {
		dotColor := t.Accent
		if ev.Color != "" {
			dotColor = ui.Hex(ev.Color)
		}
		ui.Box(c).Size(6, 6).Radius(3).Background(dotColor)
		txt := ui.Text(c, ev.Title).FontSize(11).TextColor(t.Text)
		if ev.Completed {
			txt.Strikethrough().TextColor(t.TextMuted)
		}
	})
}

// renderImportantTag 在农历后面渲染重要日子的彩色小标签。
// 只显示首条标题（避免格子溢出），多条时追加 +N；颜色取事件自身颜色。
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
	ui.Text(c, label).FontSize(10).TextColor(color).MaxWidth(96).ClipX()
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
