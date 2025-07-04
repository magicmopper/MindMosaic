package model

import "time"

type Category struct {
	ID          string    `json:"id" gorm:"primaryKey;type:varchar(36)"`
	Name        string    `json:"name" gorm:"type:varchar(50);not null;uniqueIndex"`
	Description string    `json:"description,omitempty" gorm:"type:varchar(200)"`
	CreatedAt   time.Time `json:"created_at" gorm:"not null"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"not null"`

	// 关联
	Articles []Article `json:"articles,omitempty" gorm:"many2many:article_category;"`
}

func (Category) TableName() string {
	return "category"
}
