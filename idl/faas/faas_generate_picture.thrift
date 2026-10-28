enum LoraType{
    default=0
    yell=1
    cyberpunk=2
}
struct GeneratePictureRequest{
    2:LoraType lora_type
    3:string description
}
struct GeneratePictureResponse{
    1: string image_url       // 图片的永久链接或临时链接
    2: string task_id         // 异步任务 ID
    3: string finish_time     // 完成时间
}
struct GeneratePicProgressResponse{
    1: double progress // 返回 0.0 ~ 1.0 的进度值
    2: double left_time //剩余时间
    
}
service GeneratePictureService{
    //生图
    GeneratePictureResponse GeneratePicture(1:GeneratePictureRequest req)
    //获取生图进度
    GeneratePicProgressResponse GeneratePicProgress()
}
