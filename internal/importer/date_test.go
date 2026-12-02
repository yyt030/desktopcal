package importer

import (
	"fmt"
	"testing"
	"time"
)

func TestParseExcelDate(t *testing.T) {
	year := time.Now().Year()
	cases := []struct {
		raw  string
		want string
	}{
		{"2026-10-01", "2026-10-01"},
		{"2026-1-2", "2026-01-02"},
		{"2026/10/01", "2026-10-01"},
		{"2026.10.01", "2026-10-01"},
		{"2026年10月1日", "2026-10-01"},
		{"2026-10-01 15:04:05", "2026-10-01"},
		{"10-01", fmt.Sprintf("%d-10-01", year)},
		{"10月1日", fmt.Sprintf("%d-10-01", year)},
		{"20261001", "2026-10-01"},
		{"46296", "2026-10-01"},
	}
	for _, c := range cases {
		got, ok := parseExcelDate(c.raw)
		if !ok || got != c.want {
			t.Errorf("parseExcelDate(%q) = %q, %v；期望 %q", c.raw, got, ok, c.want)
		}
	}
}

func TestParseExcelDateInvalid(t *testing.T) {
	for _, raw := range []string{"", "   ", "重要日期", "2026-13-01", "99999999"} {
		if got, ok := parseExcelDate(raw); ok {
			t.Errorf("parseExcelDate(%q) 应失败，却得到 %q", raw, got)
		}
	}
}
