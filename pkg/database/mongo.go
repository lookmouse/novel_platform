package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// InitMongoDB 封装了MongoDB的完整初始化，包括连接池和Ping
// 返回 *mongo.Database，这样业务层可以直接使用 Collection
func InitMongoDB() (*mongo.Database, error) {
	// 1. 从环境变量读取配置
	user := os.Getenv("MONGO_USER")
	password := os.Getenv("MONGO_PASSWORD")
	host := os.Getenv("MONGO_HOST")
	port := os.Getenv("MONGO_PORT")
	dbname := os.Getenv("MONGO_DB_NAME")
	if user == "" || host == "" {
		return nil, fmt.Errorf("MongoDB 配置缺失: MONGO_USER 或 MONGO_HOST 为空")
	}
	// 2. 构建连接 URI
	// ⚠️ 注意：对于 Docker 部署的 MongoDB，通常需要加上 ?authSource=admin
	uri := fmt.Sprintf("mongodb://%s:%s@%s:%s/?authSource=admin",
		user, password, host, port)

	// 3. 设置连接选项 (连接池等)
	//    ApplyURI 解析连接字符串
	clientOpts := options.Client().ApplyURI(uri)

	// ⭐ 在这里封装连接池配置 ⭐
	clientOpts.SetMaxPoolSize(100)                  // 最大连接数 (默认100)
	clientOpts.SetMinPoolSize(5)                    // 最小空闲连接数 (保持一定数量的热连接)
	clientOpts.SetMaxConnIdleTime(time.Minute * 10) // 连接最大空闲时间

	// 4. 创建客户端 (Connect 只是创建对象，不一定发起网络连接)
	//    我们需要一个带超时的 Context 来防止卡死
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, fmt.Errorf("MongoDB: 创建客户端失败: %w", err)
	}

	// 5. ⭐ 在这里封装 Ping 测试 (确保真正连上了) ⭐
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer pingCancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("MongoDB: 无法连接到数据库 (Ping失败): %w", err)
	}

	fmt.Println("成功连接到MongoDB (已配置连接池)!")

	// 6. 返回指定数据库的句柄 (例如 "novel_content")
	return client.Database(dbname), nil
}
