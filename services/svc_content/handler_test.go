package main

import (
	"context"
	svc_content "novel_platform/svc_content/kitex_gen/svc_content"
	"reflect"
	"testing"
)

func TestContentServiceImpl_GetTargetBooks(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.GetTargetBooksRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.GetTargetBooksResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetTargetBooks(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.GetTargetBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.GetTargetBooks() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_MGetBooksById(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.MGetBooksByIdRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.MGetBooksByIdResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.MGetBooksById(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.MGetBooksById() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.MGetBooksById() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_GetChapterContent(t *testing.T) {
	type args struct {
		ctx       context.Context
		chapterId int64
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.ChapterInfo
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetChapterContent(tt.args.ctx, tt.args.chapterId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.GetChapterContent() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.GetChapterContent() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_GetAuthorBooks(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.GetAuthorBooksRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.GetAuthorBooksResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetAuthorBooks(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.GetAuthorBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.GetAuthorBooks() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_CreateNewBook(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.CreateNewBookRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.CreateNewBookResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.CreateNewBook(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.CreateNewBook() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.CreateNewBook() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_UpdateBookInfoDesc(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateBookDescRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UpdateBookInfoDesc(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.UpdateBookInfoDesc() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.UpdateBookInfoDesc() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_CreateVolume(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.CreateVolumeRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.CreateVolume(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.CreateVolume() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.CreateVolume() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_CreateChapter(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.CreateChapterRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.CreateChapter(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.CreateChapter() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.CreateChapter() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_GetHistoryList(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.GetHistoryListRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.GetHistoryListResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetHistoryList(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.GetHistoryList() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.GetHistoryList() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_UpdateHistoryProgress(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateHistoryProgressRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UpdateHistoryProgress(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.UpdateHistoryProgress() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.UpdateHistoryProgress() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_SearchBooks(t *testing.T) {
	type args struct {
		ctx     context.Context
		keyword string
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.SearchBooksResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.SearchBooks(tt.args.ctx, tt.args.keyword)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.SearchBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.SearchBooks() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_ModifyBookMeta(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.ModifyBookMetaRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.ModifyBookMeta(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.ModifyBookMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.ModifyBookMeta() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_UpdateBookMeta(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateBookMetaRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UpdateBookMeta(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.UpdateBookMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.UpdateBookMeta() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_UpdateVolume(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateVolumeRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UpdateVolume(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.UpdateVolume() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.UpdateVolume() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestContentServiceImpl_UpdateChapter(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateChapterRequest
	}
	tests := []struct {
		name     string
		s        *ContentServiceImpl
		args     args
		wantResp *svc_content.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UpdateChapter(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ContentServiceImpl.UpdateChapter() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("ContentServiceImpl.UpdateChapter() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}
