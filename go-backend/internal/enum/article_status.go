package enum


type ArticleStatus int

const (
	Draft ArticleStatus = iota
	Published
	Deleted
)