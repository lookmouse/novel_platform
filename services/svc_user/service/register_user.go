package service

import (
	"context"
	"fmt"
	"novel_platform/pkg/utils"
	"novel_platform/svc_user/kitex_gen/common"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"novel_platform/svc_user/model"
	"strconv"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"golang.org/x/crypto/bcrypt"
)

func (s *service) UserRegister(ctx context.Context, req *svc_user.UserRegisterRequest) (resp *svc_user.UserRegisterResponse, err error) {
	// --- ⭐ 2. 核心步骤：密码哈希 ⭐ ---
	// GenerateFromPassword 接收两个参数：
	// 1. 原始密码的 byte 切片
	// 2. cost (计算成本)，通常使用默认值 bcrypt.DefaultCost (10)
	hashedPasswordBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %v", err)
	}
	// 将 []byte 转回 string，这就是我们要存入数据库的“乱码”
	hashedPassword := string(hashedPasswordBytes)
	user := &model.User{
		Name:     req.UserName,
		Email:    req.Email,
		Password: hashedPassword,
		Type:     model.UserType(req.Type),
	}
	if user, err = s.dal.RegisterUser(ctx, user); err != nil {
		return nil, err
	}
	token, err := utils.GenerateToken(strconv.FormatInt(user.ID, 10), user.Name, string(user.Type))
	if err != nil {
		log.Infof("获取登录token失败,err:%v", err)
		return nil, err
	}
	userInfo := &svc_user.UserInfo{
		UserId: strconv.FormatInt(user.ID, 10),
		Name:   user.Name,
		Email:  user.Email,
		Type:   string(user.Type),
	}
	return &svc_user.UserRegisterResponse{
		UserInfo:    userInfo,
		AccessToken: &token,
		Base: &common.Base{
			StatusCode: 200,
			Message:    "success",
		},
	}, nil
}
