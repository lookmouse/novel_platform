package main

import (
	"log"
	"novel_platform/svc_user/mq"

	svc_user "novel_platform/svc_user/kitex_gen/svc_user/svcuserservice"

	"novel_platform/pkg/database"
	"novel_platform/svc_user/dal"
	"novel_platform/svc_user/service"
)

func main() {
	// 初始化数据库连接
	db, err := database.InitGORM()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 初始化dal
	d := dal.Init(db)

	// 初始化service
	s := service.Init(d)
	// 🔥 初始化 RabbitMQ
	// 格式: amqp://账号:密码@地址:端口/
	// 如果是 Docker 容器互联，地址写 rabbitmq (docker-compose里的service名)
	// 如果是本地调试，地址写 localhost
	mqDSN := "amqp://lookmouse:1183096460@rabbitmq:5672/"
	mq.InitAuditMq(mqDSN)
	//启动消费者协程
	mq.StartConsumer(s)
	// 创建SvcUserServiceImpl实例并传递service
	handler := &SvcUserServiceImpl{
		service: s,
	}
	// 创建Kitex服务器
	svr := svc_user.NewServer(handler)

	err = svr.Run()
	if err != nil {
		log.Println(err.Error())
	}
}
