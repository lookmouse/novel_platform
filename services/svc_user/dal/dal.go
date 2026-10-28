package dal

import (
	"context"
	"novel_platform/svc_user/model"

	"gorm.io/gorm"
)

// Dal (接口) 定义了所有与用户数据相关的操作
// 您的 service 层 将会依赖这个接口，而不是依赖具体的数据库实现
type Dal interface {
	RegisterUser(ctx context.Context, user *model.User) (*model.User, error)
	LoginUser(ctx context.Context, user *model.User) (*model.User, error)
	UpdateUserInfo(ctx context.Context, newName, newPassword string, userId int64) error
	GetFavorite(ctx context.Context, bookId, userId int64) (*model.Favorite, error)
	DeleteFavorite(ctx context.Context, bookId, userId int64) error
	AddNewFavorite(ctx context.Context, favorite *model.Favorite) error
	GetFavoriteBookIds(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error)
	CreateNewNotification(ctx context.Context, notification *model.Notification) error
	GetNotifications(ctx context.Context, userId int64) ([]*model.Notification, error)
	ReadNotifications(ctx context.Context, notificationIds []int64) error
}

// dbStore (结构体) 是 Dal 接口的具体实现
type dal struct {
	db *gorm.DB // 它持有一个数据库连接池
}

// 它在 main.go 中被调用，用于创建 DAL 实例
func Init(db *gorm.DB) Dal {
	//第一次启动时会自动创建表
	err := db.AutoMigrate(
		&model.User{},
		&model.Favorite{},
		&model.Notification{},
	)
	if err != nil {
		panic("数据库表自动迁移失败: " + err.Error())
	}
	return &dal{db: db}
}
