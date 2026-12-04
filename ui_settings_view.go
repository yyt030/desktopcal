package main

import "desktopcal/internal/model"

// settingsViewToModel 把 UI 设置视图转换回 model.Settings。
func settingsViewToModel(v *SettingsView) *model.Settings {
	return &model.Settings{
		Opacity: v.Opacity, Width: v.Width, Height: v.Height, Theme: v.Theme,
		AlwaysTop: v.AlwaysTop, FontSize: v.FontSize, FontFamily: v.FontFamily,
		CalendarFontSize: v.CalendarFontSize, CalendarFontFamily: v.CalendarFontFamily,
		FirstDayOfWeek: v.FirstDayOfWeek, ShowLunar: v.ShowLunar, ShowSolarTerm: v.ShowSolarTerm,
		ShowImportant: v.ShowImportant, LayoutMode: v.LayoutMode, Hotkey: v.Hotkey, CloseToTray: v.CloseToTray,
		AutoStart: v.AutoStart, ExportPath: v.ExportPath,
		EditorWidth: v.EditorWidth, EditorHeight: v.EditorHeight,
	}
}

// draftOrCurrent 返回设置草稿；若尚未创建则从当前设置初始化。
func (a *App) draftOrCurrent() *SettingsView {
	if settingsDraft == nil {
		a.beginSettingsDraft()
	}
	return settingsDraft
}
