package service

import (
	"context"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"novel_platform/svc_content/model"
	"reflect"
	"testing"
)

func Test_service_CreateVolume(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.CreateVolumeRequest
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.s.CreateVolume(tt.args.ctx, tt.args.req); (err != nil) != tt.wantErr {
				t.Errorf("service.CreateVolume() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_service_UpdateVolume(t *testing.T) {
	type args struct {
		ctx context.Context
		req *svc_content.UpdateVolumeRequest
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		want    *svc_content.BaseResponse
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.UpdateVolume(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.UpdateVolume() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("service.UpdateVolume() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_service_ModifyVolumeMeta(t *testing.T) {
	type args struct {
		ctx       context.Context
		newVolume model.Volume
	}
	tests := []struct {
		name    string
		s       *service
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.s.ModifyVolumeMeta(tt.args.ctx, tt.args.newVolume); (err != nil) != tt.wantErr {
				t.Errorf("service.ModifyVolumeMeta() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
