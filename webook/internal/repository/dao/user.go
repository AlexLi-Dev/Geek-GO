package dao

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrDuplicateEmail = errors.New("邮箱已存在")
	ErrUserNotFound   = gorm.ErrRecordNotFound
)

type UserDAO interface {
	Insert(ctx context.Context, user User) error
	FindByEmail(ctx context.Context, email string) (User, error)
	Update(ctx context.Context, u User) error
	FindByID(ctx context.Context, userid int64) (User, error)
}

type MysqlUserDAO struct {
	db *gorm.DB
}

func NewUserDAO(db *gorm.DB) UserDAO {
	return &MysqlUserDAO{db: db}
}

func (u *MysqlUserDAO) Insert(ctx context.Context, user User) error {
	now := time.Now().UnixMilli() //毫秒数
	//更新ctime与utime的时间
	user.Ctime = now
	user.Utime = now
	err := u.db.WithContext(ctx).Create(&user).Error //尽量使用这种带ctx上下文的
	// 跟底层强耦合，要使用mysql数据库
	if mysqlErr, ok := err.(*mysql.MySQLError); ok {
		// 处理 MySQL 特定错误，比如唯一键冲突
		const uniqueIndexErrNo uint16 = 1062
		if mysqlErr.Number == uniqueIndexErrNo {
			// 邮箱冲突
			return ErrDuplicateEmail
		}
		return mysqlErr
	}
	return err
}
func (d *MysqlUserDAO) FindByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := d.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	return u, err
}

// dao中的user是直接对数据库表的，有人叫entity、model、PO
type User struct {
	Id       int64          `gorm:"primaryKey;autoIncrement"`
	Email    sql.NullString `gorm:"type:varchar(255);uniqueIndex"`
	Password string         `gorm:"type:varchar(255)"`
	Nickname string         `json:"nickname"`
	Birthday *time.Time     `json:"birthday"`
	AboutMe  string         `json:"about_me"`
	Phone    sql.NullString `json:"phone"` //唯一索引允许有多个 NULL（空值），但是不能有多个相同的具体值

	// 创建时间，毫秒数
	Ctime int64 `gorm:"comment:创建时间(毫秒)"`
	// 更新时间，毫秒数
	Utime int64 `gorm:"comment:更新时间(毫秒)"`
}

//type UserInfo struct {
//	Id       int64  `json:"id"`
//	Email    string `json:"email"`
//	Nickname string `json:"nickname"`
//	Birthday string `json:"birthday"`
//	AboutMe  string `json:"about_me"`
//}

func (d *MysqlUserDAO) Update(ctx context.Context, u User) error {
	// 用 Updates + map，只更新非零字段
	return d.db.WithContext(ctx).
		Model(&User{}).
		Where("id = ?", u.Id).
		Updates(map[string]interface{}{
			"nickname": u.Nickname,
			"birthday": u.Birthday,
			"about_me": u.AboutMe,
			"utime":    time.Now().UnixMilli(),
		}).Error
}

func (d *MysqlUserDAO) FindByID(ctx context.Context, userid int64) (User, error) {
	var u User
	err := d.db.WithContext(ctx).Where("id = ?", userid).First(&u).Error
	return u, err
}
