package dal

import (
	"context"
	"novel_platform/svc_audit/model"

	"github.com/cloudwego/kitex/pkg/klog"
	"gorm.io/gorm"
)

func (d dal) CreateAuditTask(ctx context.Context, newTask *model.AuditTask) (err error) {
	err = d.db.WithContext(ctx).Create(newTask).Error
	return
}

func (d dal) GetAuditTasksByPage(ctx context.Context, pageIndex, pageSize int32, userId int64, reviewScope int8) ([]*model.AuditTask, int64, error) {
	var total int64
	var tasks []*model.AuditTask
	if pageIndex < 1 {
		pageIndex = 1
	}
	offset := (pageIndex - 1) * pageSize
	query := d.db.WithContext(ctx).Table("audit_tasks")
	//userId非0时是展示给发文者看的
	if userId != 0 {
		authorQuery := query.Where("user_id = ? ", userId)
		if reviewScope == 1 {
			authorQuery = authorQuery.Where("status = ?", model.AuditStatusPending)
		} else if reviewScope == 2 {
			authorQuery = authorQuery.Where("status <> ?", model.AuditStatusPending)
		}
		err := authorQuery.Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
		err = authorQuery.Order("created_at desc").Limit(int(pageSize)).Offset(int(offset)).Find(&tasks).Error
		if err != nil {
			return nil, 0, err
		}
		return tasks, total, nil
	}
	adminQuery := query
	if reviewScope == 1 {
		adminQuery = adminQuery.Where("status = ?", model.AuditStatusPending)
	} else if reviewScope == 2 {
		adminQuery = adminQuery.Where("status <> ?", model.AuditStatusPending)
	}
	err := adminQuery.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	//非模型结构体用scan，模型(完整的数据库行内容)用find
	err = adminQuery.Order("created_at desc").Limit(int(pageSize)).Offset(int(offset)).Find(&tasks).Error
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

func (d dal) UpdateAuditTask(ctx context.Context, task *model.AuditTask) (*model.AuditTask, error) {
	query := d.db.WithContext(ctx).Model(&model.AuditTask{}).Where("id = ?", task.ID)
	var newTaskInfo model.AuditTask
	updates := map[string]interface{}{}
	if task.Status != 0 {
		updates["status"] = task.Status
	}
	if task.ReviewerID != 0 {
		updates["reviewer_id"] = task.ReviewerID
	}
	if task.RejectReason != "" || task.Status == model.AuditStatusPass {
		updates["reject_reason"] = task.RejectReason
	}
	if task.DecisionSource != "" {
		updates["decision_source"] = task.DecisionSource
	}
	if task.HitDetails != nil {
		updates["hit_details"] = task.HitDetails
	}
	if task.ReviewedAt != nil {
		updates["reviewed_at"] = task.ReviewedAt
	}
	if len(updates) == 0 {
		if err := query.First(&newTaskInfo).Error; err != nil {
			return nil, err
		}
		return &newTaskInfo, nil
	}
	err := query.Updates(updates).Error
	if err != nil {
		return nil, err
	}
	err = d.db.WithContext(ctx).Where("id = ?", task.ID).First(&newTaskInfo).Error
	klog.CtxInfof(ctx, "newTaskInfo:%v", newTaskInfo)
	if err != nil {
		return nil, err
	}
	return &newTaskInfo, err
}

func (d dal) GetPendingAuditTasks(ctx context.Context, userId int64) ([]*model.AuditTask, error) {
	var tasks []*model.AuditTask
	// 暂时获取前100条待审核任务
	err := d.db.WithContext(ctx).Where("user_id = ? AND status = ?", userId, 0).Order("created_at desc").Limit(100).Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (d dal) GetNextPendingAuditTask(ctx context.Context) (*model.AuditTask, error) {
	var task model.AuditTask
	err := d.db.WithContext(ctx).
		Where("status = ?", model.AuditStatusPending).
		Order("created_at asc").
		First(&task).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &task, nil
}

func (d dal) GetAuditAgentConfig(ctx context.Context) (*model.AuditAgentConfig, error) {
	var cfg model.AuditAgentConfig
	err := d.db.WithContext(ctx).First(&cfg, model.DefaultAuditAgentConfigID).Error
	if err == nil {
		return &cfg, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	defaultCfg := model.DefaultAuditAgentConfig()
	if err = d.db.WithContext(ctx).Create(defaultCfg).Error; err != nil {
		return nil, err
	}
	return defaultCfg, nil
}

func (d dal) SaveAuditAgentConfig(ctx context.Context, cfg *model.AuditAgentConfig) (*model.AuditAgentConfig, error) {
	if cfg.ID == 0 {
		cfg.ID = model.DefaultAuditAgentConfigID
	}
	var existing model.AuditAgentConfig
	err := d.db.WithContext(ctx).First(&existing, cfg.ID).Error
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
		if err = d.db.WithContext(ctx).Create(cfg).Error; err != nil {
			return nil, err
		}
	} else {
		err = d.db.WithContext(ctx).
			Model(&model.AuditAgentConfig{}).
			Where("id = ?", cfg.ID).
			Updates(map[string]interface{}{
				"auto_review_enabled": cfg.AutoReviewEnabled,
				"tasks_per_minute":    cfg.TasksPerMinute,
				"rules":               cfg.Rules,
			}).Error
		if err != nil {
			return nil, err
		}
	}
	var latest model.AuditAgentConfig
	if err = d.db.WithContext(ctx).First(&latest, cfg.ID).Error; err != nil {
		return nil, err
	}
	return &latest, nil
}
