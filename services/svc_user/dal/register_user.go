package dal

import (
	"context"
	"novel_platform/svc_user/model"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
)

func (d dal) RegisterUser(ctx context.Context, userInfo *model.User) (*model.User, error) {
	err := d.db.WithContext(ctx).Create(userInfo).Error
	if err != nil {
		log.Infof("DAL(GORM): 插入用户失败:%w", err)
		return nil, err
	}
	// GORM会自动将新生成的自增ID回填到 user.ID 字段中
	return userInfo, nil
}
