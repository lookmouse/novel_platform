package dal

import (
	"context"
	"novel_platform/svc_user/model"
)

func (d dal) LoginUser(ctx context.Context, user *model.User) (*model.User, error) {
	var userInfo model.User
	// 2. 使用 GORM 的 First 方法查询
	//    这里假设使用 Email 作为登录凭证
	//    First() 会自动把查到的所有字段填入 user 变量中
	err := d.db.WithContext(ctx).Where("email = ?", user.Email).First(&userInfo).Error
	// 3. 处理错误（比如用户不存在）
	if err != nil {
		// 如果是 gorm.ErrRecordNotFound，说明用户不存在
		// 您可以在这里打印日志，或者直接返回错误给 Service 层处理
		return nil, err
	}

	// 4. 返回查到的完整用户信息（带有 ID, Password(密文), Name 等所有字段）
	return &userInfo, nil
}
