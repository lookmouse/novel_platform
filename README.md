### 启动方式
#### 环境准备:
1:为docker engine添加镜像
![img.png](/readme_pic/img.png)
```
{
  "builder": {
    "gc": {
      "defaultKeepStorage": "20GB",
      "enabled": true
    }
  },
  "experimental": false,
  "registry-mirrors": [
    "https://mirror.baidubce.com",
    "https://docker.m.daocloud.io"
  ]
}
```
2:若长时间卡在apk add指令，可在各微服务的dockerfile里面添加阿里云镜像
![img_1.png](/readme_pic/img_1.png)
```RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories```

#### 项目运行
首次启动前，将 `secret_value.env.example` 复制为 `secret_value.env`。使用中转平台做内容审核时，填写该平台提供的 `AUDIT_BASE_URL`、`AUDIT_MODEL` 和 `AUDIT_API_KEY`。地址填写基础地址（如 `https://relay.example.com/v1`），审核服务会追加 `/chat/completions`。

如果中转平台要求流式生成，在 `secret_value.env` 中设置 `AUDIT_STREAM=true`。

1.在项目根目录下运行指令：docker-compose up --build     （不要挂梯子）

2.进入web/novel_platform目录下，运行指令：npm run dev启动前端（第一次启动需要先运行npm install）
