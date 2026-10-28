package service

import (
	"novel_platform/svc_audit/dal"
	"reflect"
	"testing"
)

func TestInit(t *testing.T) {
	type args struct {
		d dal.DAL
	}
	tests := []struct {
		name string
		args args
		want Service
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Init(tt.args.d); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Init() = %v, want %v", got, tt.want)
			}
		})
	}
}
