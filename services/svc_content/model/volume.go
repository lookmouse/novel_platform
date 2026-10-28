package model

import "time"

// Volume 对应数据库中的 volumes 表
type Volume struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	BookID    int64     `gorm:"column:book_id;not null;index" json:"book_id"`
	Title     string    `gorm:"column:title;not null" json:"title"`
	OrderNum  int64     `gorm:"column:order_num;default:0;not null" json:"order_num"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	// 状态: 0-待审核, 1-审核未通过, 2-审核通过',
	Status int32 `gorm:"column:status;default:0;not null" json:"status"`
	// 可选：为了方便查询，可以定义关联关系（一对多）
	// Chapters []Chapter `gorm:"foreignKey:VolumeID" json:"chapters,omitempty"`
}

func (Volume) TableName() string {
	return "volumes"
}
