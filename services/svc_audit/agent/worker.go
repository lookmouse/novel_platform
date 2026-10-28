package agent

import (
	"context"
	"log"
	"novel_platform/svc_audit/model"
	"novel_platform/svc_audit/mq"
	"novel_platform/svc_audit/service"
	"time"
)

func StartAutoReviewWorker(s service.Service) {
	go func() {
		log.Println("🤖 自动审核 agent 已启动")
		for {
			cfg, _, err := s.GetAuditAgentConfig(context.Background())
			if err != nil {
				log.Printf("⚠️ 读取审核 agent 配置失败: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}
			if !cfg.AutoReviewEnabled {
				time.Sleep(2 * time.Second)
				continue
			}
			task, err := s.AutoReviewNextTask(context.Background())
			if err != nil {
				log.Printf("⚠️ 自动审核任务处理失败: %v", err)
			} else if task != nil && task.Status != model.AuditStatusPending {
				if err = mq.SendAuditResult(context.Background(), &mq.AuditResult{
					ID:             task.ID,
					ResourceID:     task.ResourceID,
					TaskType:       task.TaskType,
					UserID:         task.UserID,
					Result:         task.Status,
					RejectedReason: task.RejectReason,
					PreContent:     string(task.PreContent),
					NewContent:     string(task.NewContent),
				}); err != nil {
					log.Printf("⚠️ 自动审核结果发送失败: %v", err)
				}
			}
			time.Sleep(reviewInterval(cfg.TasksPerMinute))
		}
	}()
}

func reviewInterval(tasksPerMinute int32) time.Duration {
	if tasksPerMinute <= 0 {
		tasksPerMinute = 1
	}
	interval := time.Minute / time.Duration(tasksPerMinute)
	if interval < 200*time.Millisecond {
		return 200 * time.Millisecond
	}
	return interval
}
