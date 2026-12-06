// Author: Lutong.li
package fixer

import (
	"context"

	"github.com/AlexLi-Dev/webook/migrator"
	"github.com/AlexLi-Dev/webook/migrator/events"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Fixer[T migrator.Entity] struct {
	base    *gorm.DB
	target  *gorm.DB
	columns []string
}

// 一定要抓住，base
func (f *Fixer[T]) Fix(ctx context.Context, evt events.InconsistentEvent) error {
	switch evt.Type {
	case events.InconsistentEventTypeNEQ:
		// 插入
		var t T
		err := f.base.WithContext(ctx).Where("id = ?", evt.ID).First(&t).Error
		switch err {
		case nil:
			return f.target.Create(&t).Error
		case gorm.ErrRecordNotFound:
			return nil
		default:
			// 通过clause语句更新全部字段内容
			return err
		}
	case events.InconsistentEventTypeTargetMissing:
		// 更新

	case events.InconsistentEventTypeBaseMissing:
		// 插入
	}
}

// 最佳实践,直接覆盖
func (f *Fixer[T]) Fixv1(ctx context.Context, evt events.InconsistentEvent) error {
	var t T
	err := f.base.WithContext(ctx).Where("id = ?", evt.ID).First(&t).Error
	switch err {
	case nil:
		// base 有数据
		return f.target.WithContext(ctx).Clauses(clause.OnConflict{
			DoUpdates: clause.AssignmentColumns(f.columns),
		}).Create(&t).Error
	case gorm.ErrRecordNotFound:
		// base 没数据
		return f.target.WithContext(ctx).Where("id = ?", evt.ID).Delete(&t).Error
	default:
		return err
	}
}
