package main

import (
	"github.com/egoist/mygo/ui"
)

// renderLayoutSettings 布局设置：显示模式、周首、农历/节气开关。
func (a *App) renderLayoutSettings(c *ui.Context, t ThemeColors) {
	d := a.draftOrCurrent()
	ui.Text(c, "布局").FontSize(18).Bold().TextColor(t.Text)

	ui.Text(c, "日历布局").FontSize(13).TextColor(t.TextMuted)
	layoutIdx := 0
	if d.LayoutMode == "compact" {
		layoutIdx = 1
	}
	ui.Segmented(c, &layoutIdx, "宽松", "紧凑")
	if layoutIdx == 0 {
		d.LayoutMode = "loose"
	} else {
		d.LayoutMode = "compact"
	}

	ui.Text(c, "每周起始日").FontSize(13).TextColor(t.TextMuted)
	weekIdx := d.FirstDayOfWeek // 0=周日, 1=周一
	// Segmented 索引 0=周一, 1=周日
	segIdx := 0
	if weekIdx == 0 {
		segIdx = 1
	}
	ui.Segmented(c, &segIdx, "周一", "周日")
	if segIdx == 0 {
		d.FirstDayOfWeek = 1
	} else {
		d.FirstDayOfWeek = 0
	}

	ui.Row(c).Gap(16).Children(func() {
		ui.Checkbox(c, &d.ShowLunar, "显示农历")
		ui.Checkbox(c, &d.ShowSolarTerm, "显示节气")
	})
	ui.Row(c).Gap(16).Children(func() {
		ui.Checkbox(c, &d.ShowImportant, "农历后标记重要日子")
	})
}

// renderAppearanceSettings 外观设置：主题、透明度、字号、字体。
func (a *App) renderAppearanceSettings(c *ui.Context, t ThemeColors) {
	d := a.draftOrCurrent()
	ui.Text(c, "外观").FontSize(18).Bold().TextColor(t.Text)

	ui.Text(c, "主题").FontSize(13).TextColor(t.TextMuted)
	themes := []string{"dark", "light", "blue", "green"}
	themeIdx := indexOf(themes, d.Theme)
	ui.Segmented(c, &themeIdx, themes...)
	if themeIdx >= 0 && themeIdx < len(themes) {
		d.Theme = themes[themeIdx]
	}

	opacity := float64(d.Opacity)
	ui.Text(c, "窗口透明度").FontSize(13).TextColor(t.TextMuted)
	ui.Slider(c, &opacity, 30, 100).Step(1)
	d.Opacity = int(opacity)

	fontSize := float64(d.FontSize)
	ui.Text(c, "事件字号").FontSize(13).TextColor(t.TextMuted)
	ui.Slider(c, &fontSize, 10, 24).Step(1)
	d.FontSize = int(fontSize)

	calFontSize := float64(d.CalendarFontSize)
	ui.Text(c, "日历字号").FontSize(13).TextColor(t.TextMuted)
	ui.Slider(c, &calFontSize, 10, 24).Step(1)
	d.CalendarFontSize = int(calFontSize)

	ui.Text(c, "字体默认使用系统字体。").FontSize(11).TextColor(t.TextMuted)
}

func indexOf(list []string, v string) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return 0
}
