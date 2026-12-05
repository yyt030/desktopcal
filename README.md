# 桌面日历 (desktopcal)

将月历直接嵌入桌面的跨平台日历应用，支持农历、节气、事件记录、数据导入导出。

- **技术栈**：Go 1.27 + [MyGo](https://github.com/egoist/mygo) v0.11 原生 UI（纯 Go、无 cgo）+ SQLite（纯 Go 驱动 `modernc.org/sqlite`）
- **界面**：MyGo `ui` 包声明式绘制，无 HTML / JS / 前端构建，窗口秒开、单二进制
- **平台**：macOS / Windows / Linux（无边框自绘窗口 + 系统托盘 + 全局快捷键）

## 功能概览

- 月视图嵌入桌面，宽松/紧凑两种布局
- 农历、节气显示（1900–2100 数据）
- 仿官网任务编辑：双击日期格子弹出大编辑框，纯文本每行一条任务，保存生效 / `Esc` 放弃；单击任务行首圆圈即时标记完成（划掉变灰）
- 系统托盘 + 全局快捷键 (`Cmd/Ctrl+Shift+C`) 显隐窗口
- JSON 备份、桌面日历官方文本格式与 Excel 重要日子的导入导出（Excel 行自动标记为重要日子，农历后以彩色小标签显示）
- 多主题、透明度、字号可调，开机自启动、关闭到托盘

完整功能清单见 [docs/product-features.md](docs/product-features.md)。

## 快速开始

### 环境准备

- Go ≥ 1.27（本工程 toolchain 为 `go1.27.4`）
- MyGo CLI 作为 Go tool 依赖随 `go.mod` 安装，无需单独安装
- macOS 构建需 Xcode 命令行工具；Windows 安装器需 NSIS（可选，`-skip-installer` 可跳过）

> MyGo 无 cgo，任意平台都能交叉编译出全部平台的应用与安装包。

### 开发模式

```bash
make dev          # mygo dev：构建并启动，改 Go 代码自动重建重启
```

### 生产构建

```bash
make build        # 构建当前平台的安装包，输出到 dist/<平台>/
make build-all    # 交叉构建 macOS / Windows / Linux 全部平台
make test         # 运行测试
make clean        # 清理构建产物
```

### 快速验证（裸二进制）

```bash
make run          # go build 直接产出 ./desktopcal，注入版本信息
```

### 交叉编译示例

```bash
# 用 MyGo 打包 Windows 安装包/可执行文件
go tool mygo build -platform windows/amd64

# 或仅编译裸二进制
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o desktopcal.exe .
```

## 项目结构

```
.
├── main.go                       # MyGo 入口：应用生命周期、窗口、托盘、菜单、快捷键
├── app.go                        # App 全局状态（数据库 + 农历 + UI 状态）
├── ui.go                         # 主界面：自绘标题栏 + 月历网格
├── ui_editor.go                  # 事件编辑器（模态）
├── ui_settings*.go               # 设置面板（6 页）
├── ui_import.go                  # 文件导入（原生文件对话框）
├── ui_state.go / theme.go        # UI 视图数据与主题配色
├── app_calendar.go               # 月视图数据聚合（农历/节气/事件/背景色）
├── app_event.go                  # 事件 CRUD、背景色
├── app_settings.go               # 设置项声明式编解码
├── app_data.go                   # 数据导入导出
├── app_hotkey.go                 # 全局快捷键注册（MyGo）
├── app_window.go                 # 窗口控制（MyGo）
├── hotkey.go                     # 快捷键字符串解析
├── internal/
│   ├── db/                       # SQLite 访问层（按 db_*.go 分文件）
│   ├── importer/                 # Excel 重要日子解析与日期格式兼容
│   ├── lunar/                    # 农历/节气计算 + 数据表
│   └── model/                    # 共享数据模型
├── resources/
│   ├── icon.png                  # 应用图标（1024×1024）
│   └── tray.png                  # 托盘图标
├── mygo.json                     # MyGo 应用配置（名称/标识/版本）
├── docs/product-features.md      # 详细功能规格
└── Makefile
```

## 关键约定

- **单文件不超过 150 行**（Go），超出按职责拆分
- 编译/构建命令必须限流：`GOMAXPROCS=2 -p 2 nice -n 15`，且**串行**执行
- 提交信息使用中文
- 用户可见错误提示使用中文
- 设置项集中在 `app_settings.go` 的 `settingsSpec` 声明，新增字段需同步更新 `model.DefaultSettings()`、`ui_settings_view.go` 的转换、`ui_state.go` 的 `SettingsView`
- 主题配色集中在 `theme.go` 的 `getTheme()` 单点维护
- UI 状态变更若发生在 goroutine 中，须用 `mygo.RunOnMain` 切回主线程再改，并调用 `markDirty()` 触发重绘

更多约定见 [AGENTS.md](AGENTS.md)。

## 作者

yueyt
