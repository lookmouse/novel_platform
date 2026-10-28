package model

import "testing"

func TestReadHistory_TableName(t *testing.T) {
	tests := []struct {
		name string
		r    ReadHistory
		want string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.TableName(); got != tt.want {
				t.Errorf("ReadHistory.TableName() = %v, want %v", got, tt.want)
			}
		})
	}
}
