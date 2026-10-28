package service

import (
	"context"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"reflect"
	"testing"
)

func Test_service_GetHistoryList(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.GetHistoryListRequest
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		want    *svc_content.GetHistoryListResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.GetHistoryList(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GetHistoryList() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.GetHistoryList() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_UpdateHistoryProgress(t *testing.T) {
	type args struct {
		ctx       context.Context
		userId    int64
		bookId    int64
		volumeId  int64
		chapterId int64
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
			if err := tt.s.UpdateHistoryProgress(tt.args.ctx, tt.args.userId, tt.args.bookId, tt.args.volumeId, tt.args.chapterId); (err != nil) != tt.wantErr {
				t.Errorf("service.UpdateHistoryProgress() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
