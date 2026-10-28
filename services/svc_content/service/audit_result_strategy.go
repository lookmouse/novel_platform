package service

import (
	"context"
	"fmt"
	"log"
	"novel_platform/svc_content/dal"
	"novel_platform/svc_content/model"
)

// AuditResultStrategy 接口定义
type AuditResultStrategy interface {
	Process(ctx context.Context, auditResult *model.AuditResult) error
}

func (s *service) HandleAuditResult(ctx context.Context, result *model.AuditResult) error {
	// 1. 从 s 内部的 map 获取策略
	strategy, ok := s.auditStrategies[result.TaskType]
	if !ok {
		return fmt.Errorf("unknown task type: %d", result.TaskType)
	}
	// 2. 执行策略
	return strategy.Process(ctx, result)
}

type NewBookStrategy struct {
	dal dal.DAL
}

func (n NewBookStrategy) Process(ctx context.Context, msg *model.AuditResult) error {
	bookMeta := &model.Book{
		BookID: msg.ResourceID,
		Status: int32(msg.Result),
	}
	if err := n.dal.ModifyBookMeta(ctx, bookMeta); err != nil {
		// 简单判断是否为唯一键冲突，如果是则忽略日志，否则打印错误
		log.Printf("⚠️作者通知入库失败 (请人工手动入库该通知):AuditTaskResult: %v。err: %v", msg, err)
		return err
	}
	return nil
}

type NewVolumeStrategy struct {
	dal dal.DAL
}

func (n NewVolumeStrategy) Process(ctx context.Context, msg *model.AuditResult) error {
	volumeMeta := &model.Volume{
		ID:     msg.ResourceID,
		Status: int32(msg.Result),
	}
	err := n.dal.ModifyVolumeMeta(ctx, volumeMeta)
	if err != nil {
		log.Printf("⚠️通知作者失败 (请人工手动入库该通知):AuditTaskResult: %v。err: %v", msg, err)
		return err
	}
	return nil
}

type NewChapterStrategy struct {
	dal dal.DAL
}

func (n NewChapterStrategy) Process(ctx context.Context, msg *model.AuditResult) error {
	chapterMeta := &model.Chapter{
		ID:     msg.ResourceID,
		Status: int32(msg.Result),
	}
	err := n.dal.ModifyChapterMeta(ctx, chapterMeta)
	if err != nil {
		log.Printf("⚠️通知作者失败 (请人工手动入库该通知):AuditTaskResult: %v。err: %v", msg, err)
		return err
	}
	return nil
}
