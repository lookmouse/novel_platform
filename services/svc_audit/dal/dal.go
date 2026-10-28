package dal

import (
	"context"
	"novel_platform/svc_audit/model"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"gorm.io/gorm"
)

type DAL interface {
	CreateAuditTask(ctx context.Context, task *model.AuditTask) error
	GetAuditTasksByPage(ctx context.Context, pageIndex, pageSize int32, userId int64, reviewScope int8) (tasks []*model.AuditTask, total int64, err error)
	UpdateAuditTask(ctx context.Context, task *model.AuditTask) (*model.AuditTask, error)
	GetPendingAuditTasks(ctx context.Context, userId int64) (tasks []*model.AuditTask, err error)
	GetNextPendingAuditTask(ctx context.Context) (*model.AuditTask, error)
	GetAuditAgentConfig(ctx context.Context) (*model.AuditAgentConfig, error)
	SaveAuditAgentConfig(ctx context.Context, cfg *model.AuditAgentConfig) (*model.AuditAgentConfig, error)
}
type dal struct {
	db *gorm.DB
}

func Init(db *gorm.DB) DAL {
	err := db.AutoMigrate(
		&model.AuditTask{},
		&model.AuditAgentConfig{},
	)
	if err != nil {
		log.Errorf("初始化数据库表失败: %v", err)
		panic(err)
	}
	return &dal{db: db}
}
