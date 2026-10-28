package consumer

import (
	"context"
	"encoding/json"
	"log"
	"novel_platform/svc_content/model"
	"novel_platform/svc_content/mq"
	"novel_platform/svc_content/service"

	"github.com/cloudwego/kitex/pkg/klog"
)

// StartConsumer 启动消费者
// db: 传入数据库连接，用于将任务写入 audit_tasks 表
func StartConsumer(s service.Service) {
	var mqConn = mq.GetMqConn()
	// 1. 消费消息;消费不会并发
	mqChannel, err := mqConn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	// 1. 确保交换机存在 (防止消费者先启动报错)
	err = mqChannel.ExchangeDeclare(
		"audit_result_exchange",
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		// 🔥 关键点：如果是启动失败，直接 Fatal 退出，不要让程序带着错误运行
		log.Fatalf("❌ 交换机声明失败: %v", err)
	}
	// 2. 声明临时队列
	q, err := mqChannel.QueueDeclare(
		"", // 随机名
		false,
		false,
		true, // 排他
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("❌ 队列声明失败: %v", err)
	}

	// 3. 绑定
	err = mqChannel.QueueBind(
		q.Name,
		"",
		"audit_result_exchange",
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("❌ 队列绑定失败: %v", err)
	}

	// 4. 消费这个随机队列
	msgs, err := mqChannel.Consume(
		q.Name, // 监听刚才生成的随机队列
		"", false, false, false, false, nil,
	)
	if err != nil {
		log.Fatalf("❌ 无法启动消费者: %v", err)
	}

	log.Printf("🎧 广播消费者启动成功！监听队列: %s", q.Name)

	// 2. 开启一个协程一直在后台跑
	go func() {
		log.Println("🎧 审核结果消费者已启动，正在监听 MQ...")

		for d := range msgs {
			// --- 处理每一条消息 ---
			processMessage(s, d.Body)

			// --- 手动确认 (Ack) ---
			// 告诉 MQ：这条消息我已经处理完了，你可以删掉了
			// false 表示只确认当前这一条
			err = d.Ack(false)
			if err != nil {
				klog.Errorf("确认消息失败,msgId:%v", d.MessageId)
			}
		}
	}()
}

// processMessage 具体的业务处理逻辑
func processMessage(s service.Service, body []byte) {
	var msg model.AuditResult
	// 1. 解析 JSON
	if err := json.Unmarshal(body, &msg); err != nil {
		// 如果解析失败（比如格式不对），记录错误并跳过。
		// 注意：这种错误重试也没用，所以依然会在外面 Ack 掉
		log.Printf("⚠️ 消息格式错误，无法解析: %v, Body: %s", err, string(body))
		return
	}
	log.Printf("📨 收到审核任务完成的结果: 任务ID: %v),开始将内容状态置为审核通过", msg.ID)
	log.Printf("svc_content收到的审核结果信息为:%v", msg)
	// 3. 写入数据库 (利用 Unique Index 保证幂等性)
	// 如果 TaskID 已存在，DB 会报 Error 1062 (Duplicate entry)，这是正常的幂等拦截
	if err := s.HandleAuditResult(context.Background(), &msg); err != nil {
		// 简单判断是否为唯一键冲突，如果是则忽略日志，否则打印错误
		log.Printf("⚠️作者通知入库失败 (请人工手动入库该通知):AuditTaskResult: %v。err: %v", msg, err)
		return
	}
	log.Printf("✅ 审核任务入库成功! ResultID: %v", msg.ID)
}
