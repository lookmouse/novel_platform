package service

import (
	"context"
	"errors"
	"novel_platform/svc_user/kitex_gen/svc_user"
	"novel_platform/svc_user/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func Test_service_UserLogin(t *testing.T) {
	// Setup password hash
	password := "123456"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	
	type args struct {
		ctx context.Context
		req *svc_user.UserLoginRequest
	}
	tests := []struct {
		name     string
		mockSetup func(m *MockDal)
		args     args
		wantResp *svc_user.UserLoginResponse
		wantErr  bool
	}{
		{
			name: "Success",
			mockSetup: func(m *MockDal) {
				m.LoginUserFunc = func(ctx context.Context, user *model.User) (*model.User, error) {
					return &model.User{
						ID:       1,
						Name:     "testuser",
						Email:    "test@example.com",
						Password: string(hashedPassword),
						Type:     model.UserTypeUser,
					}, nil
				}
			},
			args: args{
				ctx: context.Background(),
				req: &svc_user.UserLoginRequest{
					Email:    "test@example.com",
					Password: password,
				},
			},
			wantResp: &svc_user.UserLoginResponse{
				UserInfo: &svc_user.UserInfo{
					UserId: "1",
					Name:   "testuser",
					Email:  "test@example.com",
					Type:   "user",
				},
				// AccessToken will be checked separately as it's dynamic
			},
			wantErr: false,
		},
		{
			name: "UserNotFound",
			mockSetup: func(m *MockDal) {
				m.LoginUserFunc = func(ctx context.Context, user *model.User) (*model.User, error) {
					return nil, errors.New("record not found")
				}
			},
			args: args{
				ctx: context.Background(),
				req: &svc_user.UserLoginRequest{
					Email:    "nonexistent@example.com",
					Password: "password",
				},
			},
			wantResp: nil,
			wantErr:  true,
		},
		{
			name: "WrongPassword",
			mockSetup: func(m *MockDal) {
				m.LoginUserFunc = func(ctx context.Context, user *model.User) (*model.User, error) {
					return &model.User{
						ID:       1,
						Name:     "testuser",
						Email:    "test@example.com",
						Password: string(hashedPassword),
						Type:     model.UserTypeUser,
					}, nil
				}
			},
			args: args{
				ctx: context.Background(),
				req: &svc_user.UserLoginRequest{
					Email:    "test@example.com",
					Password: "wrongpassword",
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
			gotResp, err := s.UserLogin(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("service.UserLogin() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				assert.NotNil(t, gotResp)
				assert.Equal(t, tt.wantResp.UserInfo, gotResp.UserInfo)
				assert.NotNil(t, gotResp.AccessToken)
			}
		})
	}
}
