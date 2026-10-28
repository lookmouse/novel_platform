package model

import "testing"

func TestVolume_TableName(t *testing.T) {
	tests := []struct {
		name string
		v    Volume
		want string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.TableName(); got != tt.want {
				t.Errorf("Volume.TableName() = %v, want %v", got, tt.want)
			}
		})
	}
}
