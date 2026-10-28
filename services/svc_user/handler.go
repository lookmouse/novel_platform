package main

import (
	"context"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"novel_platform/svc_user/service"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

// SvcUserServiceImpl implements the last service interface defined in the IDL.
type SvcUserServiceImpl struct {
	service service.Service
}

// UserRegister implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) UserRegister(ctx context.Context, req *svc_user.UserRegisterRequest) (resp *svc_user.UserRegisterResponse, err error) {
	resp, err = s.service.UserRegister(ctx, req)
	return resp, err
}

// UserLogin implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) UserLogin(ctx context.Context, req *svc_user.UserLoginRequest) (resp *svc_user.UserLoginResponse, err error) {
	resp, err = s.service.UserLogin(ctx, req)
	return resp, err
}

// UpdateUserInfo implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) UpdateUserInfo(ctx context.Context, req *svc_user.UpdateUserInfoRequest) (resp *svc_user.BaseResponse, err error) {
	resp = &svc_user.BaseResponse{}
	err = s.service.UpdateUserInfo(ctx, req)
	if err != nil {
		resp.Code = consts.StatusInternalServerError
		resp.Message = err.Error()
		return resp, err
	}
	resp.Code = 0
	resp.Message = ""
	return resp, nil
}

// CheckFavorite implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) CheckFavorite(ctx context.Context, req *svc_user.FavoriteRequest) (resp bool, err error) {
	resp, err = s.service.CheckFavorite(ctx, req.BookId, req.UserId)
	return
}

// DeleteFavorite implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) DeleteFavorite(ctx context.Context, req *svc_user.FavoriteRequest) (resp *svc_user.BaseResponse, err error) {
	err = s.service.DeleteFavorite(ctx, req.BookId, req.UserId)
	return
}

// AddNewFavorite implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) AddNewFavorite(ctx context.Context, req *svc_user.FavoriteRequest) (resp *svc_user.BaseResponse, err error) {
	err = s.service.AddNewFavorite(ctx, req.BookId, req.UserId)
	return
}

// GetFavoriteBookIds implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) GetFavoriteBookIds(ctx context.Context, req *svc_user.GetFavoriteBookIdsRequest) (resp *svc_user.GetFavoriteBookIdsResponse, err error) {
	bookIds, total, err := s.service.GetFavoriteBookIds(ctx, req.GetUserId(), req.GetPageIndex(), req.GetPageSize())
	resp = &svc_user.GetFavoriteBookIdsResponse{
		BookIds: bookIds,
		Total:   total,
	}
	return
}

// GetNotifications implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) GetNotifications(ctx context.Context, req *svc_user.GetNotificationsRequest) (resp *svc_user.GetNotificationsResponse, err error) {
	resp = &svc_user.GetNotificationsResponse{}
	notifications, unreadNum, err := s.service.GetNotifications(ctx, req.GetUserId())
	if err != nil {
		return
	}
	for _, tmp := range notifications {
		notification := &svc_user.Notifications{
			Id:        tmp.ID,
			Type:      tmp.Type,
			Title:     tmp.Title,
			Content:   tmp.Content,
			IsRead:    tmp.IsRead,
			CreatedAt: tmp.CreatedAt.UnixMilli(),
		}
		resp.Notifications = append(resp.Notifications, notification)
	}
	resp.UnreadNum = unreadNum
	return
}

// ReadNotification implements the SvcUserServiceImpl interface.
func (s *SvcUserServiceImpl) ReadNotification(ctx context.Context, req *svc_user.ReadNotificationRequest) (resp *svc_user.BaseResponse, err error) {
	notificationIds := make([]int64, 0)
	notificationIds = append(notificationIds, req.GetNotificationId())
	err = s.service.ReadNotifications(ctx, notificationIds)
	return resp, err
}
