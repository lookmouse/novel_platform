package producer

import (
	"context"
	"novel_platform/svc_content/model"
	"testing"
)

func TestSendAuditTask(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *model.AuditMessage
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := SendAuditTask(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("SendAuditTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
