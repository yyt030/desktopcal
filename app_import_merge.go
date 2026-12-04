package main

import (
	"fmt"

	"desktopcal/internal/model"
)

// mergeImportedEvents 合并导入：按 (日期, 标题) 去重，已有事件保留，
// 把导入数据中的完成状态与重要标记 OR 合并到已有事件，并插入尚不存在的新事件。
func (a *App) mergeImportedEvents(events map[string][]*model.Event) error {
	for date, dayEvents := range events {
		existing, err := a.db.GetEventsByDate(date)
		if err != nil {
			return fmt.Errorf("查询 %s 的已有事件失败: %w", date, err)
		}
		existingByTitle := make(map[string]*model.Event, len(existing))
		for _, e := range existing {
			existingByTitle[e.Title] = e
		}
		var toInsert []*model.Event
		dirty := false
		for _, e := range dayEvents {
			if old, ok := existingByTitle[e.Title]; ok {
				if !old.Completed && e.Completed {
					old.Completed = true
					dirty = true
				}
				if !old.Important && e.Important {
					old.Important = true
					dirty = true
				}
				continue
			}
			toInsert = append(toInsert, e)
		}
		if len(toInsert) == 0 && !dirty {
			continue
		}
		if err := a.db.BatchSaveEvents(date, append(existing, toInsert...)); err != nil {
			return fmt.Errorf("导入 %s 的事件失败: %w", date, err)
		}
	}
	return nil
}
