package dal

import (
	"context"
	"novel_platform/svc_user/model"
)

func (d dal) CreateNewNotification(ctx context.Context, notification *model.Notification) error {
	err := d.db.WithContext(ctx).Create(&notification).Error
	return err
}

func (d dal) GetNotifications(ctx context.Context, userId int64) ([]*model.Notification, error) {
	var notifications []*model.Notification
	query := d.db.WithContext(ctx).Model(&model.Notification{}).Where("user_id = ? ", userId).Order("created_at desc")
	err := query.Find(&notifications).Error
	if err != nil {
		return nil, err
	}
	return notifications, err
}

func (d dal) ReadNotifications(ctx context.Context, notificationIds []int64) error {
	if notificationIds == nil || len(notificationIds) == 0 {
		return nil
	}
	err := d.db.WithContext(ctx).Table("notifications").Where("id in ?", notificationIds).Update("is_read", 1).Error
	return err
}
