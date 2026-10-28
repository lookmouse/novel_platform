package service

import (
	"context"
	"fmt"
	"novel_platform/svc_content/kitex_gen/svc_content"

	"github.com/cloudwego/kitex/pkg/klog"
)

func (s *service) GetHistoryList(ctx context.Context, req *svc_content.GetHistoryListRequest) (*svc_content.GetHistoryListResponse, error) {
	// 1. 调用 DAL
	histories, total, err := s.dal.GetUserHistoryList(ctx, req.UserId, int(req.PageIndex), int(req.PageSize))
	if err != nil {
		return nil, err
	}
	// 2. 转换为 Response Item
	var historyList []*svc_content.ReadHistory
	for _, h := range histories {
		// 安全处理：防止书或章节被硬删除导致的空指针 panic
		book := &svc_content.BookInfo{}
		book.BookName = "书籍已下架"
		book.CoverUri = "book_cover/taken_off.jpg"
		if h.Book.BookID != 0 {
			book.BookId = h.Book.BookID
			book.BookName = h.Book.BookName
			book.CoverUri = h.Book.CoverURI
		}
		volume := &svc_content.VolumeVO{}
		volume.Title = "卷已经下架"
		volume.OrderNum = -1
		if h.Volume.ID != 0 {
			volume.Id = h.Volume.ID
			volume.Title = h.Volume.Title
			volume.OrderNum = h.Volume.OrderNum
		}
		chapter := &svc_content.ChapterVO{}
		chapter.Title = "章节已删除"
		chapter.OrderNum = -1
		if h.Chapter.ID != 0 {
			chapter.Id = h.Chapter.ID
			chapter.OrderNum = h.Chapter.OrderNum
			chapter.Title = h.Chapter.Title
		}
		historyList = append(historyList, &svc_content.ReadHistory{
			Id:       h.ID,
			Book:     book,
			Volume:   volume,
			Chapter:  chapter,
			UpdateAt: h.UpdatedAt.UnixMilli(),
			Progress: int32(h.Progress),
		})
	}
	resp := &svc_content.GetHistoryListResponse{
		Total:          total,
		HistoryRecords: historyList,
	}
	return resp, err
}

func (s *service) UpdateHistoryProgress(ctx context.Context, userId, bookId, volumeId, chapterId int64) error {
	volumeId, err := s.dal.GetVolumeIdByChapterId(ctx, chapterId)
	if err != nil {
		return fmt.Errorf("VolumeId获取失败: %v", err)
	}
	lastOrder, err := s.dal.GetChapterLastOrder(ctx, volumeId)
	if err != nil {
		return err
	}
	chapter, err := s.dal.GetChapterByChapterId(ctx, chapterId)
	if err != nil {
		return err
	}
	klog.CtxInfof(ctx, "nowOrder:%v , lastOrder: %v, chapterId:%v", chapter.OrderNum, lastOrder, chapterId)
	progress := int(chapter.OrderNum / lastOrder * 100)
	err = s.dal.UpdateHistoryProgress(ctx, userId, chapter.BookID, volumeId, chapterId, progress)
	return err
}
