package model

import (
	"time"
)

// ReadHistory 阅读历史表
type ReadHistory struct {
	ID int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	// 联合唯一索引：一个用户对一本书只有一条记录
	UserID int64 `gorm:"column:user_id;uniqueIndex:idx_user_book;not null" json:"user_id"`
	BookID int64 `gorm:"column:book_id;uniqueIndex:idx_user_book;not null;index" json:"book_id"`

	// 读到的章节 ID
	VolumeID  int64 `gorm:"column:volume_id;not null" json:"volume_id"`
	ChapterID int64 `gorm:"column:chapter_id;not null" json:"chapter_id"`

	// 进度 (0-100)
	Progress int `gorm:"column:progress;default:0" json:"progress"` //卷阅读进度

	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime;index" json:"updated_at"` // 核心排序字段

	// --- 关联关系 (GORM 自动处理) ---
	// 指定外键，用于 Preload
	Book    *Book    `gorm:"foreignKey:BookID;references:BookID"`
	Volume  *Volume  `gorm:"foreignKey:VolumeID;references:ID"`
	Chapter *Chapter `gorm:"foreignKey:ChapterID;references:ID"`
}

// TableName 指定表名
func (ReadHistory) TableName() string {
	return "read_histories"
}
