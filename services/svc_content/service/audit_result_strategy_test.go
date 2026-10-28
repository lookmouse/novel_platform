package service

import (
	"context"
	"novel_platform/svc_content/model"
	"testing"
)

func Test_service_HandleAuditResult(t *testing.T) {
	type args struct {
		ctx    context.Context
		result *model.AuditResult
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.s.HandleAuditResult(tt.args.ctx, tt.args.result); (err != nil) != tt.wantErr {
				t.Errorf("service.HandleAuditResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewBookStrategy_Process(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *model.AuditResult
	}
	tests := []struct {
		name    string
		n       NewBookStrategy
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.n.Process(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("NewBookStrategy.Process() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewVolumeStrategy_Process(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *model.AuditResult
	}
	tests := []struct {
		name    string
		n       NewVolumeStrategy
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.n.Process(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("NewVolumeStrategy.Process() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewChapterStrategy_Process(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *model.AuditResult
	}
	tests := []struct {
		name    string
		n       NewChapterStrategy
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.n.Process(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("NewChapterStrategy.Process() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
