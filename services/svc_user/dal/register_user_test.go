package dal

import (
	"context"
	"novel_platform/svc_user/model"
	"reflect"
	"testing"
)

func Test_dal_RegisterUser(t *testing.T) {
	type args struct {
		ctx      context.Context
		userInfo *model.User
	}
	tests := []struct {
		name    string
		d       dal
		args    args
		want    *model.User
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.d.RegisterUser(tt.args.ctx, tt.args.userInfo)
			if (err != nil) != tt.wantErr {
				t.Fatalf("dal.RegisterUser() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dal.RegisterUser() = %v, want %v", got, tt.want)
			}
		})
	}
}
