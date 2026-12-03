package main

import "github.com/egoist/mygo/ui"

// ThemeColors 是一套主题的颜色集合。
type ThemeColors struct {
	Background   ui.Color
	Surface      ui.Color
	SurfaceHover ui.Color
	Border       ui.Color
	Text         ui.Color
	TextMuted    ui.Color
	Weekend      ui.Color
	TodayBg      ui.Color
	TodayBorder  ui.Color
	Accent       ui.Color
	OtherMonth   ui.Color
	Inverse      ui.Color
	InverseText  ui.Color
}

// getTheme 根据主题名返回颜色集合。
func getTheme(name string) ThemeColors {
	switch name {
	case "light":
		return ThemeColors{
			Background:   ui.Hex("#f5f5f7"),
			Surface:      ui.Hex("#ffffff"),
			SurfaceHover: ui.Hex("#e8e8ed"),
			Border:       ui.Hex("#d2d2d7"),
			Text:         ui.Hex("#1d1d1f"),
			TextMuted:    ui.Hex("#86868b"),
			Weekend:      ui.Hex("#d4453a"),
			TodayBg:      ui.Hex("#e3f2fd"),
			TodayBorder:  ui.Hex("#2196f3"),
			Accent:       ui.Hex("#4a90d9"),
			OtherMonth:   ui.Hex("#b0b0b5"),
			Inverse:      ui.Hex("#1d1d1f"),
			InverseText:  ui.Hex("#ffffff"),
		}
	case "blue":
		return ThemeColors{
			Background:   ui.Hex("#0f1b2d"),
			Surface:      ui.Hex("#17263d"),
			SurfaceHover: ui.Hex("#203452"),
			Border:       ui.Hex("#2c4260"),
			Text:         ui.Hex("#e8eef7"),
			TextMuted:    ui.Hex("#8aa0bd"),
			Weekend:      ui.Hex("#ff8a80"),
			TodayBg:      ui.Hex("#1e3a5f"),
			TodayBorder:  ui.Hex("#5b9bd5"),
			Accent:       ui.Hex("#5b9bd5"),
			OtherMonth:   ui.Hex("#4a5f7a"),
			Inverse:      ui.Hex("#e8eef7"),
			InverseText:  ui.Hex("#0f1b2d"),
		}
	case "green":
		return ThemeColors{
			Background:   ui.Hex("#10241c"),
			Surface:      ui.Hex("#173326"),
			SurfaceHover: ui.Hex("#204634"),
			Border:       ui.Hex("#2c5c45"),
			Text:         ui.Hex("#e6f2ea"),
			TextMuted:    ui.Hex("#88ad97"),
			Weekend:      ui.Hex("#ffab91"),
			TodayBg:      ui.Hex("#1e4a35"),
			TodayBorder:  ui.Hex("#4caf7d"),
			Accent:       ui.Hex("#4caf7d"),
			OtherMonth:   ui.Hex("#456b55"),
			Inverse:      ui.Hex("#e6f2ea"),
			InverseText:  ui.Hex("#10241c"),
		}
	default: // dark
		return ThemeColors{
			Background:   ui.Hex("#1e1e2e"),
			Surface:      ui.Hex("#27273a"),
			SurfaceHover: ui.Hex("#32324a"),
			Border:       ui.Hex("#3a3a52"),
			Text:         ui.Hex("#e0e0ec"),
			TextMuted:    ui.Hex("#9494ad"),
			Weekend:      ui.Hex("#e74c3c"),
			TodayBg:      ui.Hex("#2d3a5c"),
			TodayBorder:  ui.Hex("#4a90d9"),
			Accent:       ui.Hex("#4a90d9"),
			OtherMonth:   ui.Hex("#55556e"),
			Inverse:      ui.Hex("#e0e0ec"),
			InverseText:  ui.Hex("#1e1e2e"),
		}
	}
}

// 预设背景色。
var presetBackgrounds = []struct {
	Name  string
	Color string
}{
	{"红", "#E74C3C"},
	{"蓝", "#3498DB"},
	{"绿", "#2ECC71"},
}

// eventDefaultColor 新事件默认颜色。
const eventDefaultColor = "#4A90D9"
