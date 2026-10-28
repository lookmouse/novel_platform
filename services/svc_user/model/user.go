package model

type UserType string

const (
	UserTypeUser   UserType = "user"
	UserTypeAuthor UserType = "author"
	UserTypeAdmin  UserType = "admin"
)

type User struct {
	ID       int64    `gorm:"column:id;primaryKey;autoIncrement"`
	Name     string   `gorm:"column:name;type:varchar(45);not null"` // 账户名
	Email    string   `gorm:"column:email;type:varchar(45);not null;uniqueIndex"`
	Password string   `gorm:"column:password;type:text;not null"`                                     // 存储的将是加密后的哈希值
	Type     UserType `gorm:"column:type;type:enum('admin','author','user');not null;default:'user'"` // ENUM类型 ('user', 'author')
}

func (User) TableName() string {
	return "users"
}
