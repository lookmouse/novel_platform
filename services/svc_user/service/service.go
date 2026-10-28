package service

import (
	"context"
	"novel_platform/svc_user/dal"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"novel_platform/svc_user/model"
)

// UserService 是业务逻辑的“容器”
type service struct {
	dal dal.Dal
}

type Service interface {
	UserRegister(ctx context.Context, req *svc_user.UserRegisterRequest) (resp *svc_user.UserRegisterResponse, err error)
	UserLogin(ctx context.Context, req *svc_user.UserLoginRequest) (resp *svc_user.UserLoginResponse, err error)
	UpdateUserInfo(ctx context.Context, req *svc_user.UpdateUserInfoRequest) error
	CheckFavorite(ctx context.Context, bookId, userId int64) (isFavorite bool, err error)
	DeleteFavorite(ctx context.Context, bookId, userId int64) error
	AddNewFavorite(ctx context.Context, bookId, userId int64) error
	GetFavoriteBookIds(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error)
	CreateNewNotification(ctx context.Context, auditResult *model.AuditResult) error
	GetNotifications(ctx context.Context, userId int64) ([]*model.Notification, int64, error)
	ReadNotifications(ctx context.Context, notifications []int64) error
}

func Init(d dal.Dal) Service {
	return &service{dal: d}
}
