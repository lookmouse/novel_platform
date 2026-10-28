package dal

import (
	"context"
	"novel_platform/svc_content/model"

	"github.com/cloudwego/kitex/tool/internal_pkg/log"
	"gorm.io/gorm"
)

type DAL interface {
	GetTargetBooks(ctx context.Context, listType int8, limit int8, showAll bool) ([]*model.Book, error)
	MGetBooksById(ctx context.Context, bookIds []int64, showAll bool) ([]*model.Book, error)
	GetVolumesByBookId(ctx context.Context, bookId int64, showAll bool) ([]*model.Volume, error)
	GetChaptersByVolumeId(ctx context.Context, volumeId int64, showAll bool) ([]*model.Chapter, error)
	GetChapterByChapterId(ctx context.Context, chapterId int64) (*model.Chapter, error)
	GetPreOrNextChapterIdByChapterId(ctx context.Context, chapterId int64, category int64) (int64, error)
	GetAuthorBooks(ctx context.Context, userId, pageIndex, pageSize int64) ([]*model.Book, int64, error)
	CreateNewBook(ctx context.Context, book *model.Book) (int64, error)
	GetBookById(ctx context.Context, bookId int64) (*model.Book, error)
	UpdateBookDesc(ctx context.Context, bookId int64, desc string) error
	UpdateBookPublicFields(ctx context.Context, bookId int64, updates map[string]interface{}) error
	CreateNewVolume(ctx context.Context, volume *model.Volume) (*model.Volume, error)
	GetVolumeLastOrder(ctx context.Context, bookId int64) (int64, error)
	GetChapterLastOrder(ctx context.Context, volumeId int64) (int64, error)
	CreateNewChapter(ctx context.Context, chapter *model.Chapter) error
	GetUserHistoryList(ctx context.Context, userId int64, pageIndex, pageSize int) ([]*model.ReadHistory, int64, error)
	UpdateHistoryProgress(ctx context.Context, userId, bookId, volumeId, chapterId int64, progress int) error
	SearchBooks(ctx context.Context, keyword string) (list []*model.Book, err error)
	DeleteBookById(ctx context.Context, bookId int64) error
	ModifyBookMeta(ctx context.Context, book *model.Book) error
	DeleteChapterById(ctx context.Context, chapterId int64) error
	//卷
	DeleteVolumeById(ctx context.Context, volumeId int64) error
	GetVolumeById(ctx context.Context, volumeId int64) (*model.Volume, error)
	ModifyVolumeMeta(ctx context.Context, volume *model.Volume) error
	GetVolumeIdByChapterId(ctx context.Context, chapterId int64) (int64, error)
	UpdateVolumeTitle(ctx context.Context, volumeId int64, title string) error
	//章节
	ModifyChapterMeta(ctx context.Context, chapter *model.Chapter) error
	UpdateChapterPublicFields(ctx context.Context, chapterId int64, updates map[string]interface{}) error
}
type dal struct {
	db *gorm.DB
}

func Init(db *gorm.DB) DAL {
	err := db.AutoMigrate(
		&model.Book{},
		&model.Volume{},
		&model.Chapter{},
		&model.ReadHistory{},
	)
	if err != nil {
		log.Errorf("初始化数据库表失败: %v", err)
		panic(err)
	}
	return &dal{db: db}
}
