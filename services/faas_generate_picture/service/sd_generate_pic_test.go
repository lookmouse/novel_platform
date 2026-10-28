package service

import (
	"context"
	"novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture"
	"novel_platform/faas_generate_picture/model"
	"reflect"
	"testing"
)

func Test_service_sdGeneratePicByPrompt(t *testing.T) {
	type args struct {
		ctx      context.Context
		loraType faas_generate_picture.LoraType
		prompt   string
	}
	tests := []struct {
		name    string
		s       service
		args    args
		want    []byte
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.sdGeneratePicByPrompt(tt.args.ctx, tt.args.loraType, tt.args.prompt)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.sdGeneratePicByPrompt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.sdGeneratePicByPrompt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_GetSDProgress(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name    string
		s       service
		args    args
		want    *model.SDProgressResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.GetSDProgress(tt.args.ctx)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.GetSDProgress() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.GetSDProgress() = %v, want %v", got, tt.want)
			}
		})
	}
}
