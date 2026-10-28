package service

import (
	"context"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"reflect"
	"testing"
)

func Test_service_GetChapterInfo(t *testing.T) {
	type args struct {
		ctx context.Context
		id  int64
	}
	tests := []struct {
		name     string
		s        *service
		args     args
		wantResp *svc_content.ChapterInfo
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetChapterInfo(tt.args.ctx, tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GetChapterInfo() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("service.GetChapterInfo() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func Test_service_CreateChapter(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.CreateChapterRequest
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
			if err := tt.s.CreateChapter(tt.args.ctx, tt.args.req); (err != nil) != tt.wantErr {
				t.Errorf("service.CreateChapter() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_service_UpdateChapter(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateChapterRequest
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		want    *svc_content.BaseResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.UpdateChapter(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.UpdateChapter() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.UpdateChapter() = %v, want %v", got, tt.want)
			}
		})
	}
}
