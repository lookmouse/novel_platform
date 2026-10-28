package service

import (
	"fmt"
	"novel_platform/svc_user/model"
	"strconv"
)

// NotificationStrategy 定义通知生成的策略接口
type NotificationStrategy interface {
	// GetTitle 获取通知标题
	GetTitle() string
	// GetContent 根据审核结果生成具体内容
	GetContent(auditResult *model.AuditResult) string
}

// 策略注册表
var notificationStrategies = map[int8]NotificationStrategy{
	1:  &NewBookStrategy{}, // 1是新书创建
	11: &NewVolumeStrategy{},
	21: &NewChapterStrategy{},
	4:  &UpdateBookStrategy{},
	14: &UpdateVolumeStrategy{},
	24: &UpdateChapterStrategy{},
}

func GetStrategy(taskType int8) (NotificationStrategy, error) {
	if strategy, ok := notificationStrategies[taskType]; ok {
		return strategy, nil
	}
	return nil, fmt.Errorf("unknown task type: %d", taskType)
}

// --- 公共的格式化辅助函数 (避免代码重复) ---
func formatContent(actionName string, res *model.AuditResult) string {
	prefix := "尊敬的用户，您好！"
	taskIdStr := strconv.FormatInt(res.ID, 10)

	if res.Result == 1 {
		return fmt.Sprintf("%s恭喜您，您提交的%s(任务id为:%s), 已经审核通过~期待您创造出更多有价值的内容~~",
			prefix, actionName, taskIdStr)
	}
	// 拒绝
	return fmt.Sprintf("%s很抱歉，您提交的%s(任务id为:%s), 未能通过审核，失败原因为:%v。相信您稍稍修改后，一定会审核通过的~~",
		prefix, actionName, taskIdStr, res.RejectedReason)
}

// --- 策略 1: 新书创建 ---
type NewBookStrategy struct{}

func (s *NewBookStrategy) GetTitle() string {
	return "新书创建审核结果通知"
}

func (s *NewBookStrategy) GetContent(res *model.AuditResult) string {
	actionName := "新书入库任务"
	return formatContent(actionName, res)
}

type NewVolumeStrategy struct{}

func (s *NewVolumeStrategy) GetTitle() string {
	return "新卷创建审核结果通知"
}
func (s *NewVolumeStrategy) GetContent(res *model.AuditResult) string {
	actionName := "新卷入库任务"
	return formatContent(actionName, res)
}

type NewChapterStrategy struct{}

func (s *NewChapterStrategy) GetTitle() string {
	return "新章创建审核结果通知"
}
func (s *NewChapterStrategy) GetContent(res *model.AuditResult) string {
	actionName := "新章入库任务"
	return formatContent(actionName, res)
}

type UpdateBookStrategy struct{}

func (s *UpdateBookStrategy) GetTitle() string {
	return "书籍修改审核结果通知"
}

func (s *UpdateBookStrategy) GetContent(res *model.AuditResult) string {
	actionName := "书籍信息修改任务"
	return formatContent(actionName, res)
}

type UpdateVolumeStrategy struct{}

func (s *UpdateVolumeStrategy) GetTitle() string {
	return "卷修改审核结果通知"
}

func (s *UpdateVolumeStrategy) GetContent(res *model.AuditResult) string {
	actionName := "卷信息修改任务"
	return formatContent(actionName, res)
}

type UpdateChapterStrategy struct{}

func (s *UpdateChapterStrategy) GetTitle() string {
	return "章节修改审核结果通知"
}

func (s *UpdateChapterStrategy) GetContent(res *model.AuditResult) string {
	actionName := "章节内容修改任务"
	return formatContent(actionName, res)
}
