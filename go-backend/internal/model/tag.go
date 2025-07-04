package model

import "time"

// Tag 表示文章标签模型
type Tag struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name      string    `json:"name" gorm:"type:varchar(50);not null;uniqueIndex"`
	CreatedAt time.Time `json:"created_at" gorm:"not null"`

	// 关联
	Articles []Article `json:"articles,omitempty" gorm:"many2many:article_tag;"`
}


// TableName 指定表名
func (Tag) TableName() string {
	return "tag"
}