package dal

import (
	"context"
	"novel_platform/svc_user/model"
	"reflect"
	"testing"
)

func Test_dal_CreateNewNotification(t *testing.T) {
	type args struct {
		ctx          context.Context
		notification *model.Notification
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
			if err := tt.d.CreateNewNotification(tt.args.ctx, tt.args.notification); (err != nil) != tt.wantErr {
				t.Errorf("dal.CreateNewNotification() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_dal_GetNotifications(t *testing.T) {
	type args struct {
		ctx    context.Context
		userId int64
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    []*model.Notification
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.GetNotifications(tt.args.ctx, tt.args.userId)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.GetNotifications() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.GetNotifications() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_dal_ReadNotifications(t *testing.T) {
	type args struct {
		ctx             context.Context
		notificationIds []int64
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
			if err := tt.d.ReadNotifications(tt.args.ctx, tt.args.notificationIds); (err != nil) != tt.wantErr {
				t.Errorf("dal.ReadNotifications() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
