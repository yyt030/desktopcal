package main

import (
	"desktopcal/internal/model"
)

// SettingsView 是当前生效的设置视图。MyGo 原生 UI 直接读取这些值渲染。
type SettingsView struct {
	Opacity            int
	Width              int
	Height             int
	Theme              string
	AlwaysTop          bool
	FontSize           int
	FontFamily         string
	CalendarFontSize   int
	CalendarFontFamily string
	FirstDayOfWeek     int
	ShowLunar          bool
	ShowSolarTerm      bool
	ShowImportant      bool
	LayoutMode         string
	Hotkey             string
	CloseToTray        bool
	AutoStart          bool
	ExportPath         string
	EditorWidth        int
	EditorHeight       int
}

// settingsToView 把 model.Settings 转换为 UI 视图。
func settingsToView(s *model.Settings) *SettingsView {
	return &SettingsView{
		Opacity: s.Opacity, Width: s.Width, Height: s.Height, Theme: s.Theme,
		AlwaysTop: s.AlwaysTop, FontSize: s.FontSize, FontFamily: s.FontFamily,
		CalendarFontSize: s.CalendarFontSize, CalendarFontFamily: s.CalendarFontFamily,
		FirstDayOfWeek: s.FirstDayOfWeek, ShowLunar: s.ShowLunar, ShowSolarTerm: s.ShowSolarTerm,
		ShowImportant: s.ShowImportant, LayoutMode: s.LayoutMode, Hotkey: s.Hotkey, CloseToTray: s.CloseToTray,
		AutoStart: s.AutoStart, ExportPath: s.ExportPath,
		EditorWidth: s.EditorWidth, EditorHeight: s.EditorHeight,
	}
}

// DayView 是一个日期格子的视图数据，由 DayInfo 转换而来。
type DayView struct {
	Date      string
	DayNum    int
	IsToday   bool
	IsCurrent bool
	IsEmpty   bool
	LunarText string
	SolarTerm string
	BgColor   string
	Events    []*model.Event
	Important []*model.Event // 重要日子：在农历后单独标记
}

// editorLine 是事件编辑器中的一行。
type editorLine struct {
	Text      string
	Completed bool
	Important bool
}

// GetDefaultHotkey 返回平台默认快捷键。
func GetDefaultHotkey() string { return model.DefaultHotkey() }

// reloadSettings 从数据库重新加载设置到 UI 视图。
func (a *App) reloadSettings() {
	a.settings = settingsToView(a.GetSettings())
}

// markDirty 从任意 goroutine 请求重绘。view 首次构建时保存 Context，
// 之后异步状态变化（toast、导入完成、跨日）通过它触发重绘。
func (a *App) markDirty() {
	if a.uiCtx != nil {
		a.uiCtx.Invalidate()
	}
}
