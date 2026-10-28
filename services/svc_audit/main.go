package main

import (
	"log"
	"novel_platform/pkg/database"
	"novel_platform/svc_audit/agent"
	"novel_platform/svc_audit/dal"
	svc_audit "novel_platform/svc_audit/kitex_gen/svc_audit/auditservice"
	"novel_platform/svc_audit/mq"
	"novel_platform/svc_audit/service"
)

func main() {
	db, err := database.InitGORM()
	if err != nil {
		log.Fatalf("Failed to init MySqlDB: %v", err)
	}
	d := dal.Init(db)
	s := service.Init(d)
	// 🔥 初始化 RabbitMQ
	// 格式: amqp://账号:密码@地址:端口/
	// 如果是 Docker 容器互联，地址写 rabbitmq (docker-compose里的service名)
	// 如果是本地调试，地址写 localhost
	mqDSN := "amqp://lookmouse:1183096460@rabbitmq:5672/"
	mq.InitAuditMq(mqDSN)
	//启动消费者协程
	mq.StartConsumer(s)
	agent.StartAutoReviewWorker(s)
	handler := &AuditServiceImpl{service: s}
	svr := svc_audit.NewServer(handler)
	err = svr.Run()
	if err != nil {
		log.Println(err.Error())
	}
}
