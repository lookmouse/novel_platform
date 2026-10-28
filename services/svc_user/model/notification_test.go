package model

import "testing"

func TestNotification_TableName(t *testing.T) {
	tests := []struct {
		name string
		n    Notification
		want string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.n.TableName(); got != tt.want {
				t.Errorf("Notification.TableName() = %v, want %v", got, tt.want)
			}
		})
	}
}
