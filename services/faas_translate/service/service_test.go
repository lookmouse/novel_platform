package service

import (
	"context"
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

func Test_service_TranslateSentence(t *testing.T) {
	type args struct {
		ctx        context.Context
		sourceText *string
		sourceLan  *string
		targetLan  *string
	}
	tests := []struct {
		name                   string
		s                      service
		args                   args
		wantTranslatedSentence string
		wantErr                bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotTranslatedSentence, err := tt.s.TranslateSentence(tt.args.ctx, tt.args.sourceText, tt.args.sourceLan, tt.args.targetLan)
			if (err != nil) != tt.wantErr {
				t.Fatalf("service.TranslateSentence() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if gotTranslatedSentence != tt.wantTranslatedSentence {
				t.Errorf("service.TranslateSentence() = %v, want %v", gotTranslatedSentence, tt.wantTranslatedSentence)
			}
		})
	}
}
