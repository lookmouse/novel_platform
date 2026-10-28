package main

import (
	"context"
	"encoding/json"
	svc_audit "novel_platform/svc_audit/kitex_gen/svc_audit"
	"novel_platform/svc_audit/model"
	"novel_platform/svc_audit/mq"
	"novel_platform/svc_audit/service"

	"github.com/cloudwego/kitex/pkg/klog"
)

// AuditServiceImpl implements the last service interface defined in the IDL.
type AuditServiceImpl struct {
	service service.Service
}

func convertAuditTask(task *model.AuditTask) *svc_audit.AuditTask {
	auditTask := &svc_audit.AuditTask{
		Id:             task.ID,
		TaskId:         task.TaskID,
		ResourceId:     task.ResourceID,
		UserId:         task.UserID,
		Status:         task.Status,
		ReviewerId:     task.ReviewerID,
		PreContent:     string(task.PreContent),
		NewContent_:    string(task.NewContent),
		TaskType:       task.TaskType,
		CreatedAt:      task.CreatedAt.UnixMilli(),
		RejectReason:   task.RejectReason,
		DecisionSource: task.DecisionSource,
		HitDetails:     string(task.HitDetails),
	}
	if task.ReviewedAt != nil {
		auditTask.ReviewedAt = task.ReviewedAt.UnixMilli()
	}
	return auditTask
}

// GetAuditTasks implements the AuditServiceImpl interface.
func (s *AuditServiceImpl) GetAuditTasks(ctx context.Context, req *svc_audit.GetAuditTasksByPageRequest) (resp *svc_audit.GetAuditTasksByPageResponse, err error) {
	tasks, total, err := s.service.GetAuditTasksByPage(ctx, req.GetPageIndex(), req.GetPageSize(), req.GetUserId(), req.GetReviewScope())
	auditTasks := make([]*svc_audit.AuditTask, 0)
	for _, task := range tasks {
		auditTasks = append(auditTasks, convertAuditTask(task))
	}
	resp = &svc_audit.GetAuditTasksByPageResponse{
		AuditTasks: auditTasks,
		Total:      total,
	}
	return
}

// ChangeAuditTaskStatus implements the AuditServiceImpl interface.
func (s *AuditServiceImpl) ChangeAuditTaskStatus(ctx context.Context, req *svc_audit.ChangeAuditTaskRequest) (resp *svc_audit.BaseResponse, err error) {
	task := &model.AuditTask{
		ID:           req.GetId(),
		ReviewerID:   req.GetReviewerId(),
		Status:       req.GetStatus(),
		RejectReason: req.GetRejectReason(),
	}
	klog.CtxInfof(ctx, "前端传来的req:%v", req)
	klog.CtxInfof(ctx, "change audit task status: %v", task)
	auditTask, err := s.service.ModifyAuditTask(ctx, task)
	if err != nil {
		klog.CtxErrorf(ctx, "modifyAuditTaskStatus failed,任务ID:%d, ,err:%v", req.GetId(), err)
		return nil, err
	}
	msg := &mq.AuditResult{
		ID:             auditTask.ID,
		ResourceID:     auditTask.ResourceID,
		TaskType:       auditTask.TaskType,
		UserID:         auditTask.UserID,
		Result:         auditTask.Status,
		RejectedReason: auditTask.RejectReason,
		PreContent:     string(auditTask.PreContent),
		NewContent:     string(auditTask.NewContent),
	}
	klog.CtxInfof(ctx, "站内信功能检查——msg:%v", msg)
	//给svc_user发送站内
	err = mq.SendAuditResult(ctx, msg)
	if err != nil {
		//给用户发送站内信失败，无法通知用户了
		//后续应该做个容灾，记录这种情况，通知管理人员（lark、管理后台之类的）进行手动处理
		klog.Errorf("send audit result: %v", err)
	}
	return &svc_audit.BaseResponse{
		Code:    0,
		Message: "审核任务状态已更新",
	}, nil
}

// GetPendingAuditTasks implements the AuditServiceImpl interface.
func (s *AuditServiceImpl) GetPendingAuditTasks(ctx context.Context, req *svc_audit.GetPendingAuditTasksRequest) (resp *svc_audit.GetAuditTasksByPageResponse, err error) {
	tasks, err := s.service.GetPendingAuditTasks(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	auditTasks := make([]*svc_audit.AuditTask, 0)
	for _, task := range tasks {
		auditTasks = append(auditTasks, convertAuditTask(task))
	}
	resp = &svc_audit.GetAuditTasksByPageResponse{
		AuditTasks: auditTasks,
		Total:      int64(len(auditTasks)),
	}
	return
}

// GetAuditAgentConfig implements the AuditServiceImpl interface.
func (s *AuditServiceImpl) GetAuditAgentConfig(ctx context.Context, req *svc_audit.GetAuditAgentConfigRequest) (resp *svc_audit.AuditAgentConfigResponse, err error) {
	cfg, rules, err := s.service.GetAuditAgentConfig(ctx)
	if err != nil {
		return nil, err
	}
	rawRules, err := json.Marshal(rules)
	if err != nil {
		return nil, err
	}
	resp = &svc_audit.AuditAgentConfigResponse{
		AutoReviewEnabled: cfg.AutoReviewEnabled,
		TasksPerMinute:    cfg.TasksPerMinute,
		RulesJson:         string(rawRules),
		UpdatedAt:         cfg.UpdatedAt.UnixMilli(),
	}
	return resp, nil
}

// UpdateAuditAgentConfig implements the AuditServiceImpl interface.
func (s *AuditServiceImpl) UpdateAuditAgentConfig(ctx context.Context, req *svc_audit.UpdateAuditAgentConfigRequest) (resp *svc_audit.BaseResponse, err error) {
	_, _, err = s.service.UpdateAuditAgentConfig(ctx, req.GetAutoReviewEnabled(), req.GetTasksPerMinute(), req.GetRulesJson())
	if err != nil {
		return nil, err
	}
	return &svc_audit.BaseResponse{
		Code:    0,
		Message: "审核 agent 配置已更新",
	}, nil
}
