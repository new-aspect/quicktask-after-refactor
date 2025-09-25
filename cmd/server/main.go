package main

import (
	"github.com/gin-gonic/gin"
	"github.com/new-aspect/quicktask-after-refactor/internal/adapter/dingtalk_adapter"
	"github.com/new-aspect/quicktask-after-refactor/internal/adapter/gin_adapter"
	"github.com/new-aspect/quicktask-after-refactor/internal/adapter/gorm_adapter"
	"github.com/new-aspect/quicktask-after-refactor/internal/domain"
	"github.com/new-aspect/quicktask-after-refactor/internal/service"
	"github.com/new-aspect/quicktask-after-refactor/pkg/dingtalk_pkg"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"log"
	"os"
)

func initNotifier() domain.Notifier {
	if useDingTalk := os.Getenv("USE_DingTalk"); useDingTalk != "true" {
		return dingtalk_adapter.NewEmptyNotifier()
	}

	dingTalkClient, err := dingtalk_pkg.NewDingTalkMsg()
	if err != nil {
		log.Fatalf("failed to init dingtalk client: %v", err)
	}
	return dingtalk_adapter.NewDingTalkNotifier(dingTalkClient)
}

func main() {
	// 1. 初始化基础设施（数据库，钉钉等）
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	db.AutoMigrate(gorm_adapter.Todo{}) // 注意，是gorm adapter里的Todo模型

	// 2. 创建被动驱动器
	todoRepo := gorm_adapter.NewGormRepository(db)
	notifier := initNotifier()

	// 3. 创建“业务大脑” (核心服务), 并注入依赖
	todoService := service.NewTodoService(todoRepo, notifier)

	// 4. 创建“驱动适配器” (Gin Handler), 并注入依赖
	todoHandler := gin_adapter.NewTodoHandler(todoService)
	// 5. 设置路由，将请求“驱动”到Handler
	router := gin.Default()
	router.POST("/todos", todoHandler.Create)
	router.PUT("/todos/:id/complete", todoHandler.Complete)
	router.GET("/todos/pending", todoHandler.GetPending)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
