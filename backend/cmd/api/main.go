package main

import (
	"log"
	"os"

	"ai-backend/internal/api"
	"ai-backend/internal/todo"
	"ai-backend/internal/user"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 从环境变量读取 MySQL DSN，未设置时使用一个本地默认值
	// 默认值示例：root:password@tcp(127.0.0.1:3306)/ai_todos?charset=utf8mb4&parseTime=True&loc=Local
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:Dng_git7gn@tcp(127.0.0.1:3306)/ai_todos?charset=utf8mb4&parseTime=True&loc=Local"
		// dsn = "root:password@tcp(127.0.0.1:3306)/ai_todos?charset=utf8mb4&parseTime=True&loc=Local"
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect MySQL database: %v", err)
	}

	// Auto-migrate the schema
	if err := db.AutoMigrate(&user.User{}, &todo.Todo{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	todoRepo := todo.NewGormRepository(db)
	userRepo := user.NewGormRepository(db)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-me"
	}

	r := api.NewRouter(todoRepo, userRepo, jwtSecret)

	log.Println("Backend running on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
