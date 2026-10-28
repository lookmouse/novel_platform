
namespace go common 

struct Base {
    1: optional string trace_id    // 链路追踪ID (Trace ID)，用于在日志中串联所有微服务调用
    2: optional string caller_service // 调用方服务名 (e.g., "bff-svc")
    3: optional string env         // 运行环境 (e.g., "prod", "ppe", "dev")
    4: optional string idc         // 调用方所在的数据中心或机房
    5: optional string device_id   // 终端设备ID (由BFF传递)
    
    // 扩展字段，用于未来传递临时的、非标准的元数据
    6: optional map<string, string> extra 
    7: i64 status_code // 状态码，用于表示业务处理结果 (e.g., 200, 400, 500)
    8: string message    // 状态描述信息 (e.g., "success", "invalid input")
}
