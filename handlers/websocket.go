package handlers

import (
	"net/http"
	"oneone-backend/database"
	"oneone-backend/models"
	"oneone-backend/realtime"
	"oneone-backend/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var roomWSUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func RoomWS(c *gin.Context) {
	roomID := c.Param("id")
	if roomID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1001, "message": "参数错误", "data": nil})
		return
	}

	token := c.Query("token")
	if token == "" {
		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 1002, "message": "未登录", "data": nil})
		return
	}

	claims, err := utils.ParseJWT(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 1003, "message": "Token 无效", "data": nil})
		return
	}

	db := database.GetDB()
	var member models.RoomMember
	if err := db.Where("room_id = ? AND user_id = ?", roomID, claims.UserID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"code": 2004, "message": "用户不在房间内", "data": nil})
		return
	}

	conn, err := roomWSUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	hub := realtime.GetHub()
	hub.Register(roomID, conn)
	defer func() {
		hub.Unregister(roomID, conn)
		_ = conn.Close()
	}()

	hub.BroadcastRoomUpdate(roomID, "connected")

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}
