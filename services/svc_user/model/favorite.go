package model

import (
	"time"
)

type Favorite struct {
	ID        int64     `gorm:"primary_key;auto_increment" json:"id"`
	UserID    int64     `gorm:"column:user_id;uniqueIndex:uk_user_book;not null" json:"user_id"`
	BookId    int64     `gorm:"column:book_id;uniqueIndex:uk_user_book;not null" json:"book_id"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Favorite) TableName() string { return "favorites" }
