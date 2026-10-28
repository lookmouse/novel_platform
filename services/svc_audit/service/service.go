package service

import (
	"context"
	"novel_platform/svc_audit/dal"
	"novel_platform/svc_audit/model"
)

type service struct {
	dal       dal.DAL
	evaluator *auditEvaluator
	moderator semanticModerator
}

type Service interface {
	CreateAuditTask(ctx context.Context, resourceId, userId int64, taskType int8, taskId, preContent, newContent string) error
	GetAuditTasksByPage(ctx context.Context, pageIndex, pageSize int32, userId int64, reviewScope int8) (tasks []*model.AuditTask, total int64, err error)
	ModifyAuditTask(ctx context.Context, task *model.AuditTask) (*model.AuditTask, error)
	GetPendingAuditTasks(ctx context.Context, userId int64) (tasks []*model.AuditTask, err error)
	GetAuditAgentConfig(ctx context.Context) (*model.AuditAgentConfig, []model.AuditRule, error)
	UpdateAuditAgentConfig(ctx context.Context, autoReviewEnabled bool, tasksPerMinute int32, rulesJSON string) (*model.AuditAgentConfig, []model.AuditRule, error)
	AutoReviewNextTask(ctx context.Context) (*model.AuditTask, error)
}

func Init(d dal.DAL) Service {
	return &service{
		dal:       d,
		evaluator: newAuditEvaluator(),
		moderator: newSemanticModeratorFromEnv(),
	}
}
