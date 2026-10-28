package main

import (
	"log"
	"novel_platform/pkg/database"
	"novel_platform/svc_content/dal"
	svc_content "novel_platform/svc_content/kitex_gen/svc_content/contentservice"
	"novel_platform/svc_content/mq"
	"novel_platform/svc_content/mq/consumer"
	"novel_platform/svc_content/service"
)

func main() {
	db, err := database.InitGORM()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	mdb, err := database.InitMongoDB()
	if err != nil {
		log.Fatalf("Failed to initialize mongodb: %v", err)
	}
	// 🔥 初始化 RabbitMQ
	// 格式: amqp://账号:密码@地址:端口/
	// 如果是 Docker 容器互联，地址写 rabbitmq (docker-compose里的service名)
	// 如果是本地调试，地址写 localhost
	mqDSN := "amqp://lookmouse:1183096460@rabbitmq:5672/"
	mq.InitMq(mqDSN)

	// 初始化dal
	d := dal.Init(db)
	m := dal.NewMongoDal(mdb)
	// 初始化service
	s := service.Init(d, m)
	consumer.StartConsumer(s)
	handler := &ContentServiceImpl{
		service: s,
	}
	svr := svc_content.NewServer(handler)

	err = svr.Run()

	if err != nil {
		log.Println(err.Error())
	}
}
