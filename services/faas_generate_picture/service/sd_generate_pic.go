package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture"
	"novel_platform/faas_generate_picture/model"

	"github.com/cloudwego/kitex/pkg/klog"
)

const sdWebUiUrl = "http://117.50.214.19:7860/sdapi/v1"
const negativePrompt = "lowers, bad anatomy, bad hands, text, error, missing fingers, extra digit, fewer digits, cropped, worst quality, low quality, normal quality, jpeg artifacts, signature, watermark, username, blurry"

func (s service) sdGeneratePicByPrompt(ctx context.Context, loraType faas_generate_picture.LoraType, prompt string) ([]byte, error) {
	prompt = prompt + model.LoraPromptMap[loraType]
	klog.CtxInfof(ctx, "[sdGeneratePicByPrompt] %s", prompt)
	// 组装请求参数
	payload := map[string]interface{}{
		"prompt":          prompt,
		"steps":           20,
		"batch_size":      1,
		"width":           1024,
		"height":          1024,
		"negative_prompt": negativePrompt,
		"sampler_name":    "DPM++ 2M SDE",
		"scheduler":       "Karras",
		// 关键部分：覆盖全局设置
		"override_settings": map[string]interface{}{
			// 填写模型名称，必须与 SD 界面下拉框中的名字一致
			"sd_model_checkpoint": "SDXL/sd_xl_base_1.0.safetensors",
			// VAE 设置为 "None" 即为空
			"sd_vae": "None",
		},
	}
	jsonData, _ := json.Marshal(payload)
	resp, err := http.Post(sdWebUiUrl+"/txt2img", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		klog.CtxErrorf(ctx, err.Error())
		return nil, err
	}
	defer resp.Body.Close()

	var sdResp model.SDResponse
	json.NewDecoder(resp.Body).Decode(&sdResp)

	if len(sdResp.Images) == 0 {
		return nil, fmt.Errorf("SD 未返回图片")
	}
	// 将 Base64 解码为二进制 []byte
	data, err := base64.StdEncoding.DecodeString(sdResp.Images[0])
	if err != nil {
		return nil, err
	}
	return data, nil
}

// GetSDProgress 调用 SD WebUI 获取当前生图进度
func (s service) GetSDProgress(ctx context.Context) (*model.SDProgressResponse, error) {
	// 注意这里是 GET 请求，路径固定为 /sdapi/v1/progress
	progressUrl := sdWebUiUrl + "/progress"

	resp, err := http.Get(progressUrl)
	if err != nil {
		return nil, fmt.Errorf("请求 SD 进度接口失败: %w", err)
	}
	defer resp.Body.Close()

	var sdResp *model.SDProgressResponse
	if err := json.NewDecoder(resp.Body).Decode(&sdResp); err != nil {
		return nil, fmt.Errorf("解析 SD 进度数据失败: %w", err)
	}
	// 直接返回 0.0 ~ 1.0 的小数
	return sdResp, nil
}
