package utils

import (
	"context"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
)

func GetUserId(ctx context.Context, c *app.RequestContext) int64 {
	userIdStr := c.GetString("user_id")
	userId, err := strconv.ParseInt(userIdStr, 10, 64)
	if err != nil {
		return 0
	}
	return userId
}

func GetUserName(ctx context.Context, c *app.RequestContext) string {
	userName := c.GetString("user_name")
	return userName
}
func GetUserType(ctx context.Context, c *app.RequestContext) string {
	userTypeStr := c.GetString("user_type")
	return userTypeStr
}
