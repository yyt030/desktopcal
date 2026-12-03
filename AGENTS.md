# 桌面日历（desktopcal）— 项目约定

## 概述

桌面日历是一个嵌入桌面的跨平台日历应用，支持农历、节气、事件管理、数据导入导出。
基于 **MyGo 原生 UI**（纯 Go、无 cgo）构建，界面用 `ui` 包声明式绘制，无 HTML/JS/前端构建。

## 技术栈

- **后端 / 界面**：Go 1.27.4, MyGo v0.11 (`github.com/egoist/mygo` 及 `ui` 包), SQLite (modernc.org/sqlite，纯 Go)
- **构建**：Makefile + `go tool mygo`（CLI 作为 Go tool 依赖，随 go.mod 安装）
- **平台**：macOS / Windows / Linux（无边框自绘窗口 + 系统托盘 + 全局快捷键）

## 目录结构

```
main.go                  # MyGo 入口：生命周期、窗口、托盘、菜单、全局快捷键
app.go                   # App 全局状态（数据库 + 农历 + UI 状态）
ui.go                    # 主界面：自绘标题栏 + 月历网格
ui_editor.go             # 事件编辑器（模态）
ui_settings*.go          # 设置面板（6 页，按职责分文件）
ui_import.go             # 文件导入（原生文件对话框）
ui_state.go              # UI 视图数据（SettingsView / DayView / editorLine）
theme.go                 # 主题配色（4 套）
app_calendar.go          # 月视图数据聚合（农历/节气/事件/背景色）
app_event.go             # 事件 CRUD、日期背景色、今日农历/节气
app_settings.go          # 设置项声明式编解码
app_data.go              # 数据导入导出
app_hotkey.go            # 全局快捷键注册（MyGo accelerator）
app_window.go            # 窗口控制（MyGo）
hotkey.go                # 快捷键字符串解析
internal/
├── db/                  # SQLite 访问层（db_*.go）
├── importer/            # Excel 重要日期解析与日期格式兼容
├── lunar/               # 农历/节气计算 + 数据表
└── model/               # 共享数据模型
resources/
├── icon.png             # 应用图标（1024×1024）
└── tray.png             # 托盘图标
mygo.json                # MyGo 应用配置（名称/标识/版本）
docs/product-features.md # 详细功能规格
```

## 常用命令

```bash
make dev          # mygo dev：构建并启动，改 Go 代码自动重建重启
make build        # 构建当前平台安装包（dist/<平台>/）
make build-all    # 交叉构建 darwin/universal,windows/amd64,linux/amd64
make test         # go test ./...
make run          # go build 裸二进制 ./desktopcal（注入版本信息）
make clean        # 清理构建产物
```

MyGo 无 cgo，任意平台可交叉编译全部平台：

```bash
go tool mygo build -platform windows/amd64
```

## 编码规范

- 遵循标准 Go 格式（gofmt）
- 错误信息使用中文（面向用户的校验提示）
- 内部包放在 `internal/` 下
- 数据模型集中在 `internal/model/model.go`
- 数据库操作集中在 `internal/db/` 下，按 `db_*.go` 分文件
- UI 按职责分文件：`ui.go`（主界面）、`ui_editor.go`（编辑器）、`ui_settings*.go`（设置）、`ui_import.go`（导入）
- **单个 Go 文件不超过 150 行**，超出按职责拆分（见 `docs/product-features.md` §8.1）
- 缩进：Go 使用 Tab；编码 UTF-8；换行符 LF
- 提交信息使用中文
- 读写操作仅限于该工程目录；如需其它权限和操作，务必先审核

## 关键约定

### MyGo 原生 UI

- view 函数是 `func(c *ui.Context)`，MyGo 每帧重建界面，UI 状态存放在 `App` 结构体上
- 控件通过查询式事件处理：`if btn.Clicked() { ... }`、`cell.DoubleClicked()`、`c.Shortcut(...)` 等
- `ui.Element` 只在当前帧有效，跨帧状态用 `App` 字段或 `ui.Handle`
- **异步 goroutine 中改 UI 状态必须用 `mygo.RunOnMain` 切回主线程**，改完调用 `a.markDirty()`
  触发重绘（如 toast 清除、导入完成、跨日刷新）
- 主题配色集中在 `theme.go` 的 `getTheme()`，4 套主题（dark/light/blue/green）
- 无边框窗口自绘标题栏；关闭到托盘通过 `OnClose` + `e.PreventDefault()` + `win.Hide()` 实现，
  退出前先置 `app.trayQuitting` 标志，避免被关闭拦截

### 设置与状态

- 设置项集中在 `app_settings.go` 的 `settingsSpec` 声明（键名 + 编解码）
- 新增设置项时同步更新：`model.DefaultSettings()`、`ui_state.go` 的 `SettingsView`、
  `ui_settings_view.go` 的转换函数、对应设置分页的 UI
- 设置面板用草稿机制：进入时 `beginSettingsDraft()` 复制，保存时 `applySettings()` 写入

### 平台

- MyGo 无 cgo，`CGO_ENABLED=0` 可直接交叉编译全部平台，无需 mingw/Xcode 工具链
- 开机自启用 `mygo.App.SetOpenAtLogin()`（跨平台，无需写注册表/LaunchAgent）
- 全局快捷键用 `mygo.GlobalShortcut.Register()`，格式 `CmdOrCtrl+Shift+C`（MyGo 自动处理 Cmd/Ctrl 平台差异）
- 托盘图标 `resources/tray.png`，应用图标 `resources/icon.png`（1024×1024）

## 构建资源约定

- **编译/构建必须限制本机资源占用**：`go build` / `go test` / `go vet` 等命令
  一律带 `GOMAXPROCS=2` 与 `-p 2`，并以 `nice -n 15` 降低优先级，例如
  `nice -n 15 env GOMAXPROCS=2 go build -p 2 -o out .`；同时禁止并发执行多个
  构建命令（一次只跑一个）
