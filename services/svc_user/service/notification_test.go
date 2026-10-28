package service

import (
	"context"
	"errors"
	"novel_platform/svc_user/model"
	"reflect"
	"testing"
)

func Test_service_CreateNewNotification(t *testing.T) {
	type args struct {
		ctx         context.Context
		auditResult *model.AuditResult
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
				m.CreateNewNotificationFunc = func(ctx context.Context, notification *model.Notification) error {
					return nil
				}
			},
			args: args{
				ctx: context.Background(),
				auditResult: &model.AuditResult{
					TaskType: 1, // NewBookStrategy
					Result:   1, // Passed
				},
			},
			wantErr: false,
		},
		{
			name: "UnknownStrategy",
			mockSetup: func(m *MockDal) {
			},
			args: args{
				ctx: context.Background(),
				auditResult: &model.AuditResult{
					TaskType: 99, // Unknown
				},
			},
			wantErr: true,
		},
		{
			name: "DalError",
			mockSetup: func(m *MockDal) {
				m.CreateNewNotificationFunc = func(ctx context.Context, notification *model.Notification) error {
					return errors.New("db error")
				}
			},
			args: args{
				ctx: context.Background(),
				auditResult: &model.AuditResult{
					TaskType: 1,
					Result:   1,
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
			if err := s.CreateNewNotification(tt.args.ctx, tt.args.auditResult); (err != nil) != tt.wantErr {
				t.Errorf("service.CreateNewNotification() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_service_GetNotifications(t *testing.T) {
	type args struct {
		ctx    context.Context
		userId int64
	}
	tests := []struct {
		name      string
		mockSetup func(m *MockDal)
		args      args
		want      []*model.Notification
		want1     int64
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *MockDal) {
				m.GetNotificationsFunc = func(ctx context.Context, userId int64) ([]*model.Notification, error) {
					return []*model.Notification{
						{ID: 1, IsRead: 0},
						{ID: 2, IsRead: 1},
					}, nil
				}
			},
			args: args{ctx: context.Background(), userId: 1},
			want: []*model.Notification{
				{ID: 1, IsRead: 0},
				{ID: 2, IsRead: 1},
			},
			want1:   1, // One unread
			wantErr: false,
		},
		{
			name: "DalError",
			mockSetup: func(m *MockDal) {
				m.GetNotificationsFunc = func(ctx context.Context, userId int64) ([]*model.Notification, error) {
					return nil, errors.New("db error")
				}
			},
			args:    args{ctx: context.Background(), userId: 1},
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
			got, got1, err := s.GetNotifications(tt.args.ctx, tt.args.userId)
			if (err != nil) != tt.wantErr {
				t.Errorf("service.GetNotifications() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.GetNotifications() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("service.GetNotifications() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func Test_service_ReadNotifications(t *testing.T) {
	type args struct {
		ctx           context.Context
		notifications []int64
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
				m.ReadNotificationsFunc = func(ctx context.Context, notifications []int64) error {
					return nil
				}
			},
			args:    args{ctx: context.Background(), notifications: []int64{1, 2}},
			wantErr: false,
		},
		{
			name: "DalError",
			mockSetup: func(m *MockDal) {
				m.ReadNotificationsFunc = func(ctx context.Context, notifications []int64) error {
					return errors.New("db error")
				}
			},
			args:    args{ctx: context.Background(), notifications: []int64{1, 2}},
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
			if err := s.ReadNotifications(tt.args.ctx, tt.args.notifications); (err != nil) != tt.wantErr {
				t.Errorf("service.ReadNotifications() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
