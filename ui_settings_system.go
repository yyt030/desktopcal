package main

import (
	"fmt"

	"desktopcal/internal/model"
	"github.com/egoist/mygo/ui"
)

// renderWindowSettings 窗口设置：尺寸、置顶。
func (a *App) renderWindowSettings(c *ui.Context, t ThemeColors) {
	d := a.draftOrCurrent()
	ui.Text(c, "窗口").FontSize(18).Bold().TextColor(t.Text)

	width := float64(d.Width)
	ui.Text(c, fmt.Sprintf("窗口宽度：%d", d.Width)).FontSize(13).TextColor(t.TextMuted)
	ui.Slider(c, &width, 800, 1600).Step(50)
	d.Width = int(width)

	height := float64(d.Height)
	ui.Text(c, fmt.Sprintf("窗口高度：%d", d.Height)).FontSize(13).TextColor(t.TextMuted)
	ui.Slider(c, &height, 500, 1000).Step(50)
	d.Height = int(height)

	ui.Checkbox(c, &d.AlwaysTop, "窗口始终置顶")
	ui.Text(c, "尺寸调整在保存后下次启动时生效。").FontSize(11).TextColor(t.TextMuted)
}

// renderDataSettings 数据设置：数据库路径、导出路径、导出范围、立即导出。
func (a *App) renderDataSettings(c *ui.Context, t ThemeColors) {
	d := a.draftOrCurrent()
	ui.Text(c, "数据").FontSize(18).Bold().TextColor(t.Text)

	ui.Text(c, "数据库路径").FontSize(13).TextColor(t.TextMuted)
	ui.Text(c, a.GetDatabasePath()).FontSize(11).TextColor(t.TextMuted).Selectable()

	ui.Text(c, "导出目录").FontSize(13).TextColor(t.TextMuted)
	ui.Row(c).Gap(8).Children(func() {
		ui.TextInput(c, &d.ExportPath).Grow(1)
		if ui.Button(c, "选择...").Clicked() {
			go func() {
				if dir, err := a.PickDirectory(); err == nil && dir != "" {
					d.ExportPath = dir
					a.markDirty()
				}
			}()
		}
	})

	ui.Text(c, "导出范围").FontSize(13).TextColor(t.TextMuted)
	ui.Segmented(c, &a.exportRange, "当月", "半年")

	if ui.Button(c, "立即导出").Clicked() {
		go func() {
			var err error
			if a.exportRange == 1 {
				// 半年：从当前月往前推 5 个月。
				sy, sm := a.year, a.month-5
				for sm <= 0 {
					sm += 12
					sy--
				}
				err = a.ExportDataRangeToFile(sy, sm, a.year, a.month)
			} else {
				err = a.ExportDataToFile(a.year, a.month)
			}
			if err != nil {
				a.showToast("导出失败：" + err.Error())
			} else {
				a.showToast("导出成功")
			}
		}()
	}
}

// renderSystemSettings 系统设置：快捷键、关闭到托盘、开机自启。
func (a *App) renderSystemSettings(c *ui.Context, t ThemeColors) {
	d := a.draftOrCurrent()
	ui.Text(c, "系统").FontSize(18).Bold().TextColor(t.Text)

	ui.Text(c, "全局快捷键").FontSize(13).TextColor(t.TextMuted)
	ui.Row(c).Gap(8).Children(func() {
		ui.TextInput(c, &d.Hotkey).Grow(1)
		if ui.Button(c, "重置").Clicked() {
			d.Hotkey = model.DefaultHotkey()
		}
	})

	ui.Checkbox(c, &d.CloseToTray, "关闭窗口时隐藏到托盘")
	ui.Checkbox(c, &d.AutoStart, "开机自动启动")
	ui.Text(c, "快捷键格式：ctrl+shift+c / cmd+shift+c").FontSize(11).TextColor(t.TextMuted)
}

// renderAboutSettings 关于页。
func (a *App) renderAboutSettings(c *ui.Context, t ThemeColors) {
	ui.Text(c, "关于").FontSize(18).Bold().TextColor(t.Text)
	ui.Text(c, "桌面日历").FontSize(16).Bold().TextColor(t.Text)
	ui.Text(c, "版本："+GetVersion()).FontSize(13).TextColor(t.TextMuted)
	ui.Text(c, "基于 MyGo 原生 UI 构建。").FontSize(13).TextColor(t.TextMuted)
}
