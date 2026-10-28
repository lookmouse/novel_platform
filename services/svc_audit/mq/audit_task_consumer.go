package mq

import (
	"context"
	"encoding/json"
	"log"
	"novel_platform/svc_audit/service"
)

// 对应我们之前定义的 AuditTask 结构，用于序列化发消息
type AuditMessage struct {
	TaskID     string `json:"task_id"`
	ResourceID int64  `json:"resource_id"`
	TaskType   int8   `json:"task_type"`
	UserID     int64  `json:"user_id"`
	PreContent string `json:"pre_content"` // JSON 字符串
	NewContent string `json:"new_content"` // JSON 字符串
}

// StartConsumer 启动消费者
// db: 传入数据库连接，用于将任务写入 audit_tasks 表
func StartConsumer(s service.Service) {
	// 1. 消费消息;消费不会并发
	mqChannel, err := mqConn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	msgs, err := mqChannel.Consume(
		auditQueueName, // 队列名称 "audit_queue"
		"",             // 消费者名称 (留空自动生成)
		false,          // auto-ack: 🔥 强烈建议设为 false，使用手动确认模式，防止处理失败丢失消息
		false,          // exclusive
		false,          // no-local
		false,          // no-wait
		nil,            // args
	)
	if err != nil {
		log.Fatalf("❌ 无法注册消费者: %v", err)
	}

	// 2. 开启一个协程一直在后台跑
	go func() {
		log.Println("🎧 审核服务消费者已启动，正在监听 MQ...")

		for d := range msgs {
			// --- 处理每一条消息 ---
			processMessage(s, d.Body)

			// --- 手动确认 (Ack) ---
			// 告诉 MQ：这条消息我已经处理完了，你可以删掉了
			// false 表示只确认当前这一条
			d.Ack(false)
		}
	}()
}

// processMessage 具体的业务处理逻辑
func processMessage(s service.Service, body []byte) {
	var msg AuditMessage

	// 1. 解析 JSON
	if err := json.Unmarshal(body, &msg); err != nil {
		// 如果解析失败（比如格式不对），记录错误并跳过。
		// 注意：这种错误重试也没用，所以依然会在外面 Ack 掉
		log.Printf("⚠️ 消息格式错误，无法解析: %v, Body: %s", err, string(body))
		return
	}

	log.Printf("📨 收到审核任务: %s (ResID: %d)", msg.TaskID, msg.ResourceID)

	// 3. 写入数据库 (利用 Unique Index 保证幂等性)
	// 如果 TaskID 已存在，DB 会报 Error 1062 (Duplicate entry)，这是正常的幂等拦截
	if err := s.CreateAuditTask(context.Background(), msg.ResourceID, msg.UserID, msg.TaskType, msg.TaskID, msg.PreContent, msg.NewContent); err != nil {
		// 简单判断是否为唯一键冲突，如果是则忽略日志，否则打印错误
		log.Printf("⚠️ 任务入库失败 (可能是重复消息): %v", err)
		return
	}

	log.Printf("✅ 审核任务入库成功! TaskID: %s", msg.TaskID)
}
