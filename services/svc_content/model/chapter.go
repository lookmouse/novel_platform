package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Chapter 对应数据库中的 chapters 表
type Chapter struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	BookID    int64  `gorm:"column:book_id;not null;index" json:"book_id"`     // 冗余字段
	VolumeID  int64  `gorm:"column:volume_id;not null;index" json:"volume_id"` // 关联卷
	Title     string `gorm:"column:title;not null" json:"title"`
	WordCount int64  `gorm:"column:word_count;default:0;not null" json:"word_count"`
	OrderNum  int64  `gorm:"column:order_num;default:0;not null" json:"order_num"`

	// 状态: 0-待审核, 1-审核未通过, 2-审核通过',
	Status int32 `gorm:"column:status;default:0;not null" json:"status"`

	// 关键字段：存 MongoDB 的 ObjectId (24位字符串)
	MongoContentID string `gorm:"column:mongo_content_id;not null;type:char(24)" json:"mongo_content_id"`

	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

type ChapterContent struct {
	// 1. MongoDB 的主键 _id
	//    对应 MySQL 'chapters' 表中的 'mongo_content_id' 字段
	//    `bson:"_id,omitempty"` 表示如果为空则自动生成，否则使用指定值
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// 2. 章节正文内容
	//    这里存储几千字甚至上万字的小说文本
	Content string `bson:"content" json:"content"`
	
	// 新增：章节 ID，用于反查
	ChapterID int64 `bson:"chapter_id,omitempty" json:"chapter_id"`
}

func (Chapter) TableName() string {
	return "chapters"
}
