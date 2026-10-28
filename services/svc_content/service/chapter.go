package service

import (
	"context"
	"novel_platform/svc_content/dal"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"novel_platform/svc_content/model"
	"novel_platform/svc_content/mq/producer"
	"strconv"
	"time"

	"github.com/cloudwego/hertz/pkg/common/json"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"github.com/google/uuid"
)

func (s *service) GetChapterInfo(ctx context.Context, id int64) (resp *svc_content.ChapterInfo, err error) {
	chapter, err := s.dal.GetChapterByChapterId(ctx, id)
	if err != nil {
		return nil, err
	}
	// 新增：如果章节不存在，直接返回 nil, nil，让上层处理 404
	if chapter == nil {
		return nil, nil
	}
	resp = &svc_content.ChapterInfo{
		Id:             chapter.ID,
		BookId:         chapter.BookID,
		VolumeId:       chapter.VolumeID,
		Title:          chapter.Title,
		WordCount:      chapter.WordCount,
		OrderNum:       chapter.OrderNum,
		Status:         chapter.Status,
		MongoContentId: chapter.MongoContentID,
		CreatedAt:      chapter.CreatedAt.UnixMilli(),
		UpdatedAt:      chapter.UpdatedAt.UnixMilli(),
	}
	content, err := s.mongoDal.GetChapterContent(ctx, chapter.MongoContentID)
	if err != nil {
		return nil, err
	}
	resp.Content = content

	// 处理上一章/下一章 (允许失败，不阻塞主流程)
	preChapterId, err := s.dal.GetPreOrNextChapterIdByChapterId(ctx, id, dal.PreChapter)
	if err == nil {
		resp.PreChapterId = preChapterId
	}
	nextChapterId, err := s.dal.GetPreOrNextChapterIdByChapterId(ctx, id, dal.NextChapter)
	if err == nil {
		resp.NexChapterId = nextChapterId
	}

	return resp, nil
}

func (s *service) CreateChapter(ctx context.Context, req *svc_content.CreateChapterRequest) error {
	bookId, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		log.Error(err.Error())
		return err
	}
	volumeId, err := strconv.ParseInt(req.VolumeId, 10, 64)
	if err != nil {
		log.Error(err.Error())
		return err
	}
	mongoContentId, err := s.mongoDal.CreateChapter(ctx, req.GetContent())
	if err != nil {
		log.Error(err.Error())
		return err
	}
	lastOrder, err := s.dal.GetChapterLastOrder(ctx, volumeId)
	if err != nil {
		log.Error("Get Chapter last order error: " + err.Error())
		return err
	}
	chapter := &model.Chapter{
		BookID:         bookId,
		Title:          req.GetTitle(),
		WordCount:      req.GetWordCount(),
		VolumeID:       volumeId,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		MongoContentID: mongoContentId,
		OrderNum:       lastOrder + 1,
	}
	err = s.dal.CreateNewChapter(ctx, chapter)
	if err != nil {
		log.Error(err.Error())
		return err
	}
	// 修复：MySQL 创建成功后，回写 MongoDB 的 chapter_id
	if err := s.mongoDal.BindChapterId(ctx, mongoContentId, chapter.ID); err != nil {
		klog.Errorf("MongoDB 绑定 ChapterId 失败 (不影响核心流程，但建议修复数据): chapter_id=%d, mongo_id=%s, err=%v", chapter.ID, mongoContentId, err)
	}

	chapterContent, err := s.mongoDal.GetChapterContent(ctx, chapter.MongoContentID)
	if err != nil {
		log.Error(err.Error())
		return err
	}
	//创建的内容序列化
	newContentSnap := &model.ChapterSnapshot{
		ChapterName:    chapter.Title,
		ChapterContent: chapterContent,
		WordCount:      chapter.WordCount,
	}
	newContentBytes, _ := json.Marshal(newContentSnap)
	auditMsg := &model.AuditMessage{
		TaskID:     uuid.New().String(),
		ResourceID: chapter.ID,
		TaskType:   21,
		UserID:     req.AuthorId,
		NewContent: string(newContentBytes),
	}
	if err := producer.SendAuditTask(ctx, auditMsg); err != nil {
		klog.Errorf("MQ发送失败，开始回滚数据库,volumeId: %v, err: %v", chapter.ID, err.Error())
		err = s.dal.DeleteChapterById(ctx, chapter.ID)
		if err != nil {
			klog.Errorf("CRITICAL: 数据库回滚失败，⚠️请手动处理脏数据！VolumeId: %d, Error: %v", chapter.ID, err.Error())
		}
		return err
	}
	return nil
}

func (s *service) UpdateChapter(ctx context.Context, req *svc_content.UpdateChapterRequest) (*svc_content.BaseResponse, error) {
	chapter, err := s.dal.GetChapterByChapterId(ctx, req.GetChapterId())
	if err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	oldContent, err := s.mongoDal.GetChapterContent(ctx, chapter.MongoContentID)
	if err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	nextTitle := chapter.Title
	if req.GetTitle() != "" {
		nextTitle = req.GetTitle()
	}
	nextContent := oldContent
	if req.GetContent() != "" {
		nextContent = req.GetContent()
	}
	nextWordCount := chapter.WordCount
	if req.GetWordCount() > 0 {
		nextWordCount = req.GetWordCount()
	}
	if nextTitle == chapter.Title && nextContent == oldContent && nextWordCount == chapter.WordCount {
		return &svc_content.BaseResponse{Code: 0, Message: "no change"}, nil
	}
	preSnapshot := &model.ChapterSnapshot{
		ChapterName:    chapter.Title,
		ChapterContent: oldContent,
		WordCount:      chapter.WordCount,
	}
	newSnapshot := &model.ChapterSnapshot{
		ChapterName:    nextTitle,
		ChapterContent: nextContent,
		WordCount:      nextWordCount,
	}
	preContentBytes, _ := json.Marshal(preSnapshot)
	newContentBytes, _ := json.Marshal(newSnapshot)
	auditMsg := &model.AuditMessage{
		TaskID:     uuid.New().String(),
		ResourceID: chapter.ID,
		TaskType:   24,
		UserID:     req.GetAuthorId(),
		PreContent: string(preContentBytes),
		NewContent: string(newContentBytes),
	}
	if err := producer.SendAuditTask(ctx, auditMsg); err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	return &svc_content.BaseResponse{Code: 0, Message: "submit success"}, nil
}
