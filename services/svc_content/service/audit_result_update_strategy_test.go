package service

import (
	"context"
	"novel_platform/svc_content/model"
	"testing"
)

func TestUpdateBookStrategy_Process(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *model.AuditResult
	}
	tests := []struct {
		name    string
		u       UpdateBookStrategy
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.u.Process(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("UpdateBookStrategy.Process() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdateVolumeStrategy_Process(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *model.AuditResult
	}
	tests := []struct {
		name    string
		u       UpdateVolumeStrategy
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.u.Process(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("UpdateVolumeStrategy.Process() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestUpdateChapterStrategy_Process(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *model.AuditResult
	}
	tests := []struct {
		name    string
		u       UpdateChapterStrategy
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.u.Process(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("UpdateChapterStrategy.Process() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
