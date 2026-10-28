package model

import "testing"

func TestFavorite_TableName(t *testing.T) {
	tests := []struct {
		name string
		f    Favorite
		want string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.f.TableName(); got != tt.want {
				t.Errorf("Favorite.TableName() = %v, want %v", got, tt.want)
			}
		})
	}
}
