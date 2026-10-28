package service

import (
	"context"
	"errors"
	"novel_platform/svc_user/model"
	"reflect"
	"testing"
)

func Test_service_CheckFavorite(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
		userId int64
	}
	tests := []struct {
		name      string
		mockSetup func(m *MockDal)
		args      args
		want      bool
		wantErr   bool
	}{
		{
			name: "FavoriteExists",
			mockSetup: func(m *MockDal) {
				m.GetFavoriteFunc = func(ctx context.Context, bookId, userId int64) (*model.Favorite, error) {
					return &model.Favorite{ID: 1, BookId: bookId, UserID: userId}, nil
				}
			},
			args:    args{ctx: context.Background(), bookId: 100, userId: 1},
			want:    true,
			wantErr: false,
		},
		{
			name: "FavoriteNotExists",
			mockSetup: func(m *MockDal) {
				m.GetFavoriteFunc = func(ctx context.Context, bookId, userId int64) (*model.Favorite, error) {
					return nil, nil
				}
			},
			args:    args{ctx: context.Background(), bookId: 100, userId: 1},
			want:    false,
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *MockDal) {
				m.GetFavoriteFunc = func(ctx context.Context, bookId, userId int64) (*model.Favorite, error) {
					return nil, errors.New("db error")
				}
			},
			args:    args{ctx: context.Background(), bookId: 100, userId: 1},
			want:    false,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDal := &MockDal{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockDal)
			}
			s := &service{dal: mockDal}
			got, err := s.CheckFavorite(tt.args.ctx, tt.args.bookId, tt.args.userId)
			if (err != nil) != tt.wantErr {
				t.Errorf("service.CheckFavorite() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("service.CheckFavorite() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_DeleteFavorite(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
		userId int64
	}
	tests := []struct {
		name      string
		mockSetup func(m *MockDal)
		args      args
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *MockDal) {
				m.DeleteFavoriteFunc = func(ctx context.Context, bookId, userId int64) error {
					return nil
				}
			},
			args:    args{ctx: context.Background(), bookId: 100, userId: 1},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *MockDal) {
				m.DeleteFavoriteFunc = func(ctx context.Context, bookId, userId int64) error {
					return errors.New("db error")
				}
			},
			args:    args{ctx: context.Background(), bookId: 100, userId: 1},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDal := &MockDal{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockDal)
			}
			s := &service{dal: mockDal}
			if err := s.DeleteFavorite(tt.args.ctx, tt.args.bookId, tt.args.userId); (err != nil) != tt.wantErr {
				t.Errorf("service.DeleteFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_service_AddNewFavorite(t *testing.T) {
	type args struct {
		ctx    context.Context
		bookId int64
		userId int64
	}
	tests := []struct {
		name      string
		mockSetup func(m *MockDal)
		args      args
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *MockDal) {
				m.AddNewFavoriteFunc = func(ctx context.Context, favorite *model.Favorite) error {
					return nil
				}
			},
			args:    args{ctx: context.Background(), bookId: 100, userId: 1},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *MockDal) {
				m.AddNewFavoriteFunc = func(ctx context.Context, favorite *model.Favorite) error {
					return errors.New("db error")
				}
			},
			args:    args{ctx: context.Background(), bookId: 100, userId: 1},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDal := &MockDal{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockDal)
			}
			s := &service{dal: mockDal}
			if err := s.AddNewFavorite(tt.args.ctx, tt.args.bookId, tt.args.userId); (err != nil) != tt.wantErr {
				t.Errorf("service.AddNewFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_service_GetFavoriteBookIds(t *testing.T) {
	type args struct {
		ctx       context.Context
		userId    int64
		pageIndex int32
		pageSize  int32
	}
	tests := []struct {
		name      string
		mockSetup func(m *MockDal)
		args      args
		want      []int64
		want1     int64
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *MockDal) {
				m.GetFavoriteBookIdsFunc = func(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error) {
					return []int64{100, 101}, 2, nil
				}
			},
			args:    args{ctx: context.Background(), userId: 1, pageIndex: 1, pageSize: 10},
			want:    []int64{100, 101},
			want1:   2,
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *MockDal) {
				m.GetFavoriteBookIdsFunc = func(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error) {
					return nil, 0, errors.New("db error")
				}
			},
			args:    args{ctx: context.Background(), userId: 1, pageIndex: 1, pageSize: 10},
			want:    nil,
			want1:   0,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDal := &MockDal{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockDal)
			}
			s := &service{dal: mockDal}
			got, got1, err := s.GetFavoriteBookIds(tt.args.ctx, tt.args.userId, tt.args.pageIndex, tt.args.pageSize)
			if (err != nil) != tt.wantErr {
				t.Errorf("service.GetFavoriteBookIds() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.GetFavoriteBookIds() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("service.GetFavoriteBookIds() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}
