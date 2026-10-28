package service

import (
	"context"
	"novel_platform/svc_content/dal"
	"novel_platform/svc_content/kitex_gen/svc_content"
	"novel_platform/svc_content/model"
)

type service struct {
	dal      dal.DAL
	mongoDal dal.MongoDal
	// 将策略表放在 Service 实例内部
	auditStrategies map[int8]AuditResultStrategy
}

type Service interface {
	GetTargetBooks(ctx context.Context, req *svc_content.GetTargetBooksRequest, showAll bool) (resp *svc_content.GetTargetBooksResponse, err error)
	MGetBooksById(ctx context.Context, req *svc_content.MGetBooksByIdRequest, showAll bool) (resp *svc_content.MGetBooksByIdResponse, err error)
	GetChapterInfo(ctx context.Context, id int64) (resp *svc_content.ChapterInfo, err error)
	GetAuthorBooks(ctx context.Context, req *svc_content.GetAuthorBooksRequest) (resp *svc_content.GetAuthorBooksResponse, err error)
	CreateNewBook(ctx context.Context, req *svc_content.CreateNewBookRequest) (*svc_content.CreateNewBookResponse, error)
	UpdateBookDesc(ctx context.Context, req *svc_content.UpdateBookDescRequest) (*svc_content.BaseResponse, error)
	UpdateBookMeta(ctx context.Context, req *svc_content.UpdateBookMetaRequest) (*svc_content.BaseResponse, error)
	CreateVolume(ctx context.Context, req *svc_content.CreateVolumeRequest) error
	UpdateVolume(ctx context.Context, req *svc_content.UpdateVolumeRequest) (*svc_content.BaseResponse, error)
	CreateChapter(ctx context.Context, req *svc_content.CreateChapterRequest) error
	UpdateChapter(ctx context.Context, req *svc_content.UpdateChapterRequest) (*svc_content.BaseResponse, error)
	GetHistoryList(ctx context.Context, req *svc_content.GetHistoryListRequest) (resp *svc_content.GetHistoryListResponse, err error)
	UpdateHistoryProgress(ctx context.Context, userId, bookId, volumeId, chapterId int64) error
	SearchBooks(ctx context.Context, keyword string) (list []*model.Book, err error)
	ModifyBookMeta(ctx context.Context, newBookMeta model.Book) error
	//审核结果处理
	HandleAuditResult(ctx context.Context, result *model.AuditResult) error
	//卷
	ModifyVolumeMeta(ctx context.Context, newVolume model.Volume) error
}

func Init(d dal.DAL, m dal.MongoDal) Service {
	return &service{
		dal:      d,
		mongoDal: m,
		auditStrategies: map[int8]AuditResultStrategy{
			1:  &NewBookStrategy{dal: d},
			11: &NewVolumeStrategy{dal: d},
			21: &NewChapterStrategy{dal: d},
			4:  &UpdateBookStrategy{dal: d},
			14: &UpdateVolumeStrategy{dal: d},
			24: &UpdateChapterStrategy{dal: d, mongoDal: m},
		},
	}
}
