package dal

import (
	"context"
	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"novel_platform/svc_content/model"
	"time"

	"gorm.io/gorm"
)

const (
	HighWaterMark = 100 // 触发阈值
	LowWaterMark  = 50  //保留数量
)

func (d dal) GetUserHistoryList(ctx context.Context, userId int64, pageIndex, pageSize int) ([]*model.ReadHistory, int64, error) {
	var list []*model.ReadHistory
	var realCount int64
	// 1. 查总数
	if err := d.db.Model(&model.ReadHistory{}).Where("user_id = ?", userId).Count(&realCount).Error; err != nil {
		return nil, 0, err
	}

	// 2. 业务限制：只展示前 50 条
	displayTotal := realCount
	if displayTotal > 50 {
		displayTotal = 50
	}

	// 3. 计算 Offset
	offset := (pageIndex - 1) * pageSize

	// 4. 联表查询
	err := d.db.WithContext(ctx).
		Where("user_id = ?", userId).
		Order("updated_at desc").
		Limit(pageSize).
		Offset(offset).
		Preload("Book", func(db *gorm.DB) *gorm.DB {
			return db.Select("book_id", "book_name", "cover_uri")
		}).
		Preload("Volume", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "title", "order_num")
		}).
		Preload("Chapter", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "title", "order_num")
		}).
		Find(&list).Error
	log.Infof("list:%v", list)
	if err != nil {
		log.Error(err.Error())
		return nil, 0, err
	}
	return list, displayTotal, nil
}

// UpdateHistoryProgress 更新进度 + 触发异步清理
func (d dal) UpdateHistoryProgress(ctx context.Context, userId, bookId, volumeId, chapterId int64, progress int) error {
	var history model.ReadHistory
	// 1. 查找或初始化
	// 如果存在则获取，不存在则初始化结构体
	err := d.db.WithContext(ctx).
		Where("user_id = ? AND book_id = ?", userId, bookId).
		FirstOrInit(&history).Error
	if err != nil {
		return err
	}
	// 2. 更新字段
	history.UserID = userId
	history.BookID = bookId
	history.VolumeID = volumeId
	history.ChapterID = chapterId
	history.Progress = progress
	history.UpdatedAt = time.Now() // 显式刷新时间、
	// 3. 保存 (Insert or Update)
	if err := d.db.Save(&history).Error; err != nil {
		return err
	}
	// 4. 异步清理旧数据
	// 使用 context.Background() 因为这是后台任务，不受请求超时影响
	go d.trimHistory(context.Background(), userId)
	return nil
}

// trimHistory 私有方法：保留最近 50 条，攒到 100 条再删
func (d dal) trimHistory(ctx context.Context, userId int64) {
	var count int64
	d.db.Model(&model.ReadHistory{}).Where("user_id = ?", userId).Count(&count)
	// 没到 100 条，不清理
	if count <= HighWaterMark {
		return
	}
	// 查出所有 ID，按时间倒序
	var allIDs []int64
	err := d.db.Model(&model.ReadHistory{}).
		Where("user_id = ?", userId).
		Order("updated_at desc").
		Pluck("id", &allIDs).Error
	if err != nil {
		log.Error(err)
		return
	}
	if len(allIDs) > LowWaterMark {
		// 切片：我们要删除的是 index 50 之后的所有 ID
		idsToDelete := allIDs[LowWaterMark:]
		if len(idsToDelete) > 0 {
			d.db.Where("id IN ?", idsToDelete).Delete(&model.ReadHistory{})
		}
	}
}
