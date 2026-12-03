package main

import (
	"fmt"
	"log"

	"desktopcal/internal/db"

	"github.com/egoist/mygo"
)

// 版本信息，通过 ldflags 在编译时注入。
var (
	version   = "dev"
	buildTime = "unknown"
	gitCommit = "unknown"
)

func GetVersion() string {
	return fmt.Sprintf("%s (%s) built at %s", version, gitCommit, buildTime)
}

func main() {
	// 单实例：第二个实例把命令行交给第一个后直接退出。
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.OnSecondInstance(func([]string, string) {
		showMainWindow()
	})

	mygo.App.SetName("桌面日历")
	mygo.App.SetVersion(version)

	database, err := db.New()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	app := NewApp(database)

	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		app.trayQuitting = true
	})
	mygo.App.OnQuitCanceled(func() {
		app.trayQuitting = false
	})

	mygo.App.WhenReady(func() {
		buildMainWindow(app)
		buildTray(app)
		registerAppHotkeys(app)
		// 跨日检测：每 3 分钟检查日期是否变化，变化则重绘。
		go watchDayChange(app)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// buildMainWindow 创建主窗口（frameless + 自绘标题栏）。
