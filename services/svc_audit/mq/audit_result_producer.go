package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// 对应我们之前定义的 AuditTask 结构，用于序列化发消息
type AuditResult struct {
	ID             int64  `json:"id"`
	ResourceID     int64  `json:"resource_id"`
	TaskType       int8   `json:"task_type"`
	UserID         int64  `json:"user_id"`
	Result         int8   `json:"result"`
	RejectedReason string `json:"rejected_reason"`
	PreContent     string `json:"pre_content"`
	NewContent     string `json:"new_content"`
}

func SendAuditResult(ctx context.Context, msg *AuditResult) error {
	// 1. 序列化结构体为 JSON Bytes
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("json marshal failed: %w", err)
	}

	// 2. 设置超时上下文，防止卡死
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	mqChannel, err := mqConn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	// 3. 发布消息
	err = mqChannel.PublishWithContext(ctx,
		auditResultExchangeName, // exchange (空字符串表示使用默认交换机)
		"",                      // routing key: fanout 模式下填空即可，因为它会忽略路由键直接广播
		false,                   // mandatory
		false,                   // immediate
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
	log.Printf("✅ Sent audit result: %d", msg.ID)
	return nil
}
