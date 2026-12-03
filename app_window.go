package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

// 窗口控制：MyGo 原生 UI 直接调用，保留原方法名以维持业务语义。

func (a *App) window() *mygo.Window {
	if a.mainWindow == nil {
		return nil
	}
	win, _ := a.mainWindow.(*mygo.Window)
	return win
}

func (a *App) HideWindow() {
	if w := a.window(); w != nil {
		w.Hide()
	}
}

func (a *App) ShowWindow() {
	if w := a.window(); w != nil {
		w.Show()
		w.Focus()
	}
}

func (a *App) QuitApp() {
	a.trayQuitting = true
	mygo.App.Quit()
}

func (a *App) SetWindowSize(width, height int) {
	if w := a.window(); w != nil {
		w.SetSize(width, height)
	}
}

func (a *App) SetWindowAlwaysOnTop(onTop bool) {
	if w := a.window(); w != nil {
		w.SetAlwaysOnTop(onTop)
	}
}

func (a *App) MinimiseWindow() {
	if w := a.window(); w != nil {
		w.Minimize()
	}
}

func (a *App) MaximiseWindow() {
	if w := a.window(); w != nil {
		w.ToggleMaximize()
	}
}

func (a *App) CloseWindow() {
	if w := a.window(); w != nil {
		w.Close()
	}
}

func (a *App) GetVersion() string {
	return GetVersion()
}

func (a *App) GetDatabasePath() string {
	if a.db != nil {
		return a.db.Path()
	}
	return ""
}

// saveWindowSize 防抖保存窗口尺寸，避免拖拽调整时频繁写库。
var (
	saveSizeTimer *time.Timer
	saveSizeMutex sync.Mutex
)

func (a *App) saveWindowSize(width, height int) {
	saveSizeMutex.Lock()
	defer saveSizeMutex.Unlock()
	if saveSizeTimer != nil {
		saveSizeTimer.Stop()
	}
	saveSizeTimer = time.AfterFunc(500*time.Millisecond, func() {
		if a.db == nil {
			return
		}
		_ = a.db.SetSettings(map[string]string{
			"width":  fmt.Sprintf("%d", width),
			"height": fmt.Sprintf("%d", height),
		})
	})
}
