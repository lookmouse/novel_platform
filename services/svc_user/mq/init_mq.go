package mq

import (
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// 全局变量，偷懒写法，正规项目建议tcc
var mqConn *amqp.Connection
var auditResultQueueName = "audit_result_queue" //传递审核结果

const (
	mqConnectRetryInterval = 2 * time.Second
)

// InitAuditMq 初始化任务审核MQ连接
func InitAuditMq(dsn string) {
	for {
		conn, err := amqp.Dial(dsn)
		if err != nil {
			log.Printf("Failed to connect to RabbitMQ: %v; retrying in %s", err, mqConnectRetryInterval)
			time.Sleep(mqConnectRetryInterval)
			continue
		}

		ch, err := conn.Channel()
		if err != nil {
			_ = conn.Close()
			log.Printf("Failed to open a channel: %v; retrying in %s", err, mqConnectRetryInterval)
			time.Sleep(mqConnectRetryInterval)
			continue
		}

		// 声明交换机，防止消费者先启动时报错。
		err = ch.ExchangeDeclare(
			"audit_result_exchange",
			"fanout",
			true,
			false,
			false,
			false,
			nil,
		)
		_ = ch.Close()
		if err != nil {
			_ = conn.Close()
			log.Printf("Failed to declare the audit_result_exchange: %v; retrying in %s", err, mqConnectRetryInterval)
			time.Sleep(mqConnectRetryInterval)
			continue
		}

		mqConn = conn
		break
	}
	log.Println("🐰 RabbitMQ Connected & Queue Declared!")
}
