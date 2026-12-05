package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestMyGoThemeFollowsAppColors 验证 MyGo 完整主题跟随应用配色，
// 保证按钮、输入框、模态框等内置控件不会回退成系统默认的白色。
func TestMyGoThemeFollowsAppColors(t *testing.T) {
	for _, name := range []string{"dark", "blue", "green", "light"} {
		t.Run(name, func(t *testing.T) {
			app := getTheme(name)
			th := app.mygoTheme(name)

			// 内置控件背景（按钮/输入框/模态框面板）必须与主题一致，而非默认白色。
			if th.Surface != app.Surface {
				t.Errorf("Surface 未跟随主题：%v != %v", th.Surface, app.Surface)
			}
			if th.Background != app.Background {
				t.Errorf("Background 未跟随主题：%v != %v", th.Background, app.Background)
			}
			if th.Border != app.Border {
				t.Errorf("Border 未跟随主题：%v != %v", th.Border, app.Border)
			}
			if th.Text != app.Text {
				t.Errorf("Text 未跟随主题：%v != %v", th.Text, app.Text)
			}
			if th.Accent != app.Accent {
				t.Errorf("Accent 未跟随主题：%v != %v", th.Accent, app.Accent)
			}
			// 焦点环贴合控件边缘，不额外占用布局空间。
			if th.FocusRingOffset != 0 {
				t.Errorf("FocusRingOffset 应为 0，得到 %v", th.FocusRingOffset)
			}
			// Dark 标志需与主题名一致。
			wantDark := name != "light"
			if th.Dark != wantDark {
				t.Errorf("Dark 标志错误：%v，期望 %v", th.Dark, wantDark)
			}
			// 非空校验：确认返回的确实是可用主题。
			if th == nil || th.Surface == (ui.Color{}) {
				t.Fatal("返回了空主题")
			}
		})
	}
}
