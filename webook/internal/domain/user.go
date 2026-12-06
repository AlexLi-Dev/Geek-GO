package domain

import "time"

// User领域对象， 是DDD中的聚合根，算是领域对象中entity
type User struct {
	ID       int64
	Email    string
	Password string
	Nickname string
	Birthday time.Time
	AboutMe  string
}

// type Address struct{}
