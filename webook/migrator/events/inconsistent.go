// Author: Lutong.li
package events

import (
	"context"
)

type InconsistentEventProducer interface {
	ProduceInconsistentEvent(ctx context.Context, event InconsistentEvent) error
}

type InconsistentEvent struct {
	ID int64
	// 取值为src，意味着以原表为准，取值为DST，意味着以目标表为准
	Direction string
	// 有些时候，一些观测，或者一些第三方，需要知道，是什么引起的不一致
	// 因为他要去DEBUG
	// 可选的
	Type string
}

const (
	InconsistentEventTypeNEQ           = "neq"            // 不相等
	InconsistentEventTypeTargetMissing = "target_missing" // 校验的目标表没有数据
	InconsistentEventTypeBaseMissing   = "base_missing"
)

//type Fixer struct {
//	base   *gorm.DB
//	target *gorm.DB
//}
