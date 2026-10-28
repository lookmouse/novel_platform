package model

import (
	"time"

	"gorm.io/datatypes" // 需要引入这个包处理 JSON
)

// 定义 TaskType 常量，方便后续引用
const (
	TaskTypeNewBook    = 1  // 创建新书
	TaskTypeNewVolume  = 11 // 创建新卷
	TaskTypeNewChapter = 21 // 创建新章节
	TaskTypeUpdateBook = 4  // 更新书本外展属性
	TaskTypeUpdateVol  = 14 // 更新卷名
	TaskTypeUpdateChap = 24 // 更新章节名和内容
)

// 定义 Status 常量
const (
	AuditStatusPending = 0 // 待审核
	AuditStatusPass    = 1 // 通过
	AuditStatusReject  = 2 // 驳回
)

const (
	ReviewerIDSystemAgent int64 = -1
)

const (
	DecisionSourcePending        = "pending_queue"
	DecisionSourceManual         = "manual_admin"
	DecisionSourceAgent          = "agent_auto"
	DecisionSourceAgentRuleAuto  = "agent_rule_auto"
	DecisionSourceAgentModelAuto = "agent_model_auto"
)

type AuditTask struct {
	ID         int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID     string `gorm:"type:varchar(64);not null;uniqueIndex:uk_task" json:"task_id"` // 对应 task_id
	ResourceID int64  `gorm:"not null" json:"resource_id"`
	TaskType   int8   `gorm:"type:tinyint;not null;default:1" json:"task_type"`
	UserID     int64  `gorm:"not null" json:"user_id"` // 提交人 ID

	Status         int8           `gorm:"type:tinyint;not null;default:0;index:idx_status" json:"status"`
	ReviewerID     int64          `gorm:"default:null" json:"reviewer_id"` // 使用指针类型，因为可能是 NULL
	RejectReason   string         `gorm:"type:varchar(255);default:''" json:"reject_reason"`
	DecisionSource string         `gorm:"type:varchar(32);not null;default:'pending_queue'" json:"decision_source"`
	HitDetails     datatypes.JSON `gorm:"type:json" json:"hit_details"`

	// 🔥 核心点：使用 datatypes.JSON 处理 MySQL 的 JSON 类型
	PreContent datatypes.JSON `gorm:"type:json" json:"pre_content"`
	NewContent datatypes.JSON `gorm:"type:json" json:"new_content"`

	ReviewedAt *time.Time `json:"reviewed_at"`
	CreatedAt  time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名，防止 GORM 默认复数化导致的问题
func (AuditTask) TableName() string {
	return "audit_tasks"
}
