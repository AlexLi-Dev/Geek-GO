// Author: Lutong.li
package connpool

import (
	"context"
	"database/sql"
	"errors"

	"go.uber.org/atomic"
	"gorm.io/gorm"
)

type DouubleWritePool struct {
	src     gorm.ConnPool
	dst     gorm.ConnPool
	pattern *atomic.String
}

// 实现conn的事务，还需要实现一下这个begintx的接口
func (d DouubleWritePool) BeginTx(ctx context.Context, opts *sql.TxOptions) (gorm.ConnPool, error) {
	switch d.pattern.Load() {
	case "src_only":
		//一个具体的连接（conn）同时实现了接口 A 和接口 B，那么你手里拿着类型为 A 的变量，是可以通过类型断言 a.(B) 拿到 B 接口的。
		tx, err := d.src.(gorm.TxBeginner).BeginTx(ctx, opts)

		return &DoubleWritePoolTx{
			src: tx,
		}, err
	}
}

//func (d DouubleWritePool) StmtContext(ctx context.Context, stmt *sql.Stmt) *sql.Stmt {
//	//TODO implement me
//	panic("implement me")
//}

// prepare的语句会进来这里
func (d DouubleWritePool) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	////TODO implement me
	//panic("implement me")

	return nil, errors.New("未知的双写模式，双写模式下不支持")
	// 通过这种方式还可以实现读写分离，强制走主库

}

// exec的语句进来这里

// 在增量校验的时候，能不能利用这个方法
// 1.1 我能不能从query里面抽出来的主键，where id == xxx 然后我就知道那些数据应该被影响了（理论可行，实际不建议）
// 1.2 对于删、更新、 ，通过抽象语法树来分析 query，而后找出条件，执行一个语句，来进行校验
// 1.2.1 update xx set b = xx where a = 1;
// 1.2.2 update xx set a = xx where a = 1 limit 10; delete from xxx where aa offset x
// 1.2.3 insert into on conflict,upset 语句

func (d DouubleWritePool) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	//TODO implement me
	panic("implement me")

	switch d.pattern.Load() {
	case "src_only":
		return d.src.ExecContext(ctx, query)
	case "dst_only":
		return d.dst.ExecContext(ctx, query)

	}
}

// 查询语句进来这里
func (d DouubleWritePool) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	//TODO implement me
	panic("implement me")
}

// 查询的原始语句会进来这里
func (d DouubleWritePool) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	//TODO implement me
	panic("implement me")
}

type DoubleWritePoolTx struct {
	src *sql.Tx
	dst *sql.Tx
}

func (d DoubleWritePoolTx) Commit() error {
	//TODO implement me
	panic("implement me")
}

func (d DoubleWritePoolTx) Rollback() error {
	//TODO implement me
	panic("implement me")
}

func (d DoubleWritePoolTx) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	//TODO implement me
	panic("implement me")
}

func (d DoubleWritePoolTx) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	//TODO implement me
	panic("implement me")
}

func (d DoubleWritePoolTx) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	//TODO implement me
	panic("implement me")
}

func (d DoubleWritePoolTx) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	//TODO implement me
	panic("implement me")
}

func (d DoubleWritePoolTx) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	//TODO implement me
	panic("implement me")
}
