package dal

import (
	"context"
	"novel_platform/svc_audit/model"
	"reflect"
	"testing"
)

func Test_dal_CreateAuditTask(t *testing.T) {
	type args struct {
		ctx     context.Context
		newTask *model.AuditTask
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.d.CreateAuditTask(tt.args.ctx, tt.args.newTask); (err != nil) != tt.wantErr {
				t.Errorf("dal.CreateAuditTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_GetAuditTasksByPage(t *testing.T) {
	type args struct {
		ctx       context.Context
		pageIndex int32
		pageSize  int32
		userId    int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.AuditTask
		want1   int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, err := tt.d.GetAuditTasksByPage(tt.args.ctx, tt.args.pageIndex, tt.args.pageSize, tt.args.userId, 0)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetAuditTasksByPage() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetAuditTasksByPage() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("dal.GetAuditTasksByPage() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func Test_dal_UpdateAuditTask(t *testing.T) {
	type args struct {
		ctx  context.Context
		task *model.AuditTask
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    *model.AuditTask
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.UpdateAuditTask(tt.args.ctx, tt.args.task)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.UpdateAuditTask() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.UpdateAuditTask() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_GetPendingAuditTasks(t *testing.T) {
	type args struct {
		ctx    context.Context
		userId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.AuditTask
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetPendingAuditTasks(tt.args.ctx, tt.args.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetPendingAuditTasks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetPendingAuditTasks() = %v, want %v", got, tt.want)
			}
		})
	}
}
