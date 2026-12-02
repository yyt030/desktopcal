package main

import (
	"encoding/base64"
	"fmt"

	"desktopcal/internal/importer"
)

// ImportExcelBase64 导入 Excel 中的重要日期。前端把文件读成 base64 传入，
// 避免二进制数据经 Wails 绑定传输时的编码问题。返回实际新增的条目数。
func (a *App) ImportExcelBase64(data string) (int, error) {
	if data == "" {
		return 0, fmt.Errorf("Excel 文件内容为空")
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return 0, fmt.Errorf("Excel 文件编码无效：%w", err)
	}
	events, err := importer.ParseExcel(raw)
	if err != nil {
		return 0, err
	}
	if err := a.mergeImportedEvents(events); err != nil {
		return 0, err
	}
	count := 0
	for _, dayEvents := range events {
		count += len(dayEvents)
	}
	return count, nil
}
