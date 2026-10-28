# 构建上下文: 项目根目录 (由 docker-compose.yml 设置)

# --- 阶段 1: 构建 (Builder) ---
FROM golang:1.25-alpine AS builder

# 设置工作目录
WORKDIR /app

# 1. 设置 Go 代理以解决网络问题 (尤其是在中国大陆)
RUN go env -w GOPROXY=https://goproxy.cn,direct

# 安装 git，因为 go work sync/go mod download 需要它来拉取私有仓库
RUN apk add --no-cache git
# 2. 仅复制模块定义文件 (go.work, go.mod)
# 我们不复制 .sum 文件，让容器内的 Go 工具链从头生成它们，以确保一致性。
# 因为有 .dockerignore 的存在，这一步只会拷贝目录结构和 .mod/.sum 文件
COPY . .
RUN go work sync && go mod download
# 3. 同步工作区并下载所有依赖
# go work sync 会根据 go.mod 文件创建 go.work.sum
# go mod download 会根据 go.mod 创建 go.sum 并下载所有内容
RUN go work sync
RUN go mod download

# 5. 编译 faas_translate 服务
# 我们从工作区的根目录（/app）指定要编译的模块路径
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/faas_generate_picture_binary ./services/faas_generate_picture

# --- 阶段 2: 运行 (Runtime) ---
FROM alpine:latest
# 安装时区数据包 (tzdata)
# Alpine 默认没有时区信息，必须安装这个包才能识别 "Asia/Shanghai"
RUN apk add --no-cache tzdata

#在运行阶段设置时区环境变量
ENV TZ=Asia/Shanghai
WORKDIR /app

# 从"builder"阶段复制编译好的二进制文件
COPY --from=builder /app/faas_generate_picture_binary .

# 暴露端口
EXPOSE 8888

# 容器启动时要执行的命令
CMD ["./faas_generate_picture_binary"]