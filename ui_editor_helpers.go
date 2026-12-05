package main

import (
	"time"

	"github.com/egoist/mygo"
)

func boolMark(completed bool) string {
	if completed {
		return "✓"
	}
	return "○"
}

func (a *App) findDay(date string) *DayView {
	for _, d := range a.days {
		if d.Date == date {
			return d
		}
	}
	return nil
}

// showToast 显示底部提示，3 秒后清除。
// 状态变更都切到主线程，避免与 view 构建并发读写。
func (a *App) showToast(msg string) {
	apply := func() {
		a.toast = msg
		a.markDirty()
	}
	mygo.RunOnMain(apply)
	time.AfterFunc(3*time.Second, func() {
		mygo.RunOnMain(func() {
			if a.toast == msg {
				a.toast = ""
				a.markDirty()
			}
		})
	})
}
