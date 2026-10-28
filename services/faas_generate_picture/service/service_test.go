package service

import (
	"context"
	"novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture"
	"reflect"
	"testing"
)

func TestInit(t *testing.T) {
	tests := []struct {
		name string
		want Service
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Init(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Init() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_GeneratePicture(t *testing.T) {
	type args struct {
		ctx      context.Context
		loraType faas_generate_picture.LoraType
		prompt   string
	}
	tests := []struct {
		name    string
		s       service
		args    args
		want    string
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.GeneratePicture(tt.args.ctx, tt.args.loraType, tt.args.prompt)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GeneratePicture() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("service.GeneratePicture() = %v, want %v", got, tt.want)
			}
		})
	}
}
