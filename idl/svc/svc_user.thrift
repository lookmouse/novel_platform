namespace go svc_user
include "../common/base.thrift"
struct UserRegisterRequest{
    1:required string user_name
    2:required string email
    3:required string password
    4:required string type
    255:optional base.Base base

}
struct UserInfo{
    1:required string user_id
    2:string name
    3:string email
    4:string type
}

struct UserRegisterResponse {
    1: UserInfo user_info
    2: optional string access_token   // 用于立即登录的访问令牌
    3: optional string refresh_token  // 用于刷新令牌

    255: optional base.Base base     // 响应的base元数据
}

struct UserLoginRequest{
    1:required string email
    2:required string password
    255: optional base.Base base
}
struct UserLoginResponse{
    1: UserInfo user_info
    2: optional string access_token   // 用于立即登录的访问令牌
    255: optional base.Base base
}
struct BaseResponse{
    1:i32 code
    2:string message
    3:string data
}
struct UpdateUserInfoRequest{
    1:string new_name
    2:string new_password
    3:i64 user_id
}

struct FavoriteRequest{
    1:i64 user_id
    2:i64 book_id
}
struct GetFavoriteBookIdsRequest{
    1:i64 user_id
    2:i32 page_index
    3:i32 page_size
}
struct GetFavoriteBookIdsResponse{
    1:list<i64> book_ids
    2:i64 total
}
struct Notifications{
    1:i64 id
    2:i8 type
    3:string title
    4:string content
    5:i8 is_read
    6:i64 created_at

}
struct GetNotificationsRequest{
    1:i64 user_id
}
struct GetNotificationsResponse{
    1:list<Notifications> notifications
    2:i64 unread_num
}
struct ReadNotificationRequest{
    1:i64 notification_id
}
service SvcUserService{
    //用户相关
    UserRegisterResponse UserRegister(1:UserRegisterRequest req);
    UserLoginResponse UserLogin(1:UserLoginRequest req);
    BaseResponse UpdateUserInfo(1:UpdateUserInfoRequest req);
    //收藏相关
    bool CheckFavorite(1:FavoriteRequest req);
    BaseResponse DeleteFavorite(1:FavoriteRequest req)
    BaseResponse AddNewFavorite(1:FavoriteRequest req)
    GetFavoriteBookIdsResponse GetFavoriteBookIds(1:GetFavoriteBookIdsRequest req)
    //通知相关
    GetNotificationsResponse GetNotifications(1:GetNotificationsRequest req)
    BaseResponse ReadNotification(1:ReadNotificationRequest req)
}