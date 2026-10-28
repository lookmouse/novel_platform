package main

import (
	"context"
	svc_audit "novel_platform/svc_audit/kitex_gen/svc_audit"
	"reflect"
	"testing"
)

func TestAuditServiceImpl_GetAuditTasks(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_audit.GetAuditTasksByPageRequest
	}
	tests := []struct {
		name     string
		s        *AuditServiceImpl
		args     args
		wantResp *svc_audit.GetAuditTasksByPageResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetAuditTasks(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("AuditServiceImpl.GetAuditTasks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("AuditServiceImpl.GetAuditTasks() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestAuditServiceImpl_ChangeAuditTaskStatus(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_audit.ChangeAuditTaskRequest
	}
	tests := []struct {
		name     string
		s        *AuditServiceImpl
		args     args
		wantResp *svc_audit.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.ChangeAuditTaskStatus(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("AuditServiceImpl.ChangeAuditTaskStatus() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("AuditServiceImpl.ChangeAuditTaskStatus() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestAuditServiceImpl_GetPendingAuditTasks(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_audit.GetPendingAuditTasksRequest
	}
	tests := []struct {
		name     string
		s        *AuditServiceImpl
		args     args
		wantResp *svc_audit.GetAuditTasksByPageResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetPendingAuditTasks(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("AuditServiceImpl.GetPendingAuditTasks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("AuditServiceImpl.GetPendingAuditTasks() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}
