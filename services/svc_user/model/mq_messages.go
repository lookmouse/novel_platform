package model

type AuditResult struct {
	ID             int64  `json:"id"`
	ResourceID     int64  `json:"resource_id"`
	TaskType       int8   `json:"task_type"`
	UserID         int64  `json:"user_id"`
	Result         int8   `json:"result"`
	RejectedReason string `json:"rejected_reason"`
}
