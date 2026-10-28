package main

import (
	"context"
	faas_generate_picture "novel_platform/faas_generate_picture/kitex_gen/faas_generate_picture"
	"reflect"
	"testing"
)

func TestGeneratePictureServiceImpl_GeneratePicture(t *testing.T) {
	type args struct {
		ctx context.Context
		req *faas_generate_picture.GeneratePictureRequest
	}
	tests := []struct {
		name     string
		s        *GeneratePictureServiceImpl
		args     args
		wantResp *faas_generate_picture.GeneratePictureResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GeneratePicture(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GeneratePictureServiceImpl.GeneratePicture() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("GeneratePictureServiceImpl.GeneratePicture() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}

func TestGeneratePictureServiceImpl_GeneratePicProgress(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name     string
		s        *GeneratePictureServiceImpl
		args     args
		wantResp *faas_generate_picture.GeneratePicProgressResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.s.GeneratePicProgress(tt.args.ctx)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GeneratePictureServiceImpl.GeneratePicProgress() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("GeneratePictureServiceImpl.GeneratePicProgress() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}
