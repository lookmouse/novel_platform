package database

import (
	"fmt"
	"os"
	"time" // 1. 导入 time 包

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitGORM 封装了GORM的完整初始化，包括连接池和Ping
func InitGORM() (*gorm.DB, error) {
	// 2. 从环境变量读取配置
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, port, dbname)

	// 3. GORM 打开连接
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("GORM: 无法打开数据库连接: %w", err)
	}

	// 4. 获取底层的 *sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("GORM: 无法获取 *sql.DB: %w", err)
	}

	// 5. ⭐ 在这里封装连接池配置 ⭐
	sqlDB.SetConnMaxLifetime(time.Minute * 3)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(10)

	// 6. ⭐ 在这里封装 Ping 测试 ⭐
	if err = sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("GORM: 无法连接到数据库: %w", err)
	}

	fmt.Println("成功连接到MySQL (via GORM, 已配置连接池)")
	return db, nil // 7. 返回配置好一切的 *gorm.DB
}
