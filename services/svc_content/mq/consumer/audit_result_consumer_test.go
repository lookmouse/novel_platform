package consumer

import (
	"novel_platform/svc_content/service"
	"testing"
)

func TestStartConsumer(t *testing.T) {
	type args struct {
		s service.Service
	}
	tests := []struct {
		name string
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			StartConsumer(tt.args.s)
		})
	}
}

func Test_processMessage(t *testing.T) {
	type args struct {
		s    service.Service
		body []byte
	}
	tests := []struct {
		name string
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processMessage(tt.args.s, tt.args.body)
		})
	}
}
