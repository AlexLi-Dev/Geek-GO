package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/AlexLi-Dev/webook/internal/domain"
	"github.com/AlexLi-Dev/webook/internal/repository/cache"
	"github.com/AlexLi-Dev/webook/internal/repository/dao"
	"gorm.io/gorm"
)

var ErrUserDuplicateEmail = dao.ErrDuplicateEmail
var ErrUserNotFound = dao.ErrUserNotFound

type UserRepository interface {
	Create(ctx context.Context, u domain.User) error
	FindById(ctx context.Context, userid int64) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	Update(ctx context.Context, u domain.User) error
	//UpdateNonZeroFields(ctx context.Context, user domain.User) error
}
type UserRepositoryv1 struct {
	dao   dao.UserDAO
	cache cache.UserCache
}

func NewUserRepositoryv1(dao dao.UserDAO, userCache cache.UserCache) UserRepository {
	return &UserRepositoryv1{
		dao:   dao,
		cache: userCache,
	}
}

func (r *UserRepositoryv1) Create(ctx context.Context, u domain.User) error {
	/*
		如果流量非常大了之后，可以在这里做缓存
			做一个userid：user的缓存，一个user-email:user缓存，用户一登陆，就可以命中缓存
	*/
	// 在这一层中，就只有创建的概念了
	fmt.Println("repo:", u)
	return r.dao.Insert(ctx, dao.User{
		Id:       u.ID,
		Email:    sql.NullString{u.Email, true},
		Nickname: u.Nickname,
		Password: u.Password,
	})
}

func (r *UserRepositoryv1) FindById(ctx context.Context, userid int64) (domain.User, error) {
	// 先从cache里面找
	// 再从dao里面找
	// 找到了回写的cache
	user, err := r.dao.FindByID(ctx, userid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, ErrUserNotFound // 转成业务错误
		}
		return domain.User{}, err
	}
	//t := ""
	//if user.Birthday != nil {
	//	t = user.Birthday.Format("2006-01-02")
	//}
	return domain.User{
		ID:       user.Id,
		Email:    user.Email.String,
		Nickname: user.Nickname,
		Birthday: *user.Birthday,
		AboutMe:  user.AboutMe,
	}, nil

}

func (r *UserRepositoryv1) FindByIdv2(ctx context.Context, userid int64) (domain.User, error) {
	u, err := r.cache.Get(ctx, userid)
	if err == nil {
		return u, nil
	}

	//if err == cache.ErrKeyNotExist {
	//	// 数据库里面查
	// 缓存出错（不是 key 不存在），可以选择记日志后继续查库，或直接返回错误
	// 这里按继续查库处理，但建议至少打日志
	//}

	ue, err := r.dao.FindByID(ctx, userid)
	if err != nil {
		return domain.User{}, err
	}
	u = domain.User{ID: ue.Id}

	// 设置缓存这一个也可以搞成go并发
	err = r.cache.Set(ctx, u)
	if err != nil {
		//这里应该怎么办？
		// 这里可以增加一个监控指标，或者打个日志
	}
	return u, err

	/*
			// 这里怎么办？err=io.EOF
			//要不要去数据库加载（情况：redis蹦了，穿透、击穿、雪崩等情况，可以做得非常高级）
			// 有可能 io.EOF 是偶发现象，

			选加载 》〉》 做好兜底，万一redis真的崩了，你要保护好你的数据库
		  		我选择加载，那就做好数据库限流
					这个限流的话，建议开发基于内存做一个（因为redis已经崩了，基于本地做一个也没太大问题）
						数据库的限流，DBA可以在代理层做，但是一般DBA不会干这个事情

			选不加载 〉》〉 用户体验差一点 》〉》

	*/

	// 缓存里面有数据
	//缓存里面没有数据
	//缓存出错了，你也不知道有没有数据

}

func (r *UserRepositoryv1) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	u, err := r.dao.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.User{}, ErrUserNotFound // 转成业务错误
		}
		return domain.User{}, err
	}
	return domain.User{
		ID:       u.Id,
		Email:    u.Email.String,
		Password: u.Password,
	}, nil
}

func (r *UserRepositoryv1) Update(ctx context.Context, u domain.User) error {
	var daouser = dao.User{
		Id:       u.ID,
		Nickname: u.Nickname,
		AboutMe:  u.AboutMe,
	}
	//if u.Birthday != "" {
	//	t, err := time.Parse("2006-01-02", u.Birthday)
	//	if err != nil {
	//		return err
	//	}
	//	daouser.Birthday = &t
	//}
	return r.dao.Update(ctx, daouser)
}

func (r *UserRepositoryv1) entityToDomain(ud dao.User) domain.User {
	return domain.User{
		ID:       ud.Id,
		Email:    ud.Email.String,
		Nickname: ud.Nickname,
		AboutMe:  ud.AboutMe,
	}
}

func (r *UserRepositoryv1) DomainToEntity(du domain.User) dao.User {
	return dao.User{
		Id:       du.ID,
		Email:    sql.NullString{String: du.Email, Valid: du.Email != ""},
		Nickname: du.Nickname,
		AboutMe:  du.AboutMe,
		Utime:    time.Now().Unix(),
	}
}

//func (r *UserRepositoryv1) UpdateNonZeroFields(ctx context.Context,
//	user domain.User) error {
//	// 更新 DB 之后，删除
//	err := r.dao.UpdateById(ctx, repo.toEntity(user))
//	if err != nil {
//		return err
//	}
//	// 延迟一秒
//	time.AfterFunc(time.Second, func() {
//		_ = r.cache.Del(ctx, user.Id)
//	})
//	return r.cache.Del(ctx, user.Id)
//}
