package model

import "time"

// Book 对应数据库中的 books 表
type Book struct {
	BookID      int64  `gorm:"column:book_id;primaryKey;autoIncrement"`
	BookName    string `gorm:"column:book_name;not null"`
	AuthorID    int64  `gorm:"column:author_id;not null;index"`
	AuthorName  string `gorm:"column:author_name"`
	CoverURI    string `gorm:"column:cover_uri"`
	Description string `gorm:"column:description"`
	CategoryID  int32  `gorm:"column:category_id;index"`
	Status      int32  `gorm:"column:status;default:0"` // 0:连载 1:完结
	Heat        int64  `gorm:"column:heat;index"`
	//定义为 []string 切片，并添加 serializer:json 标签
	// GORM 会自动将 Go 切片转为 JSON 字符串存入 MySQL，读取时自动转回切片
	Tags []string `gorm:"column:tags;serializer:json"`

	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

// TableName 指定表名
func (Book) TableName() string {
	return "books"
}
