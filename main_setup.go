package main

import (
	_ "embed"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func buildMainWindow(app *App) {
	settings := app.GetSettings()
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "桌面日历",
		Width:           settings.Width,
		Height:          settings.Height,
		MinWidth:        900,
		MinHeight:       600,
		Hidden:          mygo.App.WasOpenedAtLogin(),
		Frameless:       true,
		CornerRadius:    12,
		AlwaysOnTop:     settings.AlwaysTop,
		SkipTaskbar:     mygo.App.WasOpenedAtLogin(),
		BackgroundColor: "#1e1e2e",
		Content:         ui.View(app.view),
	})

	// 关闭按钮：根据设置隐藏到托盘或退出。
	win.OnClose(func(e *mygo.CloseEvent) {
		if app.trayQuitting {
			return
		}
		current := app.GetSettings()
		if current.CloseToTray {
			e.PreventDefault()
			win.Hide()
			return
		}
		app.trayQuitting = true
		mygo.App.Quit()
	})

	// 尺寸变化：防抖保存。
	win.OnResize(func() {
		w, h := win.Size()
		app.saveWindowSize(int(w), int(h))
	})

	app.mainWindow = win
}

// showMainWindow 显示并聚焦主窗口。
func showMainWindow() {
	if appInstance == nil || appInstance.mainWindow == nil {
		return
	}
	win := appInstance.mainWindow.(*mygo.Window)
	win.Show()
	win.Focus()
}

// buildTray 创建系统托盘图标与菜单。
func buildTray(app *App) {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示日历", Click: func(*mygo.MenuItem, *mygo.Window) { showMainWindow() }},
		{Label: "隐藏窗口", Click: func(*mygo.MenuItem, *mygo.Window) {
			if app.mainWindow != nil {
				app.mainWindow.(*mygo.Window).Hide()
			}
		}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: trayIcon, ToolTip: "桌面日历", Menu: menu})
	if err != nil {
		log.Println("托盘创建失败:", err)
		return
	}
	tray.OnClick(func() {
		if app.mainWindow == nil {
			return
		}
		win := app.mainWindow.(*mygo.Window)
		if win.IsVisible() && win.IsFocused() {
			win.Hide()
		} else {
			showMainWindow()
		}
	})
}

// trayIcon 内嵌托盘图标。
//
//go:embed resources/tray.png
var trayIcon []byte

// registerAppHotkeys 注册全局显隐快捷键。
func registerAppHotkeys(app *App) {
	hk := ParseHotkey(app.GetSettings().Hotkey)
	if hk == nil {
		return
	}
	accel := hotkeyToAccelerator(hk)
	if err := mygo.GlobalShortcut.Register(accel, showMainWindow); err != nil {
		log.Println("全局快捷键注册失败:", err)
	}
}

// watchDayChange 跨日检测，日期变化时刷新日历。
func watchDayChange(app *App) {
	last := time.Now().Format("2006-01-02")
	ticker := time.NewTicker(3 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		today := time.Now().Format("2006-01-02")
		if today != last {
			last = today
			mygo.RunOnMain(func() {
				app.loadDays()
				app.markDirty()
			})
		}
	}
}
