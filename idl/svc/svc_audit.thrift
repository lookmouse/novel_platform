namespace go svc_audit

struct BaseResponse{
    1:i32 code,
    2:string message,
}
struct GetAuditTasksByPageRequest{
    1:i32 page_size
    2:i32 page_index
    //是否有userId会决定展示的内容
    3:i64 user_id
    // 0-全部，1-待审核，2-已审核
    4:i8 review_scope
}
struct AuditTask{
    1:i64 id
    2:string task_id
    3:i64 resource_id
    4:i64 user_id
    5:i8 status
    6:i64 reviewer_id
    7:string reject_reason
    8:string pre_content
    9:string new_content
    10:i8 task_type
    11:i64 created_at
    12:i64 reviewed_at
    13:string decision_source
    14:string hit_details
}

struct GetAuditTasksByPageResponse{
    1:list<AuditTask> audit_tasks
    2:i64 total
}
struct GetPendingAuditTasksRequest{
    1:i64 user_id
}
struct ChangeAuditTaskRequest{
    1:i8 status
    2:i64 reviewer_id
    3:string reject_reason
    4:i64 id
}
struct GetAuditAgentConfigRequest{
}
struct AuditAgentConfigResponse{
    1:bool auto_review_enabled
    2:i32 tasks_per_minute
    3:string rules_json
    4:i64 updated_at
}
struct UpdateAuditAgentConfigRequest{
    1:bool auto_review_enabled
    2:i32 tasks_per_minute
    3:string rules_json
}
service AuditService{
    GetAuditTasksByPageResponse GetAuditTasks(1:GetAuditTasksByPageRequest req)
    GetAuditTasksByPageResponse GetPendingAuditTasks(1:GetPendingAuditTasksRequest req)
    BaseResponse ChangeAuditTaskStatus(1:ChangeAuditTaskRequest req)
    AuditAgentConfigResponse GetAuditAgentConfig(1:GetAuditAgentConfigRequest req)
    BaseResponse UpdateAuditAgentConfig(1:UpdateAuditAgentConfigRequest req)
}
