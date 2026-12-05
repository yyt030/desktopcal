package main

import (
	"fmt"
	"sort"
	"time"

	"desktopcal/internal/model"

	"github.com/egoist/mygo/ui"
)

// view 是主窗口的根视图，MyGo 每帧调用它重建界面。
func (a *App) view(c *ui.Context) {
	// 保存 Context 供异步状态变化触发重绘（如 toast 清除、导入完成）。
	if c.Valid() {
		a.uiCtx = c
	}
	t := getTheme(a.settings.Theme)
	c.SetTheme(c.Theme().WithAccent(t.Accent))

	// 就地编辑的失焦提交延迟到此处执行：此时当前帧已构建完毕，
	// 不在 renderCalendar 的 a.days 遍历中，可安全 loadDays。
	if a.inlineCommitPending {
		a.inlineCommitPending = false
		a.commitActiveEdit()
	}

	ui.Column(c).Fill().Background(t.Background).Children(func() {
		a.renderTitleBar(c, t)
		ui.Box(c).Fill().Children(func() {
			switch a.screen {
			case "settings":
				a.renderSettings(c, t)
			default:
				a.renderCalendar(c, t)
			}
		})
	})
	// 事件编辑器与 toast 作为覆盖层。
	if a.editorOpen {
		a.renderEditor(c, t)
	}
	a.renderToast(c, t)
	a.renderUnmarkConfirm(c, t)
}

// renderTitleBar 自绘标题栏：应用名/年月/导航/操作按钮/窗口控制。
func (a *App) renderTitleBar(c *ui.Context, t ThemeColors) {
	bar := ui.Row(c).Gap(6).Padding(10, 14).Background(t.Surface)
	bar.Children(func() {
		ui.Text(c, "桌面日历").FontSize(15).Bold().TextColor(t.Text)
		ui.Text(c, fmt.Sprintf("%d 年 %d 月", a.year, a.month)).FontSize(14).TextColor(t.TextMuted).Margin(0, 0, 0, 8)
		ui.Spacer(c)
		if ui.Button(c, "今天").Clicked() {
			a.goToday()
		}
		if ui.Button(c, "导入").Clicked() {
			a.onImport()
		}
		if ui.Button(c, "设置").Clicked() {
			a.beginSettingsDraft()
			a.screen = "settings"
		}
		ui.Text(c, "  ").TextColor(t.TextMuted)
		if ui.Button(c, "◀").Clicked() {
			a.prevMonth()
		}
		if ui.Button(c, "▶").Clicked() {
			a.nextMonth()
		}
		ui.Text(c, "  ").TextColor(t.TextMuted)
		if ui.Button(c, "─").Clicked() {
			a.MinimiseWindow()
		}
		maxLabel := "□"
		if ui.Button(c, maxLabel).Clicked() {
			a.MaximiseWindow()
		}
		if ui.Button(c, "×").Clicked() {
			a.CloseWindow()
		}
	})
}

// goToday 跳到今天所在月份。
func (a *App) goToday() {
	now := time.Now()
	a.year, a.month = now.Year(), int(now.Month())
	a.loadDays()
}

func (a *App) prevMonth() {
	a.month--
	if a.month < 1 {
		a.month = 12
		a.year--
	}
	a.loadDays()
}

func (a *App) nextMonth() {
	a.month++
	if a.month > 12 {
		a.month = 1
		a.year++
	}
	a.loadDays()
}

// loadDays 从后端加载当前月的日期格子并转换为视图数据。
func (a *App) loadDays() {
	infos, err := a.GetMonthDays(a.year, a.month)
	if err != nil {
		a.days = nil
		return
	}
	days := make([]*DayView, 0, len(infos))
	for _, d := range infos {
		if d.IsEmpty {
			days = append(days, &DayView{IsEmpty: true})
			continue
		}
		tm, _ := time.Parse(model.DateLayout, d.SolarDate)
		lunarText := ""
		if a.settings.ShowLunar && d.Lunar != nil {
			lunarText = d.Lunar.DayName
			if d.Lunar.Day == 1 && d.Lunar.MonthName != "" {
				lunarText = d.Lunar.MonthName
			}
		}
		if a.settings.ShowSolarTerm && d.SolarTerm != "" {
			lunarText = d.SolarTerm
		}
		allEvents := append([]*model.Event(nil), d.Events...)
		sort.SliceStable(allEvents, func(i, j int) bool {
			if allEvents[i].Completed != allEvents[j].Completed {
				return !allEvents[i].Completed
			}
			return allEvents[i].StartTime < allEvents[j].StartTime
		})
		// 重要日子只在农历后单独标记，不再进入下方事件列表，避免重复显示。
		var events, important []*model.Event
		for _, ev := range allEvents {
			if ev.Important {
				important = append(important, ev)
			} else {
				events = append(events, ev)
			}
		}
		days = append(days, &DayView{
			Date: d.SolarDate, DayNum: tm.Day(), IsToday: d.IsToday,
			IsCurrent: d.IsCurrent, LunarText: lunarText,
			SolarTerm: d.SolarTerm, BgColor: d.BgColor, Events: events, Important: important,
		})
	}
	a.days = days
}

// renderCalendar 渲染月历：星期行 + 日期网格。
