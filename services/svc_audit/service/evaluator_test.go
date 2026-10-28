package service

import (
	"novel_platform/svc_audit/model"
	"testing"

	"gorm.io/datatypes"
)

func TestAuditEvaluatorRejectsMatchedContent(t *testing.T) {
	evaluator := newAuditEvaluator()
	task := &model.AuditTask{
		NewContent: datatypes.JSON(`{"chapter_name":"危险章节","chapter_content":"他策划了一场炸弹袭击。","word_count":12}`),
	}
	rules := []model.AuditRule{
		{
			ID:           "violence",
			Category:     "暴力",
			Enabled:      true,
			Priority:     10,
			Threshold:    1,
			RejectReason: "命中暴力内容规则",
			Keywords:     []string{"炸弹袭击"},
		},
	}

	decision, err := evaluator.Evaluate(task, rules)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if decision.Status != model.AuditStatusReject {
		t.Fatalf("expected reject, got %d", decision.Status)
	}
	if len(decision.HitDetails) != 1 {
		t.Fatalf("expected 1 hit detail, got %d", len(decision.HitDetails))
	}
	if decision.HitDetails[0].Category != "暴力" {
		t.Fatalf("expected hit category violence, got %s", decision.HitDetails[0].Category)
	}
	if decision.RejectReason != "命中暴力内容规则，命中关键词：炸弹袭击" {
		t.Fatalf("expected reject reason with matched keyword, got %s", decision.RejectReason)
	}
}

func TestAuditEvaluatorPassesCleanContent(t *testing.T) {
	evaluator := newAuditEvaluator()
	task := &model.AuditTask{
		NewContent: datatypes.JSON(`{"book_name":"温暖小说","intro":"这是一段关于成长与陪伴的故事。","category":1}`),
	}

	decision, err := evaluator.Evaluate(task, model.DefaultAuditRules())
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if decision.Status != model.AuditStatusPass {
		t.Fatalf("expected pass, got %d", decision.Status)
	}
	if len(decision.HitDetails) != 0 {
		t.Fatalf("expected no hit details, got %d", len(decision.HitDetails))
	}
}
