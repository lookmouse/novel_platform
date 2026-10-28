package model

type AuditResult struct {
	ID             int64  `json:"id"`
	ResourceID     int64  `json:"resource_id"`
	TaskType       int8   `json:"task_type"`
	UserID         int64  `json:"user_id"`
	Result         int8   `json:"result"`
	RejectedReason string `json:"rejected_reason"`
	PreContent     string `json:"pre_content"`
	NewContent     string `json:"new_content"`
}

// 对应我们之前定义的 AuditTask 结构，用于序列化发消息
type AuditMessage struct {
	TaskID     string `json:"task_id"`
	ResourceID int64  `json:"resource_id"`
	//1为book创建类型，11为volume创建类型，21为chapter常见类型
	TaskType   int8   `json:"task_type"`
	UserID     int64  `json:"user_id"`
	PreContent string `json:"pre_content"` // JSON 字符串
	NewContent string `json:"new_content"` // JSON 字符串
}
