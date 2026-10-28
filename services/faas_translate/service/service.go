package service

import (
	"context"
	"fmt"
	"os"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/errors"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	tmt "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tmt/v20180321"
)

type service struct {
	tmtClient *tmt.Client
}

type Service interface {
	TranslateSentence(ctx context.Context, sourceText *string, sourceLan *string, targetLan *string) (translatedSentence string, err error)
}

func Init() Service {
	// 密钥信息从环境变量读取，需要提前在环境变量中设置 TENCENTCLOUD_SECRET_ID 和 TENCENTCLOUD_SECRET_KEY
	// 使用环境变量方式可以避免密钥硬编码在代码中，提高安全性
	credential := common.NewCredential(
		os.Getenv("TENCENTCLOUD_TRANSLATE_SECRET_ID"),
		os.Getenv("TENCENTCLOUD_TRANSLATE_SECRET_KEY"),
	)
	log.Infof("TENCENTCLOUD_TRANSLATE_SECRET_ID:%v ,TENCENTCLOUD_TRANSLATE_SECRET_KEY: %v",
		os.Getenv("TENCENTCLOUD_TRANSLATE_SECRET_ID"), os.Getenv("TENCENTCLOUD_TRANSLATE_SECRET_KEY"))
	// 实例化一个client选项(可设置请求超时)，可选的，没有特殊需求可以跳过
	cpf := profile.NewClientProfile()
	cpf.HttpProfile.Endpoint = "tmt.tencentcloudapi.com"
	cpf.HttpProfile.ReqTimeout = 5 // 设置请求超时为 5 秒
	// 实例化要请求产品的client对象,clientProfile是可选的
	client, _ := tmt.NewClient(credential, "ap-shanghai", cpf)
	return &service{tmtClient: client}
}

func (s service) TranslateSentence(ctx context.Context, sourceText *string, sourceLan *string, targetLan *string) (translatedSentence string, err error) {
	request := tmt.NewTextTranslateRequest()
	request.SourceText = sourceText
	request.Source = sourceLan
	request.Target = targetLan
	request.ProjectId = common.Int64Ptr(0)
	// 返回的resp是一个TextTranslateResponse的实例，与请求对象对应
	response, err := s.tmtClient.TextTranslate(request)
	if _, ok := err.(*errors.TencentCloudSDKError); ok {
		fmt.Printf("An API error has returned: %s", err)
		return
	}
	if err != nil {
		panic(err)
	}
	// 输出json格式的字符串回包
	return *response.Response.TargetText, nil
}
