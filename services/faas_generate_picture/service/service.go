package service

import (
	"context"
	"fmt"
	"novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture"
	"novel_platform/faas_generate_picture/model"
	"novel_platform/pkg/picture"
	"os"
	"strings"

	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/google/uuid"
)

type service struct {
	qiNiuUploader *picture.QiniuUploader
}

type Service interface {
	GeneratePicture(ctx context.Context, loraType faas_generate_picture.LoraType, prompt string) (string, error)
	GetSDProgress(ctx context.Context) (*model.SDProgressResponse, error)
}

func Init() Service {
	qiNiuUploader := picture.NewQiniuUploader(os.Getenv("QINIU_BUCKET_ID"), os.Getenv("QINIU_BUCKET_KEY"),
		"generated-picture2", "tcz066fb6.hn-bkt.clouddn.com")
	return &service{qiNiuUploader: qiNiuUploader}
}
func (s service) GeneratePicture(ctx context.Context, loraType faas_generate_picture.LoraType, prompt string) (string, error) {
	data, err := s.sdGeneratePicByPrompt(ctx, loraType, prompt)
	if err != nil {
		return "模型生图失败，err:" + err.Error(), err
	}
	picName := uuid.New().String()
	picName = strings.ReplaceAll(picName, "-", "")
	klog.Infof("上传的图片名: %v", picName)
	fmt.Println(picName)
	picUrl, err := s.qiNiuUploader.Upload(ctx, picName, data)
	if err != nil {
		return "图片上传到bucket失败,err:" + err.Error(), err
	}
	return picUrl, nil
}
