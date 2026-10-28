package mq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// 全局变量，偷懒写法，正规项目建议tcc
var mqConn *amqp.Connection
var auditQueueName = "audit_queue"                    // 队列名称
var auditResultExchangeName = "audit_result_exchange" //传递审核结果

// InitAuditMq 初始化任务审核MQ连接
func InitAuditMq(dsn string) {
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

	//声明了消费者
	_, err = ch.QueueDeclare(
		auditQueueName, // name
		true,           // durable (持久化，重启MQ消息还在)
		false,          // delete when unused
		false,          // exclusive
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare the audit_queue: %v", err)
	}
	// 声明队列 (生产者也声明一下，防止队列不存在报错)
	err = ch.ExchangeDeclare(
		auditResultExchangeName,
		"fanout", // kind: 扇形交换机 (广播)
		true,     // durable
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare the audit_result_exchange: %v", err)
	}
	log.Println("🐰 RabbitMQ Connected & Queue Declared!")
}
