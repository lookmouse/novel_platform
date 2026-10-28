package main

import (
	"context"
	svc_content "novel_platform/svc_content/kitex_gen/svc_content"
	"novel_platform/svc_content/model"
	"novel_platform/svc_content/service"
	"time"
)

// ContentServiceImpl implements the last service interface defined in the IDL.
type ContentServiceImpl struct {
	service service.Service
}

// GetTargetBooks implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) GetTargetBooks(ctx context.Context, req *svc_content.GetTargetBooksRequest) (resp *svc_content.GetTargetBooksResponse, err error) {
	resp, err = s.service.GetTargetBooks(ctx, req, req.ShowAll)
	return
}

// MGetBooksById implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) MGetBooksById(ctx context.Context, req *svc_content.MGetBooksByIdRequest) (resp *svc_content.MGetBooksByIdResponse, err error) {
	resp, err = s.service.MGetBooksById(ctx, req, req.ShowAll)
	return
}

// GetChapterContent implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) GetChapterContent(ctx context.Context, chapterId int64) (resp *svc_content.ChapterInfo, err error) {
	resp, err = s.service.GetChapterInfo(ctx, chapterId)
	return
}

// GetAuthorBooks implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) GetAuthorBooks(ctx context.Context, req *svc_content.GetAuthorBooksRequest) (resp *svc_content.GetAuthorBooksResponse, err error) {
	resp, err = s.service.GetAuthorBooks(ctx, req)
	return
}

// CreateNewBook implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) CreateNewBook(ctx context.Context, req *svc_content.CreateNewBookRequest) (resp *svc_content.CreateNewBookResponse, err error) {
	resp, err = s.service.CreateNewBook(ctx, req)
	return
}

// UpdateBookInfoDesc implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) UpdateBookInfoDesc(ctx context.Context, req *svc_content.UpdateBookDescRequest) (resp *svc_content.BaseResponse, err error) {
	resp, err = s.service.UpdateBookDesc(ctx, req)
	return
}

// CreateVolume implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) CreateVolume(ctx context.Context, req *svc_content.CreateVolumeRequest) (resp *svc_content.BaseResponse, err error) {
	err = s.service.CreateVolume(ctx, req)
	return
}

// CreateChapter implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) CreateChapter(ctx context.Context, req *svc_content.CreateChapterRequest) (resp *svc_content.BaseResponse, err error) {
	err = s.service.CreateChapter(ctx, req)
	return
}

// GetHistoryList implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) GetHistoryList(ctx context.Context, req *svc_content.GetHistoryListRequest) (resp *svc_content.GetHistoryListResponse, err error) {
	resp, err = s.service.GetHistoryList(ctx, req)
	return
}

// UpdateHistoryProgress implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) UpdateHistoryProgress(ctx context.Context, req *svc_content.UpdateHistoryProgressRequest) (resp *svc_content.BaseResponse, err error) {
	err = s.service.UpdateHistoryProgress(ctx, req.UserId, req.BookId, req.VolumeId, req.ChapterId)
	return
}

// SearchBooks implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) SearchBooks(ctx context.Context, keyword string) (resp *svc_content.SearchBooksResponse, err error) {
	resp = &svc_content.SearchBooksResponse{}
	books, err := s.service.SearchBooks(ctx, keyword)
	if err != nil {
		return nil, err
	}
	bookInfos := make([]*svc_content.BookInfo, 0)
	for _, book := range books {
		bookInfo := &svc_content.BookInfo{
			BookId:     book.BookID,
			BookName:   book.BookName,
			AuthorName: book.AuthorName,
			AuthorId:   book.AuthorID,
			CoverUri:   book.CoverURI,
			CategoryId: book.CategoryID,
		}
		bookInfos = append(bookInfos, bookInfo)
	}
	resp.List = bookInfos
	return
}

// ModifyBookMeta implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) ModifyBookMeta(ctx context.Context, req *svc_content.ModifyBookMetaRequest) (resp *svc_content.BaseResponse, err error) {
	bookMeta := req.GetBookMeta()
	newBook := model.Book{
		BookID:      bookMeta.BookId,
		BookName:    bookMeta.BookName,
		AuthorID:    bookMeta.AuthorId,
		AuthorName:  bookMeta.AuthorName,
		CoverURI:    bookMeta.CoverUri,
		Description: bookMeta.Description,
		CategoryID:  bookMeta.CategoryId,
		Status:      bookMeta.Status,
		Heat:        bookMeta.Heat,
		Tags:        bookMeta.Tags,
		UpdatedAt:   time.Now(),
	}
	err = s.service.ModifyBookMeta(ctx, newBook)
	return resp, err
}

// UpdateBookMeta implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) UpdateBookMeta(ctx context.Context, req *svc_content.UpdateBookMetaRequest) (resp *svc_content.BaseResponse, err error) {
	resp, err = s.service.UpdateBookMeta(ctx, req)
	return
}

// UpdateVolume implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) UpdateVolume(ctx context.Context, req *svc_content.UpdateVolumeRequest) (resp *svc_content.BaseResponse, err error) {
	resp, err = s.service.UpdateVolume(ctx, req)
	return
}

// UpdateChapter implements the ContentServiceImpl interface.
func (s *ContentServiceImpl) UpdateChapter(ctx context.Context, req *svc_content.UpdateChapterRequest) (resp *svc_content.BaseResponse, err error) {
	resp, err = s.service.UpdateChapter(ctx, req)
	return
}
