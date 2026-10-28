package service

import (
	"context"
	"fmt"
	"novel_platform/svc_user/model"

	"github.com/cloudwego/kitex/pkg/klog"
)

func (s *service) CreateNewNotification(ctx context.Context, auditResult *model.AuditResult) error {
	strategy, err := GetStrategy(auditResult.TaskType)
	if err != nil {
		klog.CtxErrorf(ctx, "GetStrategy err: %v", err)
		return err
	}
	notification := &model.Notification{
		UserID:  auditResult.UserID,
		Type:    auditResult.TaskType,
		Title:   strategy.GetTitle(),
		Content: strategy.GetContent(auditResult),
	}
	err = s.dal.CreateNewNotification(ctx, notification)
	if err != nil {
		//后续可增加报警提示措施——通知管理员手动发送通知
		klog.CtxInfof(ctx, "CreateNewNotification err:%v", err)
		return err
	}
	return nil
}

func (s *service) GetNotifications(ctx context.Context, userId int64) ([]*model.Notification, int64, error) {
	var unreadNum int64
	notifications, err := s.dal.GetNotifications(ctx, userId)
	if err != nil {
		err = fmt.Errorf("GetNotifications err:%v", err)
		return nil, 0, err
	}
	for _, notification := range notifications {
		if notification.IsRead == 0 {
			unreadNum++
		}
	}
	return notifications, unreadNum, nil
}
func (s *service) ReadNotifications(ctx context.Context, notifications []int64) error {
	err := s.dal.ReadNotifications(ctx, notifications)
	if err != nil {
		err = fmt.Errorf("ReadNotifications err:%v; involved notificationIds:%v", err, notifications)
	}
	return err
}
