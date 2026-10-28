package model

type SDResponse struct {
	Images []string `json:"images"` // SD 返回的是 Base64 数组
}
