package dal

import (
	"context"
	"errors"
	"novel_platform/svc_content/model"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"gorm.io/gorm"
)

func (d dal) GetVolumesByBookId(ctx context.Context, bookId int64, showAll bool) ([]*model.Volume, error) {
	query := d.db.WithContext(ctx)
	var volumes []*model.Volume
	err := query.Where("book_id = ?", bookId).Find(&volumes).Error
	if err != nil {
		return nil, err
	}

	if showAll == false {
		var filteredVolumes []*model.Volume
		for _, volume := range volumes {
			if volume.Status == 1 {
				filteredVolumes = append(filteredVolumes, volume)
			}
		}
		return filteredVolumes, nil
	}
	return volumes, nil
}

func (d dal) CreateNewVolume(ctx context.Context, volume *model.Volume) (*model.Volume, error) {
	query := d.db.WithContext(ctx)
	err := query.Create(volume).Error
	return volume, err
}

func (d dal) GetVolumeLastOrder(ctx context.Context, bookId int64) (int64, error) {
	query := d.db.WithContext(ctx)
	var volume *model.Volume
	err := query.Where("book_id = ?", bookId).Order("order_num desc").First(&volume).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		log.Error(err.Error())
		return 0, err
	}
	return volume.OrderNum, nil
}

// 删除相关
func (d dal) DeleteVolumeById(ctx context.Context, volumeId int64) error {
	err := d.db.WithContext(ctx).Delete(&model.Volume{}, volumeId).Error
	return err
}

func (d dal) GetVolumeById(ctx context.Context, volumeId int64) (*model.Volume, error) {
	var volume model.Volume
	err := d.db.WithContext(ctx).First(&volume, volumeId).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &volume, nil
}

func (d dal) ModifyVolumeMeta(ctx context.Context, volume *model.Volume) error {
	err := d.db.WithContext(ctx).Model(&model.Volume{}).Where("id = ?", volume.ID).Updates(volume).Error
	return err
}

func (d dal) GetVolumeIdByChapterId(ctx context.Context, chapterId int64) (int64, error) {
	var volumeId int64
	err := d.db.WithContext(ctx).Table("chapters").Select("volume_id").Where("id = ?", chapterId).Limit(1).Scan(&volumeId).Error
	return volumeId, err
}

func (d dal) UpdateVolumeTitle(ctx context.Context, volumeId int64, title string) error {
	return d.db.WithContext(ctx).Model(&model.Volume{}).Where("id = ?", volumeId).Updates(map[string]interface{}{
		"title":      title,
		"updated_at": gorm.Expr("NOW()"),
	}).Error
}
