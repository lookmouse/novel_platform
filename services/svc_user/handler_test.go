package main

import (
	"context"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"reflect"
	"testing"
)

func TestSvcUserServiceImpl_UserRegister(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.UserRegisterRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.UserRegisterResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UserRegister(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.UserRegister() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.UserRegister() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_UserLogin(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.UserLoginRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.UserLoginResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UserLogin(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.UserLogin() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.UserLogin() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_UpdateUserInfo(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.UpdateUserInfoRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.UpdateUserInfo(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.UpdateUserInfo() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.UpdateUserInfo() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_CheckFavorite(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.FavoriteRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp bool
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.CheckFavorite(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.CheckFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if gotResp != tt.wantResp {
				t.Errorf("SvcUserServiceImpl.CheckFavorite() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_DeleteFavorite(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.FavoriteRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.DeleteFavorite(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.DeleteFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.DeleteFavorite() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_AddNewFavorite(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.FavoriteRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.AddNewFavorite(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.AddNewFavorite() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.AddNewFavorite() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_GetFavoriteBookIds(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.GetFavoriteBookIdsRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.GetFavoriteBookIdsResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetFavoriteBookIds(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.GetFavoriteBookIds() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.GetFavoriteBookIds() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_GetNotifications(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.GetNotificationsRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.GetNotificationsResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GetNotifications(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.GetNotifications() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.GetNotifications() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestSvcUserServiceImpl_ReadNotification(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.ReadNotificationRequest
	}
	tests := []struct {
		name     string
		s        *SvcUserServiceImpl
		args     args
		wantResp *svc_user.BaseResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.ReadNotification(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("SvcUserServiceImpl.ReadNotification() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("SvcUserServiceImpl.ReadNotification() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}
