package utils

import (
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

func SetResp(c *app.RequestContext, code int32, message string, data interface{}) {
	commonResp := map[string]interface{}{
		"code":    code,
		"message": message,
		"data":    data,
	}
	c.JSON(consts.StatusOK, commonResp)
}
