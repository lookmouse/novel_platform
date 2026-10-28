package service

import (
	"context"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"novel_platform/svc_content/model"
	"reflect"
	"testing"
)

func Test_service_GetTargetBooks(t *testing.T) {
	type args struct {
		ctx     context.Context
		req     *svc_content.GetTargetBooksRequest
		showAll bool
	}
	tests := []struct {
		name     string
		s        *service
		args     args
		wantResp *svc_content.GetTargetBooksResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetTargetBooks(tt.args.ctx, tt.args.req, tt.args.showAll)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GetTargetBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("service.GetTargetBooks() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func Test_service_MGetBooksById(t *testing.T) {
	type args struct {
		ctx     context.Context
		req     *svc_content.MGetBooksByIdRequest
		showAll bool
	}
	tests := []struct {
		name     string
		s        *service
		args     args
		wantResp *svc_content.MGetBooksByIdResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.MGetBooksById(tt.args.ctx, tt.args.req, tt.args.showAll)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.MGetBooksById() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("service.MGetBooksById() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func Test_service_GetAuthorBooks(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.GetAuthorBooksRequest
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		want    *svc_content.GetAuthorBooksResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.GetAuthorBooks(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GetAuthorBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.GetAuthorBooks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_CreateNewBook(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.CreateNewBookRequest
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		want    *svc_content.CreateNewBookResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.CreateNewBook(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.CreateNewBook() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.CreateNewBook() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_UpdateBookDesc(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateBookDescRequest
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
			got, err := tt.s.UpdateBookDesc(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.UpdateBookDesc() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.UpdateBookDesc() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_SearchBooks(t *testing.T) {
	type args struct {
		ctx     context.Context
		keyword string
	}
	tests := []struct {
		name     string
		s        *service
		args     args
		wantList []*model.Book
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotList, err := tt.s.SearchBooks(tt.args.ctx, tt.args.keyword)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.SearchBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotList, tt.wantList) {
				t.Errorf("service.SearchBooks() = %v, want %v", gotList, tt.wantList)
			}
		})
	}
}

func Test_service_ModifyBookMeta(t *testing.T) {
	type args struct {
		ctx         context.Context
		newBookMeta model.Book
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
			if err := tt.s.ModifyBookMeta(tt.args.ctx, tt.args.newBookMeta); (err != nil) != tt.wantErr {
				t.Errorf("service.ModifyBookMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_service_UpdateBookMeta(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateBookMetaRequest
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
			got, err := tt.s.UpdateBookMeta(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.UpdateBookMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.UpdateBookMeta() = %v, want %v", got, tt.want)
			}
		})
	}
}
