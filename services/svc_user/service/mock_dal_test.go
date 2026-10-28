package service

import (
	"context"
	"novel_platform/svc_user/model"
)

type MockDal struct {
	RegisterUserFunc          func(ctx context.Context, user *model.User) (*model.User, error)
	LoginUserFunc             func(ctx context.Context, user *model.User) (*model.User, error)
	UpdateUserInfoFunc        func(ctx context.Context, newName, newPassword string, userId int64) error
	GetFavoriteFunc           func(ctx context.Context, bookId, userId int64) (*model.Favorite, error)
	DeleteFavoriteFunc        func(ctx context.Context, bookId, userId int64) error
	AddNewFavoriteFunc        func(ctx context.Context, favorite *model.Favorite) error
	GetFavoriteBookIdsFunc    func(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error)
	CreateNewNotificationFunc func(ctx context.Context, notification *model.Notification) error
	GetNotificationsFunc      func(ctx context.Context, userId int64) ([]*model.Notification, error)
	ReadNotificationsFunc     func(ctx context.Context, notificationIds []int64) error
}

func (m *MockDal) RegisterUser(ctx context.Context, user *model.User) (*model.User, error) {
	if m.RegisterUserFunc != nil {
		return m.RegisterUserFunc(ctx, user)
	}
	return nil, nil
}

func (m *MockDal) LoginUser(ctx context.Context, user *model.User) (*model.User, error) {
	if m.LoginUserFunc != nil {
		return m.LoginUserFunc(ctx, user)
	}
	return nil, nil
}

func (m *MockDal) UpdateUserInfo(ctx context.Context, newName, newPassword string, userId int64) error {
	if m.UpdateUserInfoFunc != nil {
		return m.UpdateUserInfoFunc(ctx, newName, newPassword, userId)
	}
	return nil
}

func (m *MockDal) GetFavorite(ctx context.Context, bookId, userId int64) (*model.Favorite, error) {
	if m.GetFavoriteFunc != nil {
		return m.GetFavoriteFunc(ctx, bookId, userId)
	}
	return nil, nil
}

func (m *MockDal) DeleteFavorite(ctx context.Context, bookId, userId int64) error {
	if m.DeleteFavoriteFunc != nil {
		return m.DeleteFavoriteFunc(ctx, bookId, userId)
	}
	return nil
}

func (m *MockDal) AddNewFavorite(ctx context.Context, favorite *model.Favorite) error {
	if m.AddNewFavoriteFunc != nil {
		return m.AddNewFavoriteFunc(ctx, favorite)
	}
	return nil
}

func (m *MockDal) GetFavoriteBookIds(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error) {
	if m.GetFavoriteBookIdsFunc != nil {
		return m.GetFavoriteBookIdsFunc(ctx, userId, pageIndex, pageSize)
	}
	return nil, 0, nil
}

func (m *MockDal) CreateNewNotification(ctx context.Context, notification *model.Notification) error {
	if m.CreateNewNotificationFunc != nil {
		return m.CreateNewNotificationFunc(ctx, notification)
	}
	return nil
}

func (m *MockDal) GetNotifications(ctx context.Context, userId int64) ([]*model.Notification, error) {
	if m.GetNotificationsFunc != nil {
		return m.GetNotificationsFunc(ctx, userId)
	}
	return nil, nil
}

func (m *MockDal) ReadNotifications(ctx context.Context, notificationIds []int64) error {
	if m.ReadNotificationsFunc != nil {
		return m.ReadNotificationsFunc(ctx, notificationIds)
	}
	return nil
}
