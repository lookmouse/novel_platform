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
1.在项目根目录下运行指令：docker-compose up --build     （不要挂梯子）

2.进入web/novel_platform目录下，运行指令：npm run dev启动前端（第一次启动需要先运行npm install）
