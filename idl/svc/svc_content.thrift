namespace go svc_content
include "../common/base.thrift"
struct ChapterVO{
    1:i64 id
    2:string title
    3:i64 word_count
    4:i64 order_num
    5:string mongo_content_id
    6:i32 status
}
struct VolumeVO{
    1:i64 id
    2:string title
    3:i64 order_num
    4:list<ChapterVO> chapters
    5:i32 status
}
struct BookInfo {
    1: i64 book_id
    2: string book_name
    3: string author_name
    4: i64 author_id
    5: string cover_uri
    6: string description
    7: i32 category_id
    8: i32 status
    9: i64 heat
    10:list<string> tags
    11:i64 created_at
    12:i64 updated_at
    13:list<VolumeVO> volumes
}

struct GetTargetBooksRequest {
    1: i8 type // 1: 热门(按heat倒序), 2: 新书(按updated_at倒序)
    2: i8 limit // 获取数量 (比如取前10名)
    3: bool showAll
    255: optional base.Base base
}

struct GetTargetBooksResponse {
    1: list<BookInfo> books
    255: optional base.Base base
}

struct MGetBooksByIdRequest{
    1:list<i64> bookIds
    2:bool showAll
    255: optional base.Base base
}
struct MGetBooksByIdResponse{
    1:map<i64,BookInfo> book_info_map
    255: optional base.Base base
}
struct ChapterInfo{
    1:i64 id
    2:i64 book_id
    3:i64 volume_id
    4:string title
    5:i64 word_count
    6:i64 order_num
    7:i32 status
    8:string Mongo_content_id
    9:i64 created_at
    10:i64 updated_at
    11:string content
    12:i64 pre_chapter_id
    13:i64 nex_chapter_id
}
struct GetAuthorBooksRequest{
    1:i64 user_id
    2:i64 page_index
    3:i64 page_size
}
struct GetAuthorBooksResponse{
    1:list<BookInfo> books
    2:i64 total
}
struct CreateNewBookResponse{
    1:i64 book_id;
    2:BaseResponse base;
}
struct CreateNewBookRequest{
    1:string book_name
    2:i32 category_id
    3:string description
    4:string author_name
    5:string author_id
    6:string cover_uri
}
struct UpdateBookDescRequest{
    1:i64 book_id
    2:string description
    3:i64 author_id
}
struct UpdateBookResponse{
    1:i64 book_id
    2:BaseResponse base;
}
struct BaseResponse{
    1:i32 code,
    2:string message,
}
struct CreateVolumeRequest{
    1:string title
    2:string book_id
    3:i64 author_id
}

struct CreateChapterRequest {
    1:string book_id
    2:string volume_id
    3:string title
    4:string content
    5:i64 word_count
    6:i64 author_id
}
struct ReadHistory{
    1:i64 id
	2:i32 progress
	3:i64 update_at
	4:BookInfo book
	5:VolumeVO volume
	6:ChapterVO chapter
}
struct GetHistoryListResponse{
    1:i64 total
    2:list<ReadHistory> history_records
}
struct GetHistoryListRequest{
    1:i64 user_id
    2:i32 page_index
    3:i32 page_size
}
struct UpdateHistoryProgressRequest{
    1:i64 user_id
    2:i64 book_id
    3:i64 volume_id
    4:i64 chapter_id
}
struct SearchBooksResponse{
    1:list<BookInfo> list
}
struct BookMeta{
    1: i64 book_id
    2: string book_name
    3: string author_name
    4: i64 author_id
    5: string cover_uri
    6: string description
    7: i32 category_id
    8: i32 status
    9: i64 heat
    10:list<string> tags
    11:i64 updated_at
}
struct ModifyBookMetaRequest{
    1:BookMeta book_meta
}

struct UpdateBookMetaRequest{
    1:i64 book_id
    2:i64 author_id
    3:string book_name
    4:string cover_uri
    5:i32 category_id
    6:string description
}

struct UpdateVolumeRequest{
    1:i64 volume_id
    2:i64 author_id
    3:string title
}

struct UpdateChapterRequest{
    1:i64 chapter_id
    2:i64 author_id
    3:string title
    4:string content
    5:i64 word_count
}
service ContentService {
    // 书本
    GetTargetBooksResponse GetTargetBooks(1: GetTargetBooksRequest req)
    MGetBooksByIdResponse MGetBooksById(1:MGetBooksByIdRequest req)
    GetAuthorBooksResponse GetAuthorBooks(1:GetAuthorBooksRequest req)
    CreateNewBookResponse CreateNewBook(1:CreateNewBookRequest req)
    SearchBooksResponse SearchBooks(1:string keyword)
    BaseResponse UpdateBookInfoDesc(1:UpdateBookDescRequest req)
    BaseResponse ModifyBookMeta(1:ModifyBookMetaRequest req)
    BaseResponse UpdateBookMeta(1:UpdateBookMetaRequest req)

    //卷
    BaseResponse CreateVolume(1:CreateVolumeRequest req)
    BaseResponse UpdateVolume(1:UpdateVolumeRequest req)

    //章节
    ChapterInfo GetChapterContent(1:i64 chapterId)
    BaseResponse CreateChapter(1:CreateChapterRequest req)
    BaseResponse UpdateChapter(1:UpdateChapterRequest req)

    //阅读历史
    GetHistoryListResponse GetHistoryList(1:GetHistoryListRequest req)
    BaseResponse UpdateHistoryProgress(1:UpdateHistoryProgressRequest req)

}
