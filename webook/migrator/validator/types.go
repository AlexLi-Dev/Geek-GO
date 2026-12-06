// Author: Lutong.li
package validator

import (
	"context"
	"time"

	"github.com/AlexLi-Dev/webook/migrator"
	"github.com/AlexLi-Dev/webook/migrator/events"
	"github.com/ecodeclub/ekit/slice"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

// T 必须实现了Enity接口
type Validator[T migrator.Entity] struct {
	// 校验 以xxx为准
	base *gorm.DB

	// 校验谁的数据
	target *gorm.DB

	l *zap.Logger

	p         events.InconsistentEventProducer
	direction string // 用来切换src与dst的（取值为src，意味着以原表为准，取值为DST，意味着以目标表为准）

	keys []string // 在查询base根据什么列来排序，在target的时候，根据什么列来对比

	batchSize int
}

func (v *Validator[T]) Validate(ctx context.Context) {
	v.ValidateBaseToTarget(ctx)
	v.validateTargetToBase(ctx)
}
func (v *Validator[T]) ValidateV1(ctx context.Context) error {
	var eg errgroup.Group

	eg.Go(func() error {
		v.ValidateBaseToTarget(ctx)
		return nil
	})

	eg.Go(func() error {
		v.validateTargetToBase(ctx)
		return nil
	})

	return eg.Wait()

}

// validate 调用者可以通过ctx 来控制校验程序退出
// 全量校验，是不是一条条比对，所以要从数据库里面一条条查询出来
func (v *Validator[T]) ValidateBaseToTarget(ctx context.Context) {
	offset := -1
	for {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		offset++
		var src T
		// 找到base中的数据
		// 每次插入数据，就会导致你的offset不准，所以需要加入id排序
		// 如果我的表没有id，这个列怎么办
		// 	   找一个类似的列，比如说ctime（创建时间），就是要满足可以遍历的表的要求
		err := v.base.Offset(offset).Order("id").First(&src).Error
		cancel()
		switch err {
		case nil:
			// 你真的查到了数据
			// 要去target 里面的找数据
			var dst T
			err1 := v.target.Where("id = ?", src.ID()).First(&dst).Error
			switch err1 {
			case nil:
				// 找到了，你要开始比较
				// 如何开始比较
				//1. 可以利用反射来比较，但是性能上不高
				//reflect.DeepEqual(src, dst)

				//var srcAny any = src
				//if c1, ok := srcAny.(interface {
				//	// 判断有没有自定义的比较逻辑
				//	CompareTo(c2 T) bool
				//}); ok {
				//	if !c1.CompareTo(dst) {
				//
				//	}
				//} else {
				//	if !reflect.DeepEqual(src, dst) {
				//	}
				//}

				if !src.CompareTo(dst) {
					// 不相等
					// 上报kafka，数据不一致
					//ctx, cancel := context.WithTimeout(ctx, time.Second)
					//err := v.p.ProduceInconsistentEvent(ctx, events.InconsistentEvent{
					//	ID:        src.ID(),
					//	Direction: v.direction,
					//	Type:      events.InconsistentEventTypeNEQ,
					//})
					//cancel()
					//if err != nil {
					//	// 这又是一个问题，怎么办
					//	// 可以重试，但是重试也会失败，记日志，告警，手动去修
					//	// 我直接忽略，下一轮修复和校验又会找出来
					//	v.l.Error("发送数据不一致的消息失败", zap.Error(err))
					//}
					v.notify(ctx, src.ID(), events.InconsistentEventTypeNEQ)

				}

			case gorm.ErrRecordNotFound:
				// 这意味着，target里面少了数据
				ctx, cancel := context.WithTimeout(ctx, time.Second)
				err := v.p.ProduceInconsistentEvent(ctx, events.InconsistentEvent{
					ID:        src.ID(),
					Direction: v.direction,
					Type:      events.InconsistentEventTypeTargetMissing,
				})
				cancel()
				if err != nil {
					// 这又是一个问题，怎么办
					// 可以重试，但是重试也会失败，记日志，告警，手动去修
					// 我直接忽略，下一轮修复和校验又会找出来
					v.l.Error("发送数据不一致的消息失败", zap.Error(err))
				}

			default:
				// 这里，要不要汇报，数据不一致
				// 你有两种做法：
				// 我认为，大概率数据是一致的，我记录一下日志
				v.l.Error("查询 target 数据失败，", zap.Error(err))
				continue
				// 我认为，处于保险起见，我应该报数据不一致，试着去修复一下
				// 如果是真的，没事儿，修它一下
				//如果假的不一致（它就是数据不一致），也没事，就是多余修了一次

			}

		case gorm.ErrRecordNotFound:
			// 比完了，没有数据了，全量校验结束
			ctx, cancel := context.WithTimeout(ctx, time.Second)
			v.notify(ctx, src.ID(), events.InconsistentEventTypeTargetMissing)
			cancel()
			return
		default:
			// 数据库错误
			// 打个日志后，continue
			v.l.Debug("校验数据，查询 base 错误", zap.Error(err))

		}
	}
}

// 理论上，可以利用count来加速这个过程
// 我举个例子，假如说你初始化目标表的数据是 昨天的23:59:59
// 那么你可以count（*） where < ctime 今天的零点
// 这一步大多数情况下效果很好，尤其是那些软删除的

// 如果count 不一致，那么接下来，你的理论上来说，还可以分段count
// 比如说，我先count 第一个月的数据，一旦有数据删除了，你还得一条条的查出来

func (v *Validator[T]) validateTargetToBase(ctx context.Context) {
	// 先找target，再找base，找出base 中已经删除掉的
	// 理论上可以一条条的找，就是target中一条条的找
	offset := -v.batchSize
	for {
		offset += v.batchSize
		dbctx, cancel := context.WithTimeout(ctx, time.Second)
		var dstTs T[]
		err := v.target.WithContext(dbctx).Offset(offset).Limit(v.batchSize).Order("id").First(&dstTs).Error
		cancel()
		/*
			context.WithTimeout 内部会启动一个定时器（timer）。这个定时器到点后会自动触发取消，但定时器对象本身、以及它与父 ctx 的关联，需要被清理。
			cancel() 的核心职责之一，就是停止并释放这个定时器，同时把当前 ctx 从父 ctx 的子节点列表中移除。
		*/
		switch err {
		case nil:
			// 找出ids
			ids := slice.Map(dstTs, func(idex int, t T) int64 {
				return t.ID()
			})
			var srcTs T[]
			err = v.base.Where("id IN (?)", ids).Find(&srcTs).Error
			switch err {
			case nil:
				srcIds := slice.Map(srcTs, func(idex int, t T) int64 {
					return t.ID()
				})
				diff := slice.Diffset(ids, srcIds)
				//for _, id := range diff {
				//	v.notify(ctx, id, events.InconsistentEventTypeBaseMissing)
				//}
				v.notifyBaseMissing(ctx, diff, events.InconsistentEventTypeBaseMissing)
			case gorm.ErrRecordNotFound:

			default:
				// 记录日志
				continue
			}

		case gorm.ErrRecordNotFound:
			//没数据了，直接返回
			return
		default:
			continue
		}
		if len(dstTs) < v.batchSize {
			// 没数据了
			return
		}

	}

}

func (v *Validator[T]) notifyBaseMissing(ctx context.Context, id []int64, typ string) {
	for _, id := range id {
		v.notify(ctx, id, typ)
	}
	return
}

func (v *Validator[T]) notify(ctx context.Context, id int64, typ string) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	err := v.p.ProduceInconsistentEvent(ctx, events.InconsistentEvent{
		ID:        id,
		Direction: v.direction,
		Type:      typ,
	})
	cancel()
	if err != nil {
		// 这又是一个问题，怎么办
		// 可以重试，但是重试也会失败，记日志，告警，手动去修
		// 我直接忽略，下一轮修复和校验又会找出来
		v.l.Error("发送数据不一致的消息失败", zap.Error(err))
	}
}
