package main

import (
	"fmt"

	"desktopcal/internal/model"

	"github.com/egoist/mygo"
)

// calendarSettingKeys 是渲染月视图所需的最小设置集合。
var calendarSettingKeys = []string{"layout_mode", "first_day_of_week"}

// calendarSettingKeys 是渲染月视图所需的最小设置集合。

// settingsSpec 是所有可持久化设置项的唯一声明，读写共用。
var settingsSpec = []settingCodec{
	intSetting("opacity", func(s *model.Settings) *int { return &s.Opacity }),
	intSetting("width", func(s *model.Settings) *int { return &s.Width }),
	intSetting("height", func(s *model.Settings) *int { return &s.Height }),
	intSetting("font_size", func(s *model.Settings) *int { return &s.FontSize }),
	stringSetting("font_family", func(s *model.Settings) *string { return &s.FontFamily }),
	intSetting("calendar_font_size", func(s *model.Settings) *int { return &s.CalendarFontSize }),
	stringSetting("calendar_font_family", func(s *model.Settings) *string { return &s.CalendarFontFamily }),
	intSetting("first_day_of_week", func(s *model.Settings) *int { return &s.FirstDayOfWeek }),
	stringSetting("theme", func(s *model.Settings) *string { return &s.Theme }),
	stringSetting("layout_mode", func(s *model.Settings) *string { return &s.LayoutMode }),
	stringSetting("hotkey", func(s *model.Settings) *string { return &s.Hotkey }),
	stringSetting("export_path", func(s *model.Settings) *string { return &s.ExportPath }),
	boolSetting("always_top", func(s *model.Settings) *bool { return &s.AlwaysTop }),
	boolSetting("show_lunar", func(s *model.Settings) *bool { return &s.ShowLunar }),
	boolSetting("show_solar_term", func(s *model.Settings) *bool { return &s.ShowSolarTerm }),
	boolSetting("show_important", func(s *model.Settings) *bool { return &s.ShowImportant }),
	boolSetting("close_to_tray", func(s *model.Settings) *bool { return &s.CloseToTray }),
	boolSetting("auto_start", func(s *model.Settings) *bool { return &s.AutoStart }),
	intSetting("editor_width", func(s *model.Settings) *int { return &s.EditorWidth }),
	intSetting("editor_height", func(s *model.Settings) *int { return &s.EditorHeight }),
}

func (a *App) GetSettings() *model.Settings {
	s := model.DefaultSettings()
	stored, err := a.db.GetSettings(settingKeys())
	if err != nil {
		return s
	}
	for _, item := range settingsSpec {
		if raw, ok := stored[item.key()]; ok && raw != "" {
			item.decode(s, raw)
		}
	}
	return s
}

func (a *App) SaveSettings(s *model.Settings) error {
	if s == nil {
		return fmt.Errorf("设置不能为空")
	}
	old := a.GetSettings()
	values := make(map[string]string, len(settingsSpec))
	for _, item := range settingsSpec {
		values[item.key()] = item.encode(s)
	}
	if err := a.db.SetSettings(values); err != nil {
		return err
	}
	if old.Hotkey != s.Hotkey {
		re_registerGlobalHotkey(s.Hotkey)
	}
	if old.AutoStart != s.AutoStart {
		if err := mygo.App.SetOpenAtLogin(s.AutoStart); err != nil {
			return fmt.Errorf("设置开机自启动失败: %w", err)
		}
	}
	// 通知 UI 重新应用设置（字体、主题、透明度、置顶等）。
	a.reloadSettings()
	a.markDirty()
	return nil
}

// settingKeys 返回全部设置项的键名，用于一次性批量读取。
func settingKeys() []string {
	keys := make([]string, len(settingsSpec))
	for i, item := range settingsSpec {
		keys[i] = item.key()
	}
	return keys
}

func (a *App) SaveEditorSize(width, height int) error {
	if width < 300 || height < 200 {
		return nil
	}
	s := a.GetSettings()
	s.EditorWidth = width
	s.EditorHeight = height
	return a.SaveSettings(s)
}

// ResetSettings 清空全部持久化设置并返回默认值，同时触发快捷键/自启动等副作用。
func (a *App) ResetSettings() (*model.Settings, error) {
	old := a.GetSettings()
	if err := a.db.ClearSettings(); err != nil {
		return nil, err
	}
	def := model.DefaultSettings()
	if old.Hotkey != def.Hotkey {
		re_registerGlobalHotkey(def.Hotkey)
	}
	if old.AutoStart != def.AutoStart {
		if err := mygo.App.SetOpenAtLogin(def.AutoStart); err != nil {
			return nil, fmt.Errorf("重置开机自启动失败: %w", err)
		}
	}
	a.reloadSettings()
	a.markDirty()
	return def, nil
}
