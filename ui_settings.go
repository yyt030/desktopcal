package main

import (
	"github.com/egoist/mygo/ui"
)

// renderSettings 渲染设置面板：左侧导航 + 右侧分页内容。
func (a *App) renderSettings(c *ui.Context, t ThemeColors) {
	pages := []string{"布局", "外观", "窗口", "数据", "系统", "关于"}
	ui.Row(c).Fill().Gap(0).Children(func() {
		// 左侧导航
		ui.Column(c).Width(130).Padding(10).Gap(4).Background(t.Surface).Children(func() {
			for i, p := range pages {
				page := i
				label := p
				btn := ui.Button(c, label)
				if page == a.settingsPage {
					btn.Background(t.Accent)
				}
				if btn.Clicked() {
					a.settingsPage = page
				}
			}
			ui.Spacer(c)
			if ui.Button(c, "← 返回").Clicked() {
				a.screen = "calendar"
				a.discardSettingsDraft()
			}
		})
		// 右侧分页内容
		ui.Column(c).Fill().Padding(20).Gap(12).Children(func() {
			switch a.settingsPage {
			case 0:
				a.renderLayoutSettings(c, t)
			case 1:
				a.renderAppearanceSettings(c, t)
			case 2:
				a.renderWindowSettings(c, t)
			case 3:
				a.renderDataSettings(c, t)
			case 4:
				a.renderSystemSettings(c, t)
			case 5:
				a.renderAboutSettings(c, t)
			}
			ui.Spacer(c)
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "重置默认").Clicked() {
					a.resetSettings()
				}
				if ui.Button(c, "取消").Clicked() {
					a.screen = "calendar"
					a.discardSettingsDraft()
				}
				if ui.PrimaryButton(c, "保存").Clicked() {
					a.applySettings()
					a.screen = "calendar"
				}
			})
		})
	})
}

// draft 设置编辑草稿：进入设置页时复制当前设置，保存时才写入。
var settingsDraft *SettingsView

func (a *App) beginSettingsDraft() {
	v := *a.settings
	settingsDraft = &v
}

func (a *App) discardSettingsDraft() {
	settingsDraft = nil
}

func (a *App) applySettings() {
	if settingsDraft == nil {
		return
	}
	model := settingsViewToModel(settingsDraft)
	if err := a.SaveSettings(model); err != nil {
		a.showToast("保存设置失败：" + err.Error())
	} else {
		a.showToast("设置已保存")
	}
	settingsDraft = nil
}

func (a *App) resetSettings() {
	def, err := a.ResetSettings()
	if err != nil {
		a.showToast("重置失败：" + err.Error())
		return
	}
	settingsDraft = settingsToView(def)
	a.reloadSettings()
	a.showToast("已恢复默认设置")
}
