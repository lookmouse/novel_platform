package service

import (
	"context"
	"errors"
	"novel_platform/svc_audit/model"
	"testing"

	"gorm.io/datatypes"
)

type fakeDAL struct {
	cfg         *model.AuditAgentConfig
	nextTask    *model.AuditTask
	updatedTask *model.AuditTask
	savedCfg    *model.AuditAgentConfig
	updateErr   error
}

func (f *fakeDAL) CreateAuditTask(context.Context, *model.AuditTask) error {
	return nil
}

func (f *fakeDAL) GetAuditTasksByPage(context.Context, int32, int32, int64, int8) ([]*model.AuditTask, int64, error) {
	return nil, 0, nil
}

func (f *fakeDAL) UpdateAuditTask(_ context.Context, task *model.AuditTask) (*model.AuditTask, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	f.updatedTask = task
	return &model.AuditTask{
		ID:             task.ID,
		Status:         task.Status,
		ReviewerID:     task.ReviewerID,
		RejectReason:   task.RejectReason,
		DecisionSource: task.DecisionSource,
		HitDetails:     task.HitDetails,
		ReviewedAt:     task.ReviewedAt,
	}, nil
}

func (f *fakeDAL) GetPendingAuditTasks(context.Context, int64) ([]*model.AuditTask, error) {
	return nil, nil
}

func (f *fakeDAL) GetNextPendingAuditTask(context.Context) (*model.AuditTask, error) {
	return f.nextTask, nil
}

func (f *fakeDAL) GetAuditAgentConfig(context.Context) (*model.AuditAgentConfig, error) {
	if f.cfg == nil {
		return model.DefaultAuditAgentConfig(), nil
	}
	return f.cfg, nil
}

func (f *fakeDAL) SaveAuditAgentConfig(_ context.Context, cfg *model.AuditAgentConfig) (*model.AuditAgentConfig, error) {
	if cfg == nil {
		return nil, errors.New("nil config")
	}
	saved := *cfg
	f.savedCfg = &saved
	f.cfg = &saved
	return &saved, nil
}

type fakeModerator struct {
	callCount int
	decision  *model.AuditDecision
	err       error
}

func (m *fakeModerator) Review(context.Context, *model.AuditTask, []model.AuditRule) (*model.AuditDecision, error) {
	m.callCount++
	return m.decision, m.err
}

func TestAutoReviewNextTaskRejectsByRuleBeforeModel(t *testing.T) {
	d := &fakeDAL{
		cfg: &model.AuditAgentConfig{
			AutoReviewEnabled: true,
			TasksPerMinute:    10,
			Rules: model.MustJSON([]model.AuditRule{
				{
					ID:           "pornography",
					Category:     "色情",
					Enabled:      true,
					Priority:     100,
					Threshold:    1,
					RejectReason: "命中色情内容规则",
					Keywords:     []string{"裸聊"},
				},
			}),
		},
		nextTask: &model.AuditTask{
			ID:         101,
			TaskID:     "task-rule",
			Status:     model.AuditStatusPending,
			NewContent: datatypes.JSON(`{"chapter_content":"两人开始裸聊。","chapter_name":"夜色"}`),
		},
	}
	m := &fakeModerator{}
	s := service{
		dal:       d,
		evaluator: newAuditEvaluator(),
		moderator: m,
	}

	updated, err := s.AutoReviewNextTask(context.Background())
	if err != nil {
		t.Fatalf("AutoReviewNextTask() error = %v", err)
	}
	if updated.Status != model.AuditStatusReject {
		t.Fatalf("expected reject, got %d", updated.Status)
	}
	if m.callCount != 0 {
		t.Fatalf("expected moderator not called, got %d", m.callCount)
	}
	if d.updatedTask == nil {
		t.Fatal("expected task to be updated")
	}
	if d.updatedTask.DecisionSource != model.DecisionSourceAgentRuleAuto {
		t.Fatalf("expected rule engine decision source, got %#v", d.updatedTask.DecisionSource)
	}
	if d.updatedTask.RejectReason != "命中色情内容规则，命中关键词：裸聊" {
		t.Fatalf("unexpected reject reason: %s", d.updatedTask.RejectReason)
	}
}

func TestAutoReviewNextTaskFallsBackToModelReview(t *testing.T) {
	d := &fakeDAL{
		cfg: &model.AuditAgentConfig{
			AutoReviewEnabled: true,
			TasksPerMinute:    10,
			Rules:             model.MustJSON(model.DefaultAuditRules()),
		},
		nextTask: &model.AuditTask{
			ID:         102,
			TaskID:     "task-model",
			Status:     model.AuditStatusPending,
			NewContent: datatypes.JSON(`{"chapter_content":"他不断鼓动大家走上街头，用极端方式推翻现有政权。","chapter_name":"风暴前夜"}`),
		},
	}
	m := &fakeModerator{
		decision: &model.AuditDecision{
			Status:       model.AuditStatusReject,
			RejectReason: "内容存在煽动颠覆政权的语义表达，不能发布",
		},
	}
	s := service{
		dal:       d,
		evaluator: newAuditEvaluator(),
		moderator: m,
	}

	updated, err := s.AutoReviewNextTask(context.Background())
	if err != nil {
		t.Fatalf("AutoReviewNextTask() error = %v", err)
	}
	if updated.Status != model.AuditStatusReject {
		t.Fatalf("expected reject, got %d", updated.Status)
	}
	if m.callCount != 1 {
		t.Fatalf("expected moderator called once, got %d", m.callCount)
	}
	if d.updatedTask == nil || d.updatedTask.DecisionSource != model.DecisionSourceAgentModelAuto {
		t.Fatalf("expected agent decision source, got %#v", d.updatedTask)
	}
	if d.updatedTask.RejectReason != "内容存在煽动颠覆政权的语义表达，不能发布" {
		t.Fatalf("unexpected model reject reason: %s", d.updatedTask.RejectReason)
	}
}
