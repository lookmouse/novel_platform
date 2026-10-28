package main

import (
	"context"
	faas_translate "novel_platform/faas_translate/kitex_gen/faas_translate"
	"reflect"
	"testing"
)

func TestTranslateServiceImpl_TranslateSentence(t *testing.T) {
	type args struct {
		ctx context.Context
		req *faas_translate.TranslateRequest
	}
	tests := []struct {
		name     string
		h        *TranslateServiceImpl
		args     args
		wantResp *faas_translate.TranslateResponse
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResp, err := tt.h.TranslateSentence(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("TranslateServiceImpl.TranslateSentence() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if !reflect.DeepEqual(gotResp, tt.wantResp) {
				t.Errorf("TranslateServiceImpl.TranslateSentence() = %v, want %v", gotResp, tt.wantResp)
			}
		})
	}
}
