package service

import (
	"context"
	"errors"
	"fmt"
	"novel_platform/pkg/utils"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"novel_platform/svc_user/model"
	"strconv"

	"github.com/bytedance/gopkg/util/logger"
	"golang.org/x/crypto/bcrypt"
)

func (s *service) UserLogin(ctx context.Context, req *svc_user.UserLoginRequest) (resp *svc_user.UserLoginResponse, err error) {
	// 1. 构造查询条件
	queryUser := &model.User{
		Email: req.Email,
	}

	// 2. ✅ 调用 DAL 层，查出数据库里那个用户的完整信息
	dbUser, err := s.dal.LoginUser(ctx, queryUser)
	if err != nil {
		// 如果报错（例如记录未找到），说明用户不存在
		logger.CtxInfof(ctx, "用户不存在，err: %v", err.Error())
		return nil, fmt.Errorf("用户不存在: %v", err)
	}

	// --- ⭐ 3. 核心步骤：密码比对 ⭐ ---
	// CompareHashAndPassword 接收两个参数：
	// 参数1: 数据库里存的哈希值 (dbUser.Password)
	// 参数2: 用户刚才输入的明文密码 (req.Password)
	err = bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("账号或密码错误")
	}
	// 4. 登录成功，生成 Token 并返回
	token, _ := utils.GenerateToken(strconv.FormatInt(dbUser.ID, 10), dbUser.Name, string(dbUser.Type))

	return &svc_user.UserLoginResponse{
		UserInfo: &svc_user.UserInfo{
			UserId: strconv.FormatInt(dbUser.ID, 10),
			Name:   dbUser.Name,
			Email:  dbUser.Email,
			Type:   string(dbUser.Type),
		},
		AccessToken: &token,
	}, nil
}
