package dal

import (
	"context"
	"errors"
	"fmt"
	"novel_platform/svc_user/model"
	"time"

	"gorm.io/gorm"
)

func (d dal) GetFavorite(ctx context.Context, bookId, userId int64) (*model.Favorite, error) {
	var favorite *model.Favorite
	query := d.db.WithContext(ctx)
	err := query.Where("book_id = ? and user_id = ?", bookId, userId).First(&favorite).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return favorite, nil
}
func (d dal) DeleteFavorite(ctx context.Context, bookId, userId int64) error {
	query := d.db.WithContext(ctx)
	err := query.Where("book_id = ? and user_id = ?", bookId, userId).Delete(&model.Favorite{}).Error
	return err
}

func (d dal) AddNewFavorite(ctx context.Context, favorite *model.Favorite) error {
	favorite.UpdatedAt = time.Now()
	err := d.db.WithContext(ctx).Create(&favorite).Error
	return err
}

func (d dal) GetFavoriteBookIds(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error) {
	var bookIds []int64
	var total int64
	err := d.db.WithContext(ctx).Model(&model.Favorite{}).Where("user_id = ?", userId).Count(&total).Error
	if err != nil {
		return nil, 0, errors.New(fmt.Sprint("获取用户收藏书的总数失败: ", err.Error()))
	}
	offset := (pageIndex - 1) * pageSize
	err = d.db.WithContext(ctx).Table("favorites").Limit(int(pageSize)).Offset(int(offset)).Order("updated_at desc").Select("book_id").Where("user_id = ?", userId).Scan(&bookIds).Error
	return bookIds, total, err
}
