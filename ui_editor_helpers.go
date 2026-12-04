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

// importantMark 返回重要日子星标：实心表示重要，空心表示普通。
func importantMark(important bool) string {
	if important {
		return "★"
	}
	return "☆"
}

func insertLine(lines []*editorLine, at int) []*editorLine {
	if at > len(lines) {
		at = len(lines)
	}
	nl := &editorLine{}
	out := make([]*editorLine, 0, len(lines)+1)
	out = append(out, lines[:at]...)
	out = append(out, nl)
	out = append(out, lines[at:]...)
	return out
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
