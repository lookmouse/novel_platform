package service

import (
	"context"
	"encoding/json"
	"fmt"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"novel_platform/svc_content/model"
	"novel_platform/svc_content/mq/producer"
	"strconv"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/google/uuid"
)

func (s *service) GetTargetBooks(ctx context.Context, req *svc_content.GetTargetBooksRequest, showAll bool) (resp *svc_content.GetTargetBooksResponse, err error) {
	// 调用 DAL 获取数据 (比如获取 Top 10)
	dbBooks, err := s.dal.GetTargetBooks(ctx, int8(req.Type), int8(req.Limit), showAll)
	if err != nil {
		return nil, err
	}
	var bookInfos []*svc_content.BookInfo
	for _, dbBook := range dbBooks {
		bookInfo := &svc_content.BookInfo{
			BookId:      dbBook.BookID,
			BookName:    dbBook.BookName,
			AuthorName:  dbBook.AuthorName,
			AuthorId:    dbBook.AuthorID,
			CoverUri:    dbBook.CoverURI,
			Description: dbBook.Description,
			CategoryId:  dbBook.CategoryID,
			Status:      dbBook.Status,
			Heat:        dbBook.Heat,
			Tags:        dbBook.Tags,
			CreatedAt:   dbBook.CreatedAt.UnixMilli(),
			UpdatedAt:   dbBook.UpdatedAt.UnixMilli(),
		}
		// if bookInfo.Status == 2 {
		bookInfos = append(bookInfos, bookInfo)
		// }
	}
	resp = &svc_content.GetTargetBooksResponse{
		Books: bookInfos,
	}
	return
}
func (s *service) MGetBooksById(ctx context.Context, req *svc_content.MGetBooksByIdRequest, showAll bool) (resp *svc_content.MGetBooksByIdResponse, err error) {
	books, err := s.dal.MGetBooksById(ctx, req.BookIds, showAll)
	if err != nil {
		return nil, err
	}
	bookInfoMap := make(map[int64]*svc_content.BookInfo)
	resp = &svc_content.MGetBooksByIdResponse{}
	for _, book := range books {
		bookId := book.BookID
		volumes, err := s.dal.GetVolumesByBookId(ctx, bookId, showAll)
		if err != nil {
			return nil, err
		}
		var volumeInfos []*svc_content.VolumeVO
		for _, volume := range volumes {
			volumeInfo := &svc_content.VolumeVO{
				Id:       volume.ID,
				Title:    volume.Title,
				OrderNum: volume.OrderNum,
				Status:   volume.Status,
			}
			var chapterInfos []*svc_content.ChapterVO
			chapters, err := s.dal.GetChaptersByVolumeId(ctx, volume.ID, showAll)
			if err != nil {
				return nil, err
			}
			for _, chapter := range chapters {
				chapterInfo := &svc_content.ChapterVO{
					Id:             chapter.ID,
					Title:          chapter.Title,
					WordCount:      chapter.WordCount,
					OrderNum:       chapter.OrderNum,
					MongoContentId: chapter.MongoContentID,
					Status:         chapter.Status,
				}
				chapterInfos = append(chapterInfos, chapterInfo)
			}
			volumeInfo.Chapters = chapterInfos
			volumeInfos = append(volumeInfos, volumeInfo)
		}
		bookInfoMap[bookId] = &svc_content.BookInfo{
			BookId:      bookId,
			BookName:    book.BookName,
			AuthorName:  book.AuthorName,
			AuthorId:    book.AuthorID,
			CoverUri:    book.CoverURI,
			Description: book.Description,
			CategoryId:  book.CategoryID,
			Status:      book.Status,
			Heat:        book.Heat,
			Tags:        book.Tags,
			CreatedAt:   book.CreatedAt.UnixMilli(),
			UpdatedAt:   book.UpdatedAt.UnixMilli(),
			Volumes:     volumeInfos,
		}
	}
	resp.BookInfoMap = bookInfoMap
	return resp, nil
}
func (s *service) GetAuthorBooks(ctx context.Context, req *svc_content.GetAuthorBooksRequest) (*svc_content.GetAuthorBooksResponse, error) {
	books, total, err := s.dal.GetAuthorBooks(ctx, req.GetUserId(), req.GetPageIndex(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	var bookInfos []*svc_content.BookInfo
	for _, book := range books {
		bookInfo := &svc_content.BookInfo{
			BookId:      book.BookID,
			BookName:    book.BookName,
			AuthorName:  book.AuthorName,
			AuthorId:    book.AuthorID,
			CoverUri:    book.CoverURI,
			Description: book.Description,
			CategoryId:  book.CategoryID,
			Status:      book.Status,
			Heat:        book.Heat,
			Tags:        book.Tags,
			CreatedAt:   book.CreatedAt.UnixMilli(),
			UpdatedAt:   book.UpdatedAt.UnixMilli(),
		}
		bookInfos = append(bookInfos, bookInfo)
	}
	resp := &svc_content.GetAuthorBooksResponse{
		Books: bookInfos,
		Total: total,
	}
	return resp, nil
}

func (s *service) CreateNewBook(ctx context.Context, req *svc_content.CreateNewBookRequest) (*svc_content.CreateNewBookResponse, error) {
	book := &model.Book{
		BookName:    req.BookName,
		CategoryID:  req.CategoryId,
		Description: req.Description,
		AuthorName:  req.AuthorName,
		CoverURI:    req.CoverUri,
	}
	authorID, _ := strconv.ParseInt(req.AuthorId, 10, 64)
	book.AuthorID = authorID
	bookId, err := s.dal.CreateNewBook(ctx, book)
	resp := &svc_content.CreateNewBookResponse{
		Base: &svc_content.BaseResponse{},
	}
	if err != nil {
		resp.Base.Code = consts.StatusInternalServerError
		return resp, err
	}
	//序列化
	newContentSnap := &model.BookSnapshot{
		BookName: book.BookName,
		CoverURI: book.CoverURI,
		Category: book.CategoryID,
		Intro:    book.Description,
	}
	newContentBytes, _ := json.Marshal(newContentSnap)
	// 如果发 MQ 失败，需要回滚数据库
	auditMsg := &model.AuditMessage{
		TaskID:     uuid.New().String(),
		ResourceID: bookId,
		TaskType:   1,
		UserID:     authorID,
		NewContent: string(newContentBytes),
	}
	if err := producer.SendAuditTask(ctx, auditMsg); err != nil {
		klog.Errorf("MQ 发送失败，开始回滚数据库 BookID=%d, Err=%v", bookId, err)
		//开始删除刚刚创建的书本
		delErr := s.dal.DeleteBookById(ctx, bookId)
		if err != nil {
			//严重事故，产生了一条"脏数据"
			klog.Errorf("CRITICAL: 数据库回滚失败！请手动清理脏数据！BookID=%d, Err=%v", bookId, delErr)
		}
		resp.Base.Code = consts.StatusInternalServerError
		return resp, err
	}
	resp.Base.Code = 0
	resp.Base.Message = "书本创建成功"
	resp.BookId = bookId
	return resp, nil
}

func (s *service) UpdateBookDesc(ctx context.Context, req *svc_content.UpdateBookDescRequest) (*svc_content.BaseResponse, error) {
	book, err := s.dal.GetBookById(ctx, req.GetBookId())
	if err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	preSnapshot := &model.BookSnapshot{
		BookName: book.BookName,
		CoverURI: book.CoverURI,
		Category: book.CategoryID,
		Intro:    book.Description,
	}
	if req.GetDescription() == book.Description {
		return &svc_content.BaseResponse{Code: 0, Message: "no change"}, nil
	}
	newSnapshot := &model.BookSnapshot{
		BookName: book.BookName,
		CoverURI: book.CoverURI,
		Category: book.CategoryID,
		Intro:    req.GetDescription(),
	}
	preContentBytes, _ := json.Marshal(preSnapshot)
	newContentBytes, _ := json.Marshal(newSnapshot)
	auditMsg := &model.AuditMessage{
		TaskID:     uuid.New().String(),
		ResourceID: book.BookID,
		TaskType:   4,
		UserID:     req.GetAuthorId(),
		PreContent: string(preContentBytes),
		NewContent: string(newContentBytes),
	}
	if err := producer.SendAuditTask(ctx, auditMsg); err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	return &svc_content.BaseResponse{Code: 0, Message: "submit success"}, nil
}
func (s *service) SearchBooks(ctx context.Context, keyword string) (list []*model.Book, err error) {
	list, err = s.dal.SearchBooks(ctx, keyword)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *service) ModifyBookMeta(ctx context.Context, newBookMeta model.Book) error {
	oldBooks, err := s.dal.MGetBooksById(ctx, []int64{newBookMeta.BookID}, true)
	klog.CtxInfof(ctx, "oldBooks: %v", &oldBooks)
	klog.CtxInfof(ctx, "newBooks: %v", newBookMeta)
	if err != nil {
		return fmt.Errorf("获取书本原有信息失败，bookId:%d,err:%v", newBookMeta.BookID, err)
	}
	oldBook := oldBooks[0]
	if newBookMeta.BookName != oldBook.BookName && len(newBookMeta.BookName) > 0 {
		oldBook.BookName = newBookMeta.BookName
	}
	if len(newBookMeta.AuthorName) > 0 && newBookMeta.AuthorName != oldBook.AuthorName {
		oldBook.AuthorName = newBookMeta.AuthorName
	}
	if len(newBookMeta.CoverURI) > 0 && newBookMeta.CoverURI != oldBook.CoverURI {
		oldBook.CoverURI = newBookMeta.CoverURI
	}
	if len(newBookMeta.Description) > 0 && newBookMeta.Description != oldBook.Description {
		oldBook.Description = newBookMeta.Description
	}
	if newBookMeta.CategoryID > 0 && newBookMeta.CategoryID != oldBook.CategoryID {
		oldBook.CategoryID = newBookMeta.CategoryID
	}
	if newBookMeta.Status != oldBook.Status {
		oldBook.Status = newBookMeta.Status
		klog.CtxInfof(ctx, "newBookMeta.Status:%v", newBookMeta.Status)
	}
	err = s.dal.ModifyBookMeta(ctx, oldBook)
	if err != nil {
		return fmt.Errorf("修改书籍信息失败！bookId:%d,err:%v", newBookMeta.BookID, err)
	}
	return nil
}

func (s *service) UpdateBookMeta(ctx context.Context, req *svc_content.UpdateBookMetaRequest) (*svc_content.BaseResponse, error) {
	book, err := s.dal.GetBookById(ctx, req.GetBookId())
	if err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	nextBookName := book.BookName
	if req.GetBookName() != "" {
		nextBookName = req.GetBookName()
	}
	nextCover := book.CoverURI
	if req.GetCoverUri() != "" {
		nextCover = req.GetCoverUri()
	}
	nextCategory := book.CategoryID
	if req.GetCategoryId() > 0 {
		nextCategory = req.GetCategoryId()
	}
	nextDesc := book.Description
	if req.GetDescription() != "" {
		nextDesc = req.GetDescription()
	}
	if nextBookName == book.BookName && nextCover == book.CoverURI && nextCategory == book.CategoryID && nextDesc == book.Description {
		return &svc_content.BaseResponse{Code: 0, Message: "no change"}, nil
	}
	preSnapshot := &model.BookSnapshot{
		BookName: book.BookName,
		CoverURI: book.CoverURI,
		Category: book.CategoryID,
		Intro:    book.Description,
	}
	newSnapshot := &model.BookSnapshot{
		BookName: nextBookName,
		CoverURI: nextCover,
		Category: nextCategory,
		Intro:    nextDesc,
	}
	preContentBytes, _ := json.Marshal(preSnapshot)
	newContentBytes, _ := json.Marshal(newSnapshot)
	auditMsg := &model.AuditMessage{
		TaskID:     uuid.New().String(),
		ResourceID: book.BookID,
		TaskType:   4,
		UserID:     req.GetAuthorId(),
		PreContent: string(preContentBytes),
		NewContent: string(newContentBytes),
	}
	if err := producer.SendAuditTask(ctx, auditMsg); err != nil {
		return &svc_content.BaseResponse{Code: consts.StatusInternalServerError}, err
	}
	return &svc_content.BaseResponse{Code: 0, Message: "submit success"}, nil
}
