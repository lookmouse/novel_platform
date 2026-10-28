package model

import "testing"

func TestAuditTask_TableName(t *testing.T) {
	tests := []struct {
		name string
		a    AuditTask
		want string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.TableName(); got != tt.want {
				t.Errorf("AuditTask.TableName() = %v, want %v", got, tt.want)
			}
		})
	}
}
