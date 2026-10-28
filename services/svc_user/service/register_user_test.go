package service

import (
	"context"
	"errors"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"novel_platform/svc_user/model"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_service_UserRegister(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_user.UserRegisterRequest
	}
	tests := []struct {
		name     string
		mockSetup func(m *MockDal)
		args     args
		wantResp *svc_user.UserRegisterResponse
		wantErr  bool
	}{
		{
			name: "Success",
			mockSetup: func(m *MockDal) {
				m.RegisterUserFunc = func(ctx context.Context, user *model.User) (*model.User, error) {
					user.ID = 1
					return user, nil
				}
			},
			args: args{
				ctx: context.Background(),
				req: &svc_user.UserRegisterRequest{
					UserName: "testuser",
					Password: "password123",
					Email:    "test@example.com",
					Type:     "user",
				},
			},
			wantResp: &svc_user.UserRegisterResponse{
				UserInfo: &svc_user.UserInfo{
					UserId: "1",
					Name:   "testuser",
					Email:  "test@example.com",
					Type:   "user",
				},
				// AccessToken and Base checked separately
			},
			wantErr: false,
		},
		{
			name: "RegisterFail",
			mockSetup: func(m *MockDal) {
				m.RegisterUserFunc = func(ctx context.Context, user *model.User) (*model.User, error) {
					return nil, errors.New("database error")
				}
			},
			args: args{
				ctx: context.Background(),
				req: &svc_user.UserRegisterRequest{
					UserName: "testuser",
					Password: "password123",
					Email:    "test@example.com",
					Type:     "user",
				},
			},
			wantResp: nil,
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDal := &MockDal{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockDal)
			}
			s := &service{dal: mockDal}
			gotResp, err := s.UserRegister(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("service.UserRegister() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				assert.NotNil(t, gotResp)
				assert.Equal(t, tt.wantResp.UserInfo, gotResp.UserInfo)
				assert.NotNil(t, gotResp.AccessToken)
				assert.NotNil(t, gotResp.Base)
				assert.Equal(t, int64(200), gotResp.Base.StatusCode)
			}
		})
	}
}
