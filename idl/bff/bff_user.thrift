namespace go bff_user
include "../common/base.thrift"
struct UserRegisterRequest{
    1:required string user_name
    2:required string email
    3:required string password
    4:required string type
    255:optional base.Base base
}
struct UserRegisterResponse {
    1: required string user_id        // 新用户的ID
    2: optional string access_token   // 用于立即登录的访问令牌
    3: optional string refresh_token  // 用于刷新令牌
    255: optional base.Base base     // 响应的base元数据
}
struct UserLoginRequest{
    1:required string email
    2:required string password
    255:optional base.Base base
}
struct UserLoginResponse{
    1:required string user_id
    2: optional string access_token   // 用于立即登录的访问令牌
    255: optional base.Base base
}
struct GetMainPageBooksResponse{
    1:list<MainPageBookInfo> book_infos
    255: optional base.Base base
}
struct MainPageBookInfo{
    1:required string author_name
    2:required string book_name
    3:required string cover_uri
    4:string heat
    5:string updated_time
    7:string book_id
}
struct BookInfo {
    1: i64 book_id
    2: string book_name
    3: string author_name
    4: i64 author_id
    5: string cover_uri
    6: string description
    7: string category
    8: i32 status
    9: i64 heat
    10:list<string> tags
    11:string created_at
    12:string updated_at
    13:list<VolumeVO> volumes
    14:bool is_favorite
}
struct GetBookInfoResponse {
    1: string id
    2: string title
    3: string author
    4: string cover_uri
    5: string description
    6: string category
    7: i64 heat
}
struct GetChapterContentResponse{
    1:string content
    2:string pre_chapter_id
    3:string next_chapter_id
    4:string title
    5:string book_id
    6:string volume_id
}
struct GetAuthorBooksRequest {
    // api.query 表示从 URL 参数中获取，例如 ?page=1&page_size=10
    1: i64 page_index=1 (api.query="page_index")           // 第几页，默认第1页
    2: i64 page_size=10 (api.query="page_size") // 每页多少条，默认10条
}
struct GetAuthorBooksResponse{
    1:list<BookInfo> books
    2:i64 total
}
struct CreateNewBookResponse{
    1:string book_id
    2:required BaseResponse base
}
struct CreateNewBookRequest{
    1:string book_name
    2:i32 category_id
    3:string description
}
struct ChapterVO{
    1:string id
    2:string title
    3:i64 word_count
    4:i64 order_num
    5:string mongo_content_id
    6:i32 status
}
struct VolumeVO{
    1:string id
    2:string title
    3:i64 orderNum
    4:list<ChapterVO> chapters
    5:i32 status
}

struct UpdateBookDescRequest{
    1:string book_id
    2:string description
}

struct UpdateBookMetaRequest{
    1:string book_id
    2:string book_name
    3:string cover_uri
    4:i32 category_id
    5:string description
}
struct BaseResponse{
    1:i32 code
    2:string message
    3:string data
}
struct UpdateUserInfoRequest{
    1:string new_name
    2:string new_password
}
struct CreateVolumeRequest{
    1:string title
    2:string book_id
}
struct CreateChapterRequest {
    1:string book_id
    2:string volume_id
    3:string title
    4:string content
    5:i64 word_count
}

struct UpdateVolumeRequest{
    1:string volume_id
    2:string title
}

struct UpdateChapterRequest{
    1:string chapter_id
    2:string title
    3:string content
    4:i64 word_count
}
struct GetHistoryListRequest{
    1:i32 page_index
    2:i32 page_size
}
struct UpdateHistoryProgressRequest{
    1:string book_id
    2:string volume_id
    3:string chapter_id
}
struct ReadHistory{
    1:string id
    2:i32 progress
    3:string update_at
    4:string book_id
    5:string cover_uri
    6:i64 volume_order_num
    7:string volume_title
    8:string chapter_id
    9:string chapter_title
    10:i64 chapter_order_num
    11:string book_title
}
struct GetHistoryListResponse{
    1:i64 total
    2:list<ReadHistory> list
}
struct SearchedBookInfo{
    1:string book_id
    2:string cover_uri
    3:string category
    4:string author_name
    5:string book_name
}
struct SearchBooksRequest{
    1:string keyword
}
struct SearchBooksResponse{
    1:list<SearchedBookInfo> list
}

struct ChangeFavoriteStateRequest {
    1:string book_id
    2:i8 action_type
}

struct FavoriteBook{
    1:string book_id
    2:string book_name
    3:string author_name
    4:string category
    5:string updated_at
    6:string cover_uri
}
struct GetFavoriteListRequest{
    1:i32 page_index
    2:i32 page_size
}
struct GetFavoriteListResponse{
    1:list<FavoriteBook> favorite_list
    2:i64 total
}

struct AuditTaskShow{
    1:string task_id
    2:string resource_id
    3:i8 task_type
    4:string user_id  //提交人
    5:i8 status
    6:string created_at
    7:string pre_content
    8:string new_content
    9:string reject_reason
}
struct GetAuditTasksByPageRequest{
    1:i32 page_index
    2:i32 page_size
}
struct GetAuditTasksByPageResponse{
    1:list<AuditTaskShow> tasks
    2:i64 total
}
struct CompleteAuditTaskRequest{
    1:string id
    2:string task_id
    3:i8 action_type
    4:string reject_reason
}

struct NotificationShow{
    1:string id
    2:i8 type
    3:string title
    4:string content
    5:i8 is_read
    6:string created_at
}
struct GetNotificationsResponse{
    1:list<NotificationShow> notifications
    2:i64 unread_num
}
struct ReadNotificationRequest{
    1:string notification_id
}
struct GeneratePictureRequest{
    1:string prompt
    2:i8 lora_type
}
struct GeneratePictureResponse{
    1:string pic_url
}
struct GeneratePicProgressResponse{
    1:double progress
    2:double left_time
}
service BffUserService{
    //不需登录
    UserRegisterResponse UserRegister(1:UserRegisterRequest req) (api.post="/api/bff_user/user_register");
    UserLoginResponse UserLogin(1:UserLoginRequest req) (api.post="/api/bff_user/user_login")
    GetMainPageBooksResponse GetMainPageBooks()(api.get="/api/bff_user/get_main_page_books")
    BookInfo GetBookInfo(1: string book_id (api.query="book_id"))(api.get="/api/bff_user/book_info")
    SearchBooksResponse SearchBooks(1:SearchBooksRequest req)(api.get="/api/bff_user/search_books")
    //读者
    GetChapterContentResponse GetChapterContent(1:string chapter_id(api.query="chapter_id"))(api.get="/api/bff_user/user/chapter_content")
    BaseResponse UpdateUserInfo(1:UpdateUserInfoRequest req)(api.post="/api/bff_user/user/update_user_info")
    BaseResponse GetHistoryList(1:GetHistoryListRequest req)(api.get="/api/bff_user/user/get_history_list")
    BaseResponse UpdateHistoryProgress(1:UpdateHistoryProgressRequest req)(api.post="/api/bff_user/user/update_history_progress")
    BaseResponse ChangeFavoriteState(1:ChangeFavoriteStateRequest req)(api.post="/api/bff_user/user/change_favorite_state")
    GetFavoriteListResponse GetFavoriteList(1:GetFavoriteListRequest req)(api.get="/api/bff_user/user/get_favorite_list")
    //作者
    BaseResponse UpdateBookDesc(1:UpdateBookDescRequest req)(api.post="/api/bff_user/author/update_book_desc")
    BaseResponse UpdateBookMeta(1:UpdateBookMetaRequest req)(api.post="/api/bff_user/author/update_book_meta")
    GetAuthorBooksResponse GetAuthorBooks(1:GetAuthorBooksRequest req)(api.get="/api/bff_user/author/get_author_books")
    CreateNewBookResponse CreateNewBook(1:CreateNewBookRequest req)(api.post="/api/bff_user/author/create_book")
    BaseResponse CreateVolume(1:CreateVolumeRequest req)(api.post="/api/bff_user/author/create_volume")
    BaseResponse UpdateVolume(1:UpdateVolumeRequest req)(api.post="/api/bff_user/author/update_volume")
    BaseResponse CreateChapter(1:CreateChapterRequest req)(api.post="/api/bff_user/author/create_chapter")
    BaseResponse UpdateChapter(1:UpdateChapterRequest req)(api.post="/api/bff_user/author/update_chapter")
    GetNotificationsResponse GetNotifications()(api.get="/api/bff_user/author/get_notifications")
    //审核
    GetAuditTasksByPageResponse GetAuditTasksByPage(1:GetAuditTasksByPageRequest req)(api.get="/api/bff_user/admin/get_audit_tasks")
    BaseResponse CompleteAuditTask(1:CompleteAuditTaskRequest req)(api.post="/api/bff_user/admin/complete_audit_task")
    //站内信
    BaseResponse ReadNotification(1:ReadNotificationRequest req)(api.post="/api/bff_user/author/read_notification")
    //生图
    GeneratePictureResponse GeneratePicture(1:GeneratePictureRequest req)(api.post="/api/bff_user/pic/generate_pic")
    GeneratePicProgressResponse GeneratePicProgress()(api.get="/api/bff_user/pic/get_progress")
}
