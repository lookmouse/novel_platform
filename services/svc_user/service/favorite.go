package service

import (
	"context"
	"novel_platform/svc_user/model"
)

func (s *service) CheckFavorite(ctx context.Context, bookId, userId int64) (bool, error) {
	favorite, err := s.dal.GetFavorite(ctx, bookId, userId)
	if err != nil {
		return false, err
	}
	if favorite == nil {
		return false, nil
	}
	return true, nil
}

func (s *service) DeleteFavorite(ctx context.Context, bookId, userId int64) error {
	err := s.dal.DeleteFavorite(ctx, bookId, userId)
	return err
}

func (s *service) AddNewFavorite(ctx context.Context, bookId, userId int64) error {
	favorite := &model.Favorite{
		BookId: bookId,
		UserID: userId,
	}
	err := s.dal.AddNewFavorite(ctx, favorite)
	return err
}

func (s *service) GetFavoriteBookIds(ctx context.Context, userId int64, pageIndex, pageSize int32) ([]int64, int64, error) {
	bookIds, total, err := s.dal.GetFavoriteBookIds(ctx, userId, pageIndex, pageSize)
	if err != nil {
		return nil, total, err
	}
	return bookIds, total, nil
}
