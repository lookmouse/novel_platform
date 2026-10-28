package dal

import (
	"context"
	"novel_platform/svc_user/model"
	"reflect"
	"testing"
)

func Test_dal_GetFavorite(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
		userId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    *model.Favorite
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetFavorite(tt.args.ctx, tt.args.bookId, tt.args.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetFavorite() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_DeleteFavorite(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
		userId int64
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
			if err := tt.d.DeleteFavorite(tt.args.ctx, tt.args.bookId, tt.args.userId); (err != nil) != tt.wantErr {
				t.Errorf("dal.DeleteFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_AddNewFavorite(t *testing.T) {
	type args struct {
		ctx      context.Context
		favorite *model.Favorite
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
			if err := tt.d.AddNewFavorite(tt.args.ctx, tt.args.favorite); (err != nil) != tt.wantErr {
				t.Errorf("dal.AddNewFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_GetFavoriteBookIds(t *testing.T) {
	type args struct {
		ctx       context.Context
		userId    int64
		pageIndex int32
		pageSize  int32
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []int64
		want1   int64
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, err := tt.d.GetFavoriteBookIds(tt.args.ctx, tt.args.userId, tt.args.pageIndex, tt.args.pageSize)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetFavoriteBookIds() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetFavoriteBookIds() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("dal.GetFavoriteBookIds() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}
