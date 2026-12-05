package main

import (
	"runtime"
	"time"

	"desktopcal/internal/db"
	"desktopcal/internal/lunar"

	"github.com/egoist/mygo/ui"
)

// appInstance 全局引用，供快捷键回调等外部函数访问。
var appInstance *App

// App 聚合数据库、农历计算与 UI 状态，是全局唯一的应用状态对象。
// MyGo 原生 UI 直接调用其方法，无需绑定层。
type App struct {
	db   *db.DB
	lcal *lunar.Calendar

	// UI 状态
	settings      *SettingsView // 当前设置（含未保存的编辑副本）
	year          int
	month         int
	days          []*DayView    // 当前月的日期格子视图
	screen        string        // 当前界面：calendar / settings
	settingsPage  int           // 设置面板当前页
	exportRange   int           // 导出范围：0=当月 1=半年
	editingDate   string        // 正在编辑的日期
	selectedDate  string        // 当前选中的日期
	editorOpen    bool          // 事件编辑器是否打开
	editorLines   []*editorLine // 事件编辑器行
	editorBgColor string        // 编辑器当前背景色
	editorDirty   bool
	// 就地编辑（仿官网：双击格子直接在格子里打字，失焦自动保存）
	inlineEditDate      string // 正在就地编辑的日期，空表示未编辑
	inlineEditText      string // 就地编辑的文本缓冲（每行一条任务）
	inlineEditFocusSeen bool   // 是否已经历过聚焦，用于识别失焦边沿
	inlineCommitPending bool   // 失焦后待提交（延迟到帧外执行，避免构建期改数据）
	toast         string
	pendingUnmarkDate string // 待确认取消重要标记的日期（点击 ✦ 标签触发）
	trayQuitting  bool // 区分用户主动退出与关闭到托盘

	// 运行时引用
	mainWindow any         // *mygo.Window，避免 app.go 依赖 mygo 包
	uiCtx      *ui.Context // 当前视图上下文，用于异步重绘
}

func NewApp(database *db.DB) *App {
	a := &App{
		db:     database,
		lcal:   lunar.NewCalendar(),
		screen: "calendar",
	}
	appInstance = a
	a.reloadSettings()
	now := time.Now()
	a.year, a.month = now.Year(), int(now.Month())
	a.loadDays()
	return a
}

// GetPlatform 返回当前运行平台（darwin/windows/linux）。
func (a *App) GetPlatform() string {
	return runtime.GOOS
}
