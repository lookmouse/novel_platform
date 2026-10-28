package dal

import (
	"context"
	"testing"
)

func Test_dal_UpdateUserInfo(t *testing.T) {
	type args struct {
		ctx         context.Context
		newName     string
		newPassword string
		userId      int64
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
			if err := tt.d.UpdateUserInfo(tt.args.ctx, tt.args.newName, tt.args.newPassword, tt.args.userId); (err != nil) != tt.wantErr {
				t.Errorf("dal.UpdateUserInfo() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
