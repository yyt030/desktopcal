package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

// onImport 通过原生文件对话框选择文件并导入。
// 支持 JSON 备份、桌面日历文本、Excel（.xlsx/.xlsm）重要日期。
func (a *App) onImport() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title: "选择要导入的文件",
		Filters: []mygo.FileFilter{{
			Name:       "日历数据",
			Extensions: []string{"json", "txt", "xlsx", "xlsm"},
		}},
	})
	if err != nil {
		a.showToast("打开文件失败：" + err.Error())
		return
	}
	if len(paths) == 0 || paths[0] == "" {
		return // 用户取消
	}
	path := paths[0]
	ext := strings.ToLower(filepath.Ext(path))
	go func() {
		switch ext {
		case ".xlsx", ".xlsm":
			a.importExcelFile(path)
		case ".json", ".txt":
			a.importTextFile(path)
		default:
			a.showToast("不支持的文件格式：" + ext)
		}
	}()
}

// importExcelFile 读取 Excel 文件为 base64 并调用导入逻辑。
func (a *App) importExcelFile(path string) {
	info, err := os.Stat(path)
	if err == nil && info.Size() > 20*1024*1024 {
		a.showToast("Excel 文件超过 20MB，请精简后再导入")
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		a.showToast("读取 Excel 失败：" + err.Error())
		return
	}
	encoded := base64.StdEncoding.EncodeToString(raw)
	count, err := a.ImportExcelBase64(encoded)
	if err != nil {
		a.showToast("导入失败：" + err.Error())
		return
	}
	mygo.RunOnMain(func() {
		a.loadDays()
		a.markDirty()
	})
	a.showToast(fmt.Sprintf("成功导入 %d 条重要日期", count))
}

// importTextFile 读取文本/JSON 文件并导入。
func (a *App) importTextFile(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		a.showToast("读取文件失败：" + err.Error())
		return
	}
	if err := a.ImportData(string(raw)); err != nil {
		a.showToast("导入失败：" + err.Error())
		return
	}
	mygo.RunOnMain(func() {
		a.loadDays()
		a.markDirty()
	})
	a.showToast("数据导入成功")
}
