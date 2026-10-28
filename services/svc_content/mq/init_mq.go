package mq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// 全局变量：RabbitMQ 连接
var mqConn *amqp.Connection
var auditQueueName = "audit_queue" // 队列名称

// InitMq 初始化 MQ 连接
func InitMq(dsn string) {
	var err error
	mqConn, err = amqp.Dial(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	// 注意：这里没有处理 conn.Close()，实际项目需要在 main 退出时关闭
	ch, err := mqConn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	// 声明队列 (生产者也声明一下，防止队列不存在报错)
	_, err = ch.QueueDeclare(
		auditQueueName, // name
		true,           // durable (持久化，重启MQ消息还在)
		false,          // delete when unused
		false,          // exclusive
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
	}
	err = ch.ExchangeDeclare(
		"audit_result_exchange",
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)
	log.Println("🐰 RabbitMQ Connected & Queue Declared!")
}
func GetMqConn() *amqp.Connection {
	return mqConn
}
func GetAuditQueueName() string {
	return auditQueueName
}
