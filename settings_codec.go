package main

import (
	"strconv"

	"desktopcal/internal/model"
)

// settingCodec 描述一个设置项在 SQLite 字符串值与 model.Settings 字段之间的转换。
// 新增设置项时只需在 settingsSpec 中追加一行，读写两侧会自动同步。
type settingCodec interface {
	key() string
	encode(dst *model.Settings) string
	decode(dst *model.Settings, raw string)
}

type fieldCodec[T any] struct {
	name   string
	field  func(*model.Settings) *T
	format func(T) string
	parse  func(raw string, fallback T) T
}

func (c fieldCodec[T]) key() string { return c.name }

func (c fieldCodec[T]) encode(dst *model.Settings) string {
	return c.format(*c.field(dst))
}

// decode 在值缺失或非法时保留字段当前的默认值。
func (c fieldCodec[T]) decode(dst *model.Settings, raw string) {
	*c.field(dst) = c.parse(raw, *c.field(dst))
}

func intSetting(name string, field func(*model.Settings) *int) settingCodec {
	return fieldCodec[int]{
		name:   name,
		field:  field,
		format: strconv.Itoa,
		parse: func(raw string, fallback int) int {
			if v, err := strconv.Atoi(raw); err == nil {
				return v
			}
			return fallback
		},
	}
}

func boolSetting(name string, field func(*model.Settings) *bool) settingCodec {
	return fieldCodec[bool]{
		name:   name,
		field:  field,
		format: strconv.FormatBool,
		parse: func(raw string, fallback bool) bool {
			if v, err := strconv.ParseBool(raw); err == nil {
				return v
			}
			return fallback
		},
	}
}

func stringSetting(name string, field func(*model.Settings) *string) settingCodec {
	return fieldCodec[string]{
		name:   name,
		field:  field,
		format: func(v string) string { return v },
		parse: func(raw string, fallback string) string {
			if raw == "" {
				return fallback
			}
			return raw
		},
	}
}
