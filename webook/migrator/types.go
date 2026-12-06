// Author: Lutong.li
package migrator

type Entity interface {
	ID() int64 // 返回主键
	CompareTo(t Entity) bool
	TableName() string // 返回表明
	Columns() []string
}
