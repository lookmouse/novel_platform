package model

// SDProgressResponse 接收 SD WebUI 进度接口的返回值
type SDProgressResponse struct {
	// 进度值，范围是 0.0 到 1.0 的小数
	Progress float64 `json:"progress"`
	// 预计剩余时间（秒）
	EtaRelative float64 `json:"eta_relative"`
	// 当前状态（可选，排查问题时有用）
	State SDState `json:"state"`
}

type SDState struct {
	Skipped       bool   `json:"skipped"`
	Interrupted   bool   `json:"interrupted"`
	Job           string `json:"job"`
	JobCount      int    `json:"job_count"`
	SamplingStep  int    `json:"sampling_step"`
	SamplingSteps int    `json:"sampling_steps"`
}
