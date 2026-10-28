package model

import (
	"time"
)

// 定义 Notification Type 常量
const (
	NotiTypeSystem = 1 // 系统消息
	NotiTypeAudit  = 2 // 审核结果
)

type Notification struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"not null;index:idx_user_read" json:"user_id"`
	Type      int8      `gorm:"type:tinyint;not null;default:1" json:"type"`
	Title     string    `gorm:"type:varchar(64);not null" json:"title"`
	Content   string    `gorm:"type:text;not null" json:"content"`                                  // 支持 Markdown/HTML
	IsRead    int8      `gorm:"type:tinyint;not null;default:0;index:idx_user_read" json:"is_read"` // 0:未读, 1:已读
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (Notification) TableName() string {
	return "notifications"
}
