package mq

import (
	"context"
	"testing"
)

func TestSendAuditResult(t *testing.T) {
	type args struct {
		ctx context.Context
		msg *AuditResult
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
			if err := SendAuditResult(tt.args.ctx, tt.args.msg); (err != nil) != tt.wantErr {
				t.Errorf("SendAuditResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
