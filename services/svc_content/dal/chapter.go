package dal

import (
	"context"
	"errors"
	"novel_platform/svc_content/model"

	"github.com/cloudwego/kitex/pkg/klog"
	"gorm.io/gorm"
)

const (
	PreChapter  = 1
	NextChapter = 2
)

func (d dal) GetChaptersByVolumeId(ctx context.Context, volumeId int64, showAll bool) ([]*model.Chapter, error) {
	var chapters []*model.Chapter
	query := d.db.WithContext(ctx)
	var err error
	if showAll {
		err = query.Where("volume_id=?", volumeId).Find(&chapters).Error
	} else {
		err = query.Where("status = ? AND volume_id=?", 1, volumeId).Find(&chapters).Error
	}
	if err != nil {
		return nil, err
	}
	return chapters, nil
}
func (d dal) GetChapterByChapterId(ctx context.Context, chapterId int64) (*model.Chapter, error) {
	var chapter model.Chapter
	query := d.db.WithContext(ctx)
	err := query.Where("id=?", chapterId).First(&chapter).Error
	if err != nil {
		// 如果记录不存在，First 会返回 ErrRecordNotFound
		// 我们将其视为 nil 返回，而不是错误
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &chapter, nil
}
func (d dal) GetPreOrNextChapterIdByChapterId(ctx context.Context, chapterId int64, category int64) (int64, error) {
	var chapter model.Chapter
	query := d.db.WithContext(ctx)
	err := query.Where("id=?", chapterId).First(&chapter).Error
	if err != nil {
		return -1, err
	}
	var targetChapter model.Chapter
	if category == PreChapter {
		err := d.db.WithContext(ctx).Where("volume_id = ?", chapter.VolumeID).Where("order_num = ?", chapter.OrderNum-1).First(&targetChapter).Error
		if err != nil {
			return -1, err
		}
	} else if category == NextChapter {
		err := d.db.WithContext(ctx).Where("volume_id = ?", chapter.VolumeID).Where("order_num = ?", chapter.OrderNum+1).First(&targetChapter).Error
		if err != nil {
			return -1, err
		}
	}
	return targetChapter.ID, nil
}

func (d dal) GetChapterLastOrder(ctx context.Context, volumeId int64) (int64, error) {
	klog.CtxInfof(ctx, "volumeId:%v ", volumeId)
	query := d.db.WithContext(ctx)
	var lastOrder int64
	err := query.Table("chapters").Select("order_num").Where("volume_id = ?", volumeId).Order("order_num desc").Limit(1).Scan(&lastOrder).Error
	if err != nil {
		return -1, err
	}
	return lastOrder, nil
}

func (d dal) CreateNewChapter(ctx context.Context, chapter *model.Chapter) error {
	query := d.db.WithContext(ctx)
	err := query.Create(chapter).Error
	if err != nil {
		return err
	}
	return nil
}
func (d dal) DeleteChapterById(ctx context.Context, chapterId int64) error {
	err := d.db.WithContext(ctx).Delete(&model.Chapter{}, chapterId).Error
	return err
}
func (d dal) ModifyChapterMeta(ctx context.Context, chapter *model.Chapter) error {
	err := d.db.WithContext(ctx).Model(&model.Chapter{}).Where("id = ?", chapter.ID).Updates(chapter).Error
	return err
}

func (d dal) UpdateChapterPublicFields(ctx context.Context, chapterId int64, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = gorm.Expr("NOW()")
	return d.db.WithContext(ctx).Model(&model.Chapter{}).Where("id = ?", chapterId).Updates(updates).Error
}
