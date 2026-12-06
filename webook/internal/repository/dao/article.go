// Author: Lutong.li
package dao

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ArticleDao interface {
	Insert(ctx context.Context, art Article) (int64, error)
	UpdateByID(ctx context.Context, article Article) error
}

type GORMArticleDao struct {
	db *gorm.DB
}

func NewGORMArticleDao(db *gorm.DB) ArticleDao {
	return &GORMArticleDao{
		db: db,
	}
}

func (dao *GORMArticleDao) Insert(ctx context.Context, art Article) (int64, error) {
	now := time.Now().UnixMilli()
	art.Ctime = now
	art.Utime = now
	err := dao.db.WithContext(ctx).Create(&art).Error
	return art.Id, err
}

func (dao *GORMArticleDao) UpdateByID(ctx context.Context, art Article) error {
	now := time.Now().UnixMilli()
	art.Utime = now
	// dao.db.WithContext(ctx).Updates(&art).Error 这种方式叫GORM忽略零值的特性（如果值为零值，默认不会更新）
	// 这种方式的可读性很差

	// 我个人推荐下面这种写法
	//return dao.db.WithContext(ctx).Model(&art).Where("id = ? AND author_id =?", art.Id, art.AuthorId).Updates(map[string]any{
	//	"Title":   art.Title,
	//	"Content": art.Content,
	//	"Utime":   art.Utime,
	//}).Error
	res := dao.db.WithContext(ctx).Model(&art).Where("id = ? AND author_id =?", art.Id, art.AuthorId).Updates(map[string]any{
		"Title":   art.Title,
		"Content": art.Content,
		"Utime":   art.Utime,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		// 补充一些日志，或者是监控指标的采集
		// 日志采集elk，promethues 指标采集
		return fmt.Errorf("更新失败，可能是创作者非法id %d,author_id %d", art.Id, art.AuthorId)
	}
	return res.Error
}

type Article struct {
	Id      int64  `gorm:"primary_key;AUTO_INCREMENT"`
	Title   string `gorm:"type:varchar(1024)"`
	Content string `gorm:"type:BLOB"`

	AuthorId int64 `gorm:"index=aid_ctime"` // 创建联合索引
	Ctime    int64 `gorm:"index=aid_ctime"`
	Utime    int64
	Status   int
}

/*
	在帖子这里，什么样的查询场景？
	对于创作者来说，是不是看草稿箱，看到自己的文章？
	select * from article where author_id = 123 order by ctime
	单独查询某一篇 select * from articles where id = 1

	最佳的索引，就是在auth_id 和ctime 上创建一个联合索引
*/

//func (A *Article) BeforeCreate(tx *gorm.DB) (err error) {
//	slog.Default().Info("这是beforecreate 的勾子函数")
//	now := time.Now()
//	//tx.Statement.Context
//	tx.Set("start_time", now)
//
//	return nil
//}
//
//func (A *Article) AfterCreate(tx *gorm.DB) (err error) {
//	val, _ := tx.Get("start_time")
//	starttime, ok := val.(time.Time)
//	if !ok {
//		return err
//	}
//
//	duration := time.Since(starttime)
//
//	slog.Default().Error("这是Beforecreate 勾子函数")
//	return err
//}
