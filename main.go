package main

import (
	"log"
	"oneone-backend/config"
	"oneone-backend/database"
	"oneone-backend/handlers"
	"oneone-backend/middleware"
	"oneone-backend/tasks"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadConfig()

	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	tasks.StartAutoDissolveTask()

	cfg := config.GetConfig()
	gin.SetMode(cfg.GinMode)

	r := gin.Default()

	r.Use(middleware.CORSMiddleware())

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", handlers.Login)
			auth.GET("/profile", middleware.AuthMiddleware(), handlers.GetProfile)
			auth.PUT("/nickname", middleware.AuthMiddleware(), handlers.UpdateNickname)
			auth.PUT("/profile", middleware.AuthMiddleware(), handlers.UpdateProfile)
		}

		rooms := api.Group("/rooms")
		rooms.Use(middleware.AuthMiddleware())
		{
			rooms.POST("", handlers.CreateRoom)
			rooms.POST("/join", handlers.JoinRoom)
			rooms.GET("/active", handlers.GetActiveRoom)
			rooms.GET("/:id", handlers.GetRoom)
			rooms.GET("/:id/qrcode", handlers.GetRoomQRCode)
			rooms.POST("/:id/exit", handlers.ExitRoom)
		}

		transactions := api.Group("/transactions")
		transactions.Use(middleware.AuthMiddleware())
		{
			transactions.POST("", handlers.CreateTransaction)
			transactions.GET("", handlers.GetTransactions)
		}

		settlements := api.Group("/settlements")
		settlements.Use(middleware.AuthMiddleware())
		{
			settlements.GET("/:roomId", handlers.GetSettlement)
			settlements.POST("/:roomId", handlers.CreateSettlement)
		}

		history := api.Group("/history")
		history.Use(middleware.AuthMiddleware())
		{
			history.GET("/rooms", handlers.GetHistoryRooms)
			history.GET("/rooms/:id/transactions", handlers.GetHistoryRoomTransactions)
		}
	}

	r.GET("/ws/rooms/:id", handlers.RoomWS)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
