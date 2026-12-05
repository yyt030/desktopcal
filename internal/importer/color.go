package importer

import "strings"

// colorNames 中文颜色名到十六进制的映射，供 Excel「颜色」列填写文本描述。
// 用醒目且不刺眼的标准色，与默认重要色 #E74C3C 风格一致。
var colorNames = map[string]string{
	"红": "#E74C3C", "红色": "#E74C3C",
	"黑": "#2C3E50", "黑色": "#2C3E50",
	"蓝": "#3498DB", "蓝色": "#3498DB",
	"绿": "#27AE60", "绿色": "#27AE60",
	"黄": "#F1C40F", "黄色": "#F1C40F",
	"紫": "#9B59B6", "紫色": "#9B59B6",
	"橙": "#E67E22", "橙色": "#E67E22",
	"灰": "#95A5A6", "灰色": "#95A5A6",
	"粉": "#E91E63", "粉色": "#E91E63",
	"青": "#1ABC9C", "青色": "#1ABC9C",
	"白": "#FFFFFF", "白色": "#FFFFFF",
	"金": "#D4AF37", "金色": "#D4AF37",
}

// ColorNames 供 UI/文档展示支持的颜色名列表（有序）。
var ColorNames = []string{"红", "黑", "蓝", "绿", "黄", "紫", "橙", "灰", "粉", "青", "白", "金"}

// parseColor 把颜色单元格解析为十六进制：优先中文颜色名，其次 #RRGGBB，
// 留空或无法识别时回退到默认重要色。
func parseColor(raw string) string {
	s := strings.TrimSpace(strings.TrimPrefix(raw, "\ufeff"))
	if s == "" {
		return DefaultImportantColor
	}
	if v, ok := colorNames[strings.ToLower(s)]; ok {
		return v
	}
	if isHexColor(s) {
		return s
	}
	return DefaultImportantColor
}
