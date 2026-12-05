package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"desktopcal/internal/model"
)

var (
	textDateHeader = regexp.MustCompile(`^\[(\d{4}-\d{2}-\d{2})\]$`)
	textTaskPrefix = regexp.MustCompile(`^\d+\.\s*`)
	// 支持的行分隔符：CRCRLF（老版桌面日历）→ CRLF → CR → LF。
	// 顺序敏感：长序列必须放在前面，否则 `\r\n` 会先吃掉 CRCRLF 的后半。
	textLineEnd = regexp.MustCompile(`\r\r\n|\r\n|\r|\n`)
)

// parseTextEvents 解析桌面日历官方软件导出的文本格式：
// [YYYY-MM-DD] 日期头 + 虚线分隔 + "1. 任务" 编号行，按日期分组返回。
// 行首的 ✓/√ 前缀视为已完成；无编号的续行并入上一条任务。
func parseTextEvents(text string) (map[string][]*model.Event, error) {
	events := map[string][]*model.Event{}
	currentDate := ""

	// 老版桌面日历文件以 UTF-8 BOM 开头，Go 的 TrimSpace 不会去除 U+FEFF，
	// 会让首行日期头正则失败。这里显式剥掉。
	text = strings.TrimPrefix(text, "\ufeff")

	for _, raw := range textLineEnd.Split(text, -1) {
		line := strings.TrimSpace(raw)
		if line == "" || strings.Trim(line, "-") == "" {
			continue
		}
		if m := textDateHeader.FindStringSubmatch(line); m != nil {
			if _, err := time.Parse("2006-01-02", m[1]); err != nil {
				return nil, fmt.Errorf("无效的日期头：%s", m[1])
			}
			currentDate = m[1]
			continue
		}
		if currentDate == "" {
			continue
		}

		dayEvents := events[currentDate]
		if !textTaskPrefix.MatchString(line) && len(dayEvents) > 0 {
			last := dayEvents[len(dayEvents)-1]
			last.Title += "\n" + line
			continue
		}
		body := strings.TrimSpace(textTaskPrefix.ReplaceAllString(line, ""))
		completed := false
		for _, mark := range []string{"✓", "√"} {
			if strings.HasPrefix(body, mark) {
				completed = true
				body = strings.TrimSpace(strings.TrimPrefix(body, mark))
			}
		}
		for _, suffix := range []string{"(已完成)", "（已完成）"} {
			if strings.HasSuffix(body, suffix) {
				completed = true
				body = strings.TrimSpace(strings.TrimSuffix(body, suffix))
			}
		}
		if body == "" {
			continue
		}
		events[currentDate] = append(dayEvents, &model.Event{
			Title:     body,
			Date:      currentDate,
			Color:     "#4A90D9",
			Completed: completed,
		})
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("文本中未找到任何日期数据")
	}
	return events, nil
}

// importTextData 合并导入桌面日历官方文本格式，去重与完成状态合并规则见 mergeImportedEvents。
func (a *App) importTextData(text string) error {
	events, err := parseTextEvents(text)
	if err != nil {
		return err
	}
	return a.mergeImportedEvents(events)
}

// ImportJSONBackup 严格按 JSON 备份格式导入：整体覆盖事件与背景。
// 内容不是合法 JSON 或缺少 events 字段时直接报错，不回退成文本解析。
func (a *App) ImportJSONBackup(content string) error {
	var data exportData
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return fmt.Errorf("不是有效的 JSON 备份文件：%w", err)
	}
	if data.Events == nil && data.Backgrounds == nil {
		return fmt.Errorf("JSON 中未找到 events 或 backgrounds 字段，可能不是桌面日历的备份文件")
	}
	if err := a.db.ImportEvents(data.Events); err != nil {
		return fmt.Errorf("导入事件失败: %w", err)
	}
	if err := a.db.ImportBackgrounds(data.Backgrounds); err != nil {
		return fmt.Errorf("导入背景失败: %w", err)
	}
	return nil
}

// ImportCalendarText 严格按桌面日历官方文本格式导入：按日期覆盖，保留完成状态。
func (a *App) ImportCalendarText(content string) error {
	return a.importTextData(content)
}

// ImportData 自动识别导入格式（兼容旧调用）：先试 JSON，失败再按文本。
// 新的 UI 导入入口已按扩展名分别调用 ImportJSONBackup / ImportCalendarText。
func (a *App) ImportData(content string) error {
	var data exportData
	if err := json.Unmarshal([]byte(content), &data); err == nil && (data.Events != nil || data.Backgrounds != nil) {
		return a.ImportJSONBackup(content)
	}
	return a.ImportCalendarText(content)
}
