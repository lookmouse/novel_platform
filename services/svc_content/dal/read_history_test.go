package dal

import (
	"context"
	"novel_platform/svc_content/model"
	"reflect"
	"testing"
)

func Test_dal_GetUserHistoryList(t *testing.T) {
	type args struct {
		ctx       context.Context
		userId    int64
		pageIndex int
		pageSize  int
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.ReadHistory
		want1   int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, err := tt.d.GetUserHistoryList(tt.args.ctx, tt.args.userId, tt.args.pageIndex, tt.args.pageSize)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetUserHistoryList() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetUserHistoryList() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("dal.GetUserHistoryList() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func Test_dal_UpdateHistoryProgress(t *testing.T) {
	type args struct {
		ctx       context.Context
		userId    int64
		bookId    int64
		volumeId  int64
		chapterId int64
		progress  int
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
			if err := tt.d.UpdateHistoryProgress(tt.args.ctx, tt.args.userId, tt.args.bookId, tt.args.volumeId, tt.args.chapterId, tt.args.progress); (err != nil) != tt.wantErr {
				t.Errorf("dal.UpdateHistoryProgress() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_trimHistory(t *testing.T) {
	type args struct {
		ctx    context.Context
		userId int64
	}
	tests := []struct {
		name string
		d    dal
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.d.trimHistory(tt.args.ctx, tt.args.userId)
		})
	}
}
