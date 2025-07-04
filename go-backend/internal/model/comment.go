package model

import "time"

// Comment 表示文章评论模型
type Comment struct {
	ID         string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	ArticleID  string    `json:"article_id" gorm:"type:varchar(36);not null;index"`
	Nickname   string    `json:"nickname" gorm:"type:varchar(50);not null"`
	Email      string    `json:"email" gorm:"type:varchar(100);not null"`
	Website    string    `json:"website,omitempty" gorm:"type:varchar(200)"`
	Content    string    `json:"content" gorm:"type:text;not null"`
	IPAddress  string    `json:"ip_address,omitempty" gorm:"type:varchar(50)"`
	UserAgent  string    `json:"user_agent,omitempty" gorm:"type:varchar(255)"`
	IsApproved bool      `json:"is_approved" gorm:"default:false"`
	CreatedAt  time.Time `json:"created_at" gorm:"not null;index"`

	// 关联
	Article Article `json:"article,omitempty" gorm:"foreignKey:ArticleID"`
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comment"
}
