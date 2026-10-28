package mq

import (
	"reflect"
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestInitMq(t *testing.T) {
	type args struct {
		dsn string
	}
	tests := []struct {
		name string
		args args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			InitMq(tt.args.dsn)
		})
	}
}

func TestGetMqConn(t *testing.T) {
	tests := []struct {
		name string
		want *amqp.Connection
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetMqConn(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetMqConn() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetAuditQueueName(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetAuditQueueName(); got != tt.want {
				t.Errorf("GetAuditQueueName() = %v, want %v", got, tt.want)
			}
		})
	}
}
