package service

import (
	"context"
	"encoding/json"
	"novel_platform/svc_audit/model"
	"reflect"
	"time"

	"gorm.io/datatypes"
)

func (s service) CreateAuditTask(ctx context.Context, resourceId, userId int64, taskType int8, taskId, preContent, newContent string) error {
	// 2. 转换为数据库 Model
	task := &model.AuditTask{
		TaskID:         taskId,
		ResourceID:     resourceId,
		TaskType:       taskType,
		UserID:         userId,
		Status:         0, // 0-待审核
		DecisionSource: model.DecisionSourcePending,
		// 🔥 关键转换：MQ里传的是 string，DB里要存 JSON
		// datatypes.JSON 底层是 []byte，所以要做个转换
		PreContent: datatypes.JSON(preContent),
		NewContent: datatypes.JSON(newContent),
	}
	err := s.dal.CreateAuditTask(ctx, task)
	return err
}

func (s service) GetAuditTasksByPage(ctx context.Context, pageIndex, pageSize int32, userId int64, reviewScope int8) (tasks []*model.AuditTask, total int64, err error) {
	tasks, total, err = s.dal.GetAuditTasksByPage(ctx, pageIndex, pageSize, userId, reviewScope)
	return
}

func (s service) ModifyAuditTask(ctx context.Context, task *model.AuditTask) (*model.AuditTask, error) {
	now := time.Now()
	task.ReviewedAt = &now
	task.DecisionSource = model.DecisionSourceManual
	// 人工改判后不应再保留旧的命中详情，避免列表展示出错。
	task.HitDetails = model.MustJSON([]any{})
	auditTask, err := s.dal.UpdateAuditTask(ctx, task)
	if err != nil {
		return nil, err
	}
	return auditTask, nil
}

func (s service) GetPendingAuditTasks(ctx context.Context, userId int64) (tasks []*model.AuditTask, err error) {
	tasks, err = s.dal.GetPendingAuditTasks(ctx, userId)
	return
}

func (s service) GetAuditAgentConfig(ctx context.Context) (*model.AuditAgentConfig, []model.AuditRule, error) {
	cfg, err := s.dal.GetAuditAgentConfig(ctx)
	if err != nil {
		return nil, nil, err
	}
	rules, err := cfg.GetRules()
	if err != nil {
		return nil, nil, err
	}
	if !reflect.DeepEqual(cfg.Rules, model.MustJSON(rules)) {
		cfg.Rules = model.MustJSON(rules)
		saved, saveErr := s.dal.SaveAuditAgentConfig(ctx, cfg)
		if saveErr != nil {
			return nil, nil, saveErr
		}
		cfg = saved
	}
	return cfg, rules, nil
}

func (s service) UpdateAuditAgentConfig(ctx context.Context, autoReviewEnabled bool, tasksPerMinute int32, rulesJSON string) (*model.AuditAgentConfig, []model.AuditRule, error) {
	if tasksPerMinute <= 0 {
		tasksPerMinute = 1
	}
	var rules []model.AuditRule
	if rulesJSON == "" {
		rules = model.DefaultAuditRules()
	} else if err := json.Unmarshal([]byte(rulesJSON), &rules); err != nil {
		return nil, nil, err
	}
	rules = model.NormalizeAuditRules(rules)
	cfg := &model.AuditAgentConfig{
		ID:                model.DefaultAuditAgentConfigID,
		AutoReviewEnabled: autoReviewEnabled,
		TasksPerMinute:    tasksPerMinute,
		Rules:             model.MustJSON(rules),
	}
	saved, err := s.dal.SaveAuditAgentConfig(ctx, cfg)
	if err != nil {
		return nil, nil, err
	}
	return saved, rules, nil
}

func (s service) AutoReviewNextTask(ctx context.Context) (*model.AuditTask, error) {
	cfg, rules, err := s.GetAuditAgentConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.AutoReviewEnabled {
		return nil, nil
	}
	task, err := s.dal.GetNextPendingAuditTask(ctx)
	if err != nil || task == nil {
		return task, err
	}
	decision, err := s.evaluator.Evaluate(task, rules)
	if err != nil {
		return nil, err
	}
	decisionSource := model.DecisionSourceAgentRuleAuto
	if decision.Status == model.AuditStatusPass {
		decision, err = s.moderator.Review(ctx, task, rules)
		if err != nil {
			return nil, err
		}
		decisionSource = model.DecisionSourceAgentModelAuto
	}
	update := &model.AuditTask{
		ID:             task.ID,
		Status:         decision.Status,
		ReviewerID:     model.ReviewerIDSystemAgent,
		RejectReason:   decision.RejectReason,
		DecisionSource: decisionSource,
		ReviewedAt:     decision.ReviewedAt,
	}
	if len(decision.HitDetails) > 0 {
		update.HitDetails = model.MustJSON(decision.HitDetails)
	}
	updated, err := s.dal.UpdateAuditTask(ctx, update)
	if err != nil {
		return nil, err
	}
	return updated, nil
}
