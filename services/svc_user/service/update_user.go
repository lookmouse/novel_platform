package service

import (
	"context"
	"fmt"
	"novel_platform/svc_user/kitex_gen/svc_user"

	"golang.org/x/crypto/bcrypt"
)

func (s *service) UpdateUserInfo(ctx context.Context, req *svc_user.UpdateUserInfoRequest) error {
	hashedPasswordBytes, err := bcrypt.GenerateFromPassword([]byte(req.GetNewPassword_()), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("密码加密失败: %v", err)
	}
	// 将 []byte 转回 string，这就是我们要存入数据库的“乱码”
	hashedPassword := string(hashedPasswordBytes)
	err = s.dal.UpdateUserInfo(ctx, req.GetNewName_(), hashedPassword, req.GetUserId())
	if err != nil {
		return err
	}
	return nil
}
