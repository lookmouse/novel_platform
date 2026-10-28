package dal

import (
	"context"
	"novel_platform/svc_content/model"
)

const (
	HotBooks = 1 //热度最高的书
	NewBooks = 2 //最近更新的书
)

func (d dal) GetTargetBooks(ctx context.Context, listType int8, limit int8, showAll bool) ([]*model.Book, error) {
	var books []*model.Book
	query := d.db.WithContext(ctx).Limit(int(limit))
	if listType == HotBooks {
		// 热门：按热度倒序
		query = query.Order("heat desc")
	} else if listType == NewBooks {
		// 新书：按更新时间倒序
		query = query.Order("updated_at desc")
	}

	err := query.Find(&books).Error
	if showAll == false { // 不显示未通过审核的书籍
		var filteredBooks []*model.Book
		for _, book := range books {
			if book.Status == 1 {
				filteredBooks = append(filteredBooks, book)
			}
		}
		return filteredBooks, err
	}

	return books, err
}

func (d dal) MGetBooksById(ctx context.Context, bookIds []int64, showAll bool) ([]*model.Book, error) {
	var books []*model.Book
	query := d.db.WithContext(ctx)
	err := query.Where("book_id IN (?)", bookIds).Find(&books).Error

	if showAll == false { // 不显示未通过审核的书籍
		var filteredBooks []*model.Book
		for _, book := range books {
			if book.Status == 1 {
				filteredBooks = append(filteredBooks, book)
			}
		}
		return filteredBooks, err
	}

	return books, err
}

func (d dal) GetAuthorBooks(ctx context.Context, authorId, pageIndex, pageSize int64) ([]*model.Book, int64, error) {
	var books []*model.Book
	var total int64

	// 1. 初始化查询链
	// 注意：这里建议用 author_id，因为这是 books 表，存的是作者ID
	query := d.db.WithContext(ctx).Model(&model.Book{}).Where("author_id = ?", authorId)

	// 2. 先查总数 (Count 必须在 Offset/Limit 之前)
	// 这一步是为了告诉前端“一共有多少条书”，方便前端生成页码条
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// 3. 计算偏移量
	// 公式：(当前页码 - 1) * 每页数量
	// 例如：第1页跳过0条，第2页跳过10条
	if pageIndex < 1 {
		pageIndex = 1
	}
	offset := (pageIndex - 1) * pageSize

	// 4. 执行分页查询
	// Limit: 取多少条
	// Offset: 跳过多少条
	err := query.Limit(int(pageSize)).Offset(int(offset)).Find(&books).Error

	return books, total, err
}
func (d dal) CreateNewBook(ctx context.Context, book *model.Book) (int64, error) {
	query := d.db.WithContext(ctx)
	err := query.Create(book).Error
	if err != nil {
		return 0, err
	}
	return book.BookID, err
}

func (d dal) GetBookById(ctx context.Context, bookId int64) (*model.Book, error) {
	var book model.Book
	err := d.db.WithContext(ctx).Where("book_id = ?", bookId).First(&book).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}
func (d dal) UpdateBookDesc(ctx context.Context, bookId int64, desc string) error {
	query := d.db.WithContext(ctx)
	err := query.Table("books").Where("book_id = ?", bookId).Update("description", desc).Error
	if err != nil {
		return err
	}
	return nil
}

func (d dal) SearchBooks(ctx context.Context, keyword string) (books []*model.Book, err error) {
	keyword = "%" + keyword + "%"
	query := d.db.WithContext(ctx)
	// err = query.Where("book_name like ?", keyword).Or("author_name like ?", keyword).Find(&books).Error
	err = query.Where("status = ? AND (book_name like ? OR author_name like ?)", 1, keyword, keyword).Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, nil
}

func (d dal) DeleteBookById(ctx context.Context, bookId int64) error {
	query := d.db.WithContext(ctx)
	err := query.Delete(&model.Book{}, "book_id=?", bookId).Error
	if err != nil {
		return err
	}
	return nil
}

func (d dal) ModifyBookMeta(ctx context.Context, book *model.Book) error {
	err := d.db.WithContext(ctx).Where("book_id = ?", book.BookID).Updates(book).Error
	return err
}

func (d dal) UpdateBookPublicFields(ctx context.Context, bookId int64, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	return d.db.WithContext(ctx).Table("books").Where("book_id = ?", bookId).Updates(updates).Error
}
