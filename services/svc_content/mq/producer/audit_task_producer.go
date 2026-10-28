package producer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"novel_platform/svc_content/model"
	"novel_platform/svc_content/mq"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// SendAuditTask 发送审核任务
func SendAuditTask(ctx context.Context, msg *model.AuditMessage) error {
	auditQueueName := mq.GetAuditQueueName()
	mqConn := mq.GetMqConn()
	// 1. 序列化结构体为 JSON Bytes
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("json marshal failed: %w", err)
	}

	// 2. 设置超时上下文，防止卡死
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// 3. 发布消息
	ch, err := mqConn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open tmp channel : %w", err)
	}
	err = ch.PublishWithContext(ctx,
		"",             // exchange (空字符串表示使用默认交换机)
		auditQueueName, // routing key (默认交换机下，路由键就是队列名)
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent, // 消息持久化
			Timestamp:    time.Now(),
		})
	if err != nil {
		log.Printf("❌ Failed to publish message: %v", err)
		return err
	}
	log.Printf("✅ Sent audit task: %v", msg.TaskID)
	return nil
}
