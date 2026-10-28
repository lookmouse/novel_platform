package service

import (
	"context"
	"encoding/json"
	"novel_platform/svc_audit/model"
	"reflect"
	"testing"
)

func Test_service_CreateAuditTask(t *testing.T) {
	type args struct {
		ctx        context.Context
		resourceId int64
		userId     int64
		taskType   int8
		taskId     string
		preContent string
		newContent string
	}
	tests := []struct {
		name    string
		s       service
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.s.CreateAuditTask(tt.args.ctx, tt.args.resourceId, tt.args.userId, tt.args.taskType, tt.args.taskId, tt.args.preContent, tt.args.newContent); (err != nil) != tt.wantErr {
				t.Errorf("service.CreateAuditTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_service_GetAuditTasksByPage(t *testing.T) {
	type args struct {
		ctx       context.Context
		pageIndex int32
		pageSize  int32
		userId    int64
	}
	tests := []struct {
		name      string
		s         service
		args      args
		wantTasks []*model.AuditTask
		wantTotal int64
		wantErr   bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTasks, gotTotal, err := tt.s.GetAuditTasksByPage(tt.args.ctx, tt.args.pageIndex, tt.args.pageSize, tt.args.userId, 0)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GetAuditTasksByPage() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotTasks, tt.wantTasks) {
				t.Errorf("service.GetAuditTasksByPage() gotTasks = %v, want %v", gotTasks, tt.wantTasks)
			}
			if gotTotal != tt.wantTotal {
				t.Errorf("service.GetAuditTasksByPage() gotTotal = %v, want %v", gotTotal, tt.wantTotal)
			}
		})
	}
}

func Test_service_ModifyAuditTask(t *testing.T) {
	type args struct {
		ctx  context.Context
		task *model.AuditTask
	}
	tests := []struct {
		name    string
		s       service
		args    args
		want    *model.AuditTask
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.ModifyAuditTask(tt.args.ctx, tt.args.task)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.ModifyAuditTask() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.ModifyAuditTask() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_GetPendingAuditTasks(t *testing.T) {
	type args struct {
		ctx    context.Context
		userId int64
	}
	tests := []struct {
		name      string
		s         service
		args      args
		wantTasks []*model.AuditTask
		wantErr   bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTasks, err := tt.s.GetPendingAuditTasks(tt.args.ctx, tt.args.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GetPendingAuditTasks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotTasks, tt.wantTasks) {
				t.Errorf("service.GetPendingAuditTasks() = %v, want %v", gotTasks, tt.wantTasks)
			}
		})
	}
}

func Test_service_GetAuditAgentConfigRepairsCorruptedBuiltinRules(t *testing.T) {
	d := &fakeDAL{
		cfg: &model.AuditAgentConfig{
			ID:                model.DefaultAuditAgentConfigID,
			AutoReviewEnabled: true,
			TasksPerMinute:    30,
			Rules: model.MustJSON([]model.AuditRule{
				{
					ID:           "pornography",
					Category:     "??",
					Description:  "????????",
					Enabled:      true,
					Priority:     100,
					Threshold:    1,
					RejectReason: "????",
					Keywords:     []string{"??", "？"},
				},
			}),
		},
	}
	s := service{dal: d}

	cfg, rules, err := s.GetAuditAgentConfig(context.Background())
	if err != nil {
		t.Fatalf("GetAuditAgentConfig() error = %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(rules))
	}
	if rules[0].Category != "色情" {
		t.Fatalf("expected repaired category, got %q", rules[0].Category)
	}
	if rules[0].RejectReason != "命中色情内容规则" {
		t.Fatalf("expected repaired reject reason, got %q", rules[0].RejectReason)
	}
	if len(rules[0].Keywords) == 0 || rules[0].Keywords[0] != "裸体" {
		t.Fatalf("expected repaired keywords, got %#v", rules[0].Keywords)
	}
	if d.savedCfg == nil {
		t.Fatal("expected repaired config to be saved")
	}
	if !reflect.DeepEqual(cfg.Rules, model.MustJSON(rules)) {
		t.Fatalf("expected saved rules to match normalized rules, got %s", string(cfg.Rules))
	}
}

func Test_service_UpdateAuditAgentConfigNormalizesBuiltinRules(t *testing.T) {
	d := &fakeDAL{}
	s := service{dal: d}
	rawRules, err := json.Marshal([]model.AuditRule{
		{
			ID:           "pornography",
			Category:     "??",
			Description:  "??????",
			Enabled:      true,
			Priority:     100,
			Threshold:    1,
			RejectReason: "????",
			Keywords:     []string{"??"},
		},
	})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	cfg, rules, err := s.UpdateAuditAgentConfig(context.Background(), true, 20, string(rawRules))
	if err != nil {
		t.Fatalf("UpdateAuditAgentConfig() error = %v", err)
	}
	if d.savedCfg == nil {
		t.Fatal("expected config to be saved")
	}
	if len(rules) != 1 || rules[0].Category != "色情" {
		t.Fatalf("expected normalized rules, got %#v", rules)
	}
	if rules[0].RejectReason != "命中色情内容规则" {
		t.Fatalf("expected normalized reject reason, got %q", rules[0].RejectReason)
	}
	if len(rules[0].Keywords) == 0 || rules[0].Keywords[0] != "裸体" {
		t.Fatalf("expected default keywords after normalization, got %#v", rules[0].Keywords)
	}
	if cfg.TasksPerMinute != 20 {
		t.Fatalf("expected tasks_per_minute to be preserved, got %d", cfg.TasksPerMinute)
	}
}
