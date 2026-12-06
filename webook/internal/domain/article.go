// Author: Lutong.li
package domain

type Article struct {
	Id      int64
	Title   string
	Content string
	Author  Author
	status  ArticleStatus
}

type Author struct {
	Id   int64
	Name string
}

type AuthorV1 struct {
	artcles []Article
}

type ArticleStatus uint8

const (
	ArticleStatusUnknown ArticleStatus = iota
	ArticleStatusUnpublished
	ArticleStatusPublished
	ArticleStatusPrivate
)

func (s ArticleStatus) ToUint8() uint8 {
	return uint8(s)
}

func (s ArticleStatus) NonePublished() bool {
	return s != ArticleStatusUnpublished
}

func (s ArticleStatus) string() string {
	switch s {
	case ArticleStatusPrivate:
		return "private"
	case ArticleStatusUnpublished:
		return "unpublished"
	case ArticleStatusPublished:
		return "published"
	default:
		return "unknown"
	}
}

func (s ArticleStatus) Valied() bool {
	return s.ToUint8() > 0
}
