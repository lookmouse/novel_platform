package picture

import (
	"context"
	"fmt"

	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/sms/bytes"
	"github.com/qiniu/go-sdk/v7/storage"
)

type QiniuUploader struct {
	AccessKey string
	SecretKey string
	Bucket    string
	Domain    string // 存储桶绑定的域名，用于拼接返回 URL
}

func NewQiniuUploader(ak, sk, bucket, domain string) *QiniuUploader {
	return &QiniuUploader{
		AccessKey: ak,
		SecretKey: sk,
		Bucket:    bucket,
		Domain:    domain,
	}
}

// Upload 上传二进制图片数据
func (u *QiniuUploader) Upload(ctx context.Context, picName string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("上传的图片数据为空")
	}

	// [关键调试 1]：确认鉴权信息是否真的被 Docker 读到了
	// 如果日志打印出来的 AK 是空的，或者长度不对，说明你的环境变量根本没传进容器！
	if len(u.AccessKey) < 5 {
		return "", fmt.Errorf("致命错误：AccessKey 未正确加载或长度异常")
	}
	fmt.Printf("【上传调试】准备上传... Bucket: %s, AK前五位: %s, 数据长度: %d 字节\n", u.Bucket, u.AccessKey[:5], len(data))

	// 1. 生成上传凭证
	putPolicy := storage.PutPolicy{
		Scope: u.Bucket,
	}
	mac := qbox.NewMac(u.AccessKey, u.SecretKey)
	upToken := putPolicy.UploadToken(mac)

	// 2. 核心配置：强制指定华南机房
	// 不要依赖 SDK 自动识别，在容器网络中这往往是 invalid args 的元凶
	cfg := storage.Config{
		Zone:          &storage.ZoneHuanan,
		UseHTTPS:      true,
		UseCdnDomains: false,
	}

	formUploader := storage.NewFormUploader(&cfg)
	ret := storage.PutRet{}

	// 3. 强制设置图片 MIME 类型
	putExtra := storage.PutExtra{
		MimeType: "image/png",
	}

	// 4. 执行上传
	dataLen := int64(len(data))
	err := formUploader.Put(ctx, &ret, upToken, picName, bytes.NewReader(data), dataLen, &putExtra)
	if err != nil {
		// [关键调试 2]：将最底层的错误原封不动地抛出
		return "", fmt.Errorf("七牛云Put执行失败(Key:%s): %w", picName, err)
	}

	return fmt.Sprintf("http://%s/%s", u.Domain, picName), nil
}
