package dal

import (
	"context"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
)

func (d dal) UpdateUserInfo(ctx context.Context, newName, newPassword string, userId int64) error {
	query := d.db.WithContext(ctx)
	if newName != "" {
		err := query.Table("users").Where("id = ?", userId).Update("name", newName).Error
		if err != nil {
			log.Error(err)
			return err
		}
	}
	if newPassword != "" {
		err := query.Table("users").Where("id = ?", userId).Update("password", newPassword).Error
		if err != nil {
			log.Errorf("err:%v", err)
			return err
		}
	}
	return nil
}
