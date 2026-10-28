package dal

import (
	"context"
	"novel_platform/svc_content/model"
	"reflect"
	"testing"
)

func Test_dal_GetTargetBooks(t *testing.T) {
	type args struct {
		ctx      context.Context
		listType int8
		limit    int8
		showAll  bool
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.Book
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetTargetBooks(tt.args.ctx, tt.args.listType, tt.args.limit, tt.args.showAll)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetTargetBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetTargetBooks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_MGetBooksById(t *testing.T) {
	type args struct {
		ctx     context.Context
		bookIds []int64
		showAll bool
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.Book
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.MGetBooksById(tt.args.ctx, tt.args.bookIds, tt.args.showAll)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.MGetBooksById() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.MGetBooksById() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_GetAuthorBooks(t *testing.T) {
	type args struct {
		ctx       context.Context
		authorId  int64
		pageIndex int64
		pageSize  int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.Book
		want1   int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, err := tt.d.GetAuthorBooks(tt.args.ctx, tt.args.authorId, tt.args.pageIndex, tt.args.pageSize)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetAuthorBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetAuthorBooks() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("dal.GetAuthorBooks() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func Test_dal_CreateNewBook(t *testing.T) {
	type args struct {
		ctx  context.Context
		book *model.Book
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.CreateNewBook(tt.args.ctx, tt.args.book)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.CreateNewBook() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("dal.CreateNewBook() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_GetBookById(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    *model.Book
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetBookById(tt.args.ctx, tt.args.bookId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetBookById() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetBookById() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_UpdateBookDesc(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
		desc   string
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
			if err := tt.d.UpdateBookDesc(tt.args.ctx, tt.args.bookId, tt.args.desc); (err != nil) != tt.wantErr {
				t.Errorf("dal.UpdateBookDesc() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_SearchBooks(t *testing.T) {
	type args struct {
		ctx     context.Context
		keyword string
	}
	tests := []struct {
		name      string
		d         dal
		args      args
		wantBooks []*model.Book
		wantErr   bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotBooks, err := tt.d.SearchBooks(tt.args.ctx, tt.args.keyword)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.SearchBooks() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotBooks, tt.wantBooks) {
				t.Errorf("dal.SearchBooks() = %v, want %v", gotBooks, tt.wantBooks)
			}
		})
	}
}

func Test_dal_DeleteBookById(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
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
			if err := tt.d.DeleteBookById(tt.args.ctx, tt.args.bookId); (err != nil) != tt.wantErr {
				t.Errorf("dal.DeleteBookById() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_ModifyBookMeta(t *testing.T) {
	type args struct {
		ctx  context.Context
		book *model.Book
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
			if err := tt.d.ModifyBookMeta(tt.args.ctx, tt.args.book); (err != nil) != tt.wantErr {
				t.Errorf("dal.ModifyBookMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_UpdateBookPublicFields(t *testing.T) {
	type args struct {
		ctx     context.Context
		bookId  int64
		updates map[string]interface{}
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
			if err := tt.d.UpdateBookPublicFields(tt.args.ctx, tt.args.bookId, tt.args.updates); (err != nil) != tt.wantErr {
				t.Errorf("dal.UpdateBookPublicFields() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
