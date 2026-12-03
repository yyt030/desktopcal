package main

import (
	"strings"

	"github.com/egoist/mygo"
)

// hotkeyToAccelerator 把项目内部的 "cmd+shift+c" 格式转换为
// MyGo 的 accelerator 格式 "CmdOrCtrl+Shift+C"。
// MyGo 自动处理 Cmd/Ctrl 的平台差异，故 cmd 与 ctrl 都映射为 CmdOrCtrl。
func hotkeyToAccelerator(hk *Hotkey) string {
	if hk == nil {
		return ""
	}
	var parts []string
	if hk.Cmd || hk.Ctrl {
		parts = append(parts, "CmdOrCtrl")
	}
	if hk.Alt {
		parts = append(parts, "Alt")
	}
	if hk.Shift {
		parts = append(parts, "Shift")
	}
	key := strings.ToUpper(hk.Key)
	if len(key) == 1 {
		key = strings.ToUpper(key)
	}
	parts = append(parts, key)
	return strings.Join(parts, "+")
}

// re_registerGlobalHotkey 重新注册显隐快捷键：先注销旧的，再注册新的。
func re_registerGlobalHotkey(hotkey string) {
	mygo.GlobalShortcut.UnregisterAll()
	hk := ParseHotkey(hotkey)
	if hk == nil {
		return
	}
	if err := mygo.GlobalShortcut.Register(hotkeyToAccelerator(hk), showMainWindow); err != nil {
		// 注册失败不阻断设置保存，仅记录。
		_ = err
	}
}

// GetHotkey 返回当前全局快捷键配置。
func (a *App) GetHotkey() string {
	return a.GetSettings().Hotkey
}

// SetHotkey 更新全局快捷键并重新注册。
func (a *App) SetHotkey(hotkey string) error {
	s := a.GetSettings()
	s.Hotkey = hotkey
	if err := a.SaveSettings(s); err != nil {
		return err
	}
	re_registerGlobalHotkey(hotkey)
	return nil
}

// ResetHotkey 重置为默认快捷键。
func (a *App) ResetHotkey() error {
	return a.SetHotkey(GetDefaultHotkey())
}
