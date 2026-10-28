package service

import (
	"context"
	"errors"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"testing"
)

func Test_service_UpdateUserInfo(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.UpdateUserInfoRequest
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
				m.UpdateUserInfoFunc = func(ctx context.Context, newName, newPassword string, userId int64) error {
					if newName != "newname" {
						return errors.New("name mismatch")
					}
					// Password will be hashed, so we can't easily check equality with original
					if newPassword == "" {
						return errors.New("password empty")
					}
					if userId != 1 {
						return errors.New("userId mismatch")
					}
					return nil
				}
			},
			args: args{
				ctx: context.Background(),
				req: &svc_user.UpdateUserInfoRequest{
					NewName_:     "newname",
					NewPassword_: "newpassword",
					UserId:      1,
				},
			},
			wantErr: false,
		},
		{
			name: "DalError",
			mockSetup: func(m *MockDal) {
				m.UpdateUserInfoFunc = func(ctx context.Context, newName, newPassword string, userId int64) error {
					return errors.New("db error")
				}
			},
			args: args{
				ctx: context.Background(),
				req: &svc_user.UpdateUserInfoRequest{
					NewName_:     "newname",
					NewPassword_: "newpassword",
					UserId:      1,
				},
			},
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
			if err := s.UpdateUserInfo(tt.args.ctx, tt.args.req); (err != nil) != tt.wantErr {
				t.Errorf("service.UpdateUserInfo() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
