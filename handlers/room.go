package handlers

import (
	"errors"
	"log"
	"net/http"
	"oneone-backend/database"
	"oneone-backend/models"
	"oneone-backend/realtime"
	"oneone-backend/utils"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type JoinRoomRequest struct {
	RoomCode string `json:"roomCode" binding:"required"`
}

type MemberResponse struct {
	UserID    string  `json:"userId"`
	Nickname  string  `json:"nickname"`
	AvatarURL string  `json:"avatarUrl"`
	Balance   float64 `json:"balance"`
}

type RoomResponse struct {
	RoomID       string           `json:"roomId"`
	RoomCode     string           `json:"roomCode"`
	Status       int16            `json:"status"`
	Members      []MemberResponse `json:"members"`
	LastActiveAt time.Time        `json:"lastActiveAt"`
}

func findUserActiveRoom(db *gorm.DB, userID string) (*models.Room, error) {
	var activeRoom models.Room
	err := db.Model(&models.Room{}).
		Joins("JOIN room_members ON room_members.room_id = rooms.id").
		Where("room_members.user_id = ? AND rooms.status = 1", userID).
		Order("rooms.created_at DESC").
		First(&activeRoom).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &activeRoom, nil
}

func CreateRoom(c *gin.Context) {
	userID := c.GetString("userID")
	db := database.GetDB()

	activeRoom, err := findUserActiveRoom(db, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "查询房间失败",
			"data":    nil,
		})
		return
	}
	if activeRoom != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "success",
			"data": gin.H{
				"roomId":   activeRoom.ID,
				"roomCode": activeRoom.RoomCode,
			},
		})
		return
	}

	var user models.User
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "用户不存在",
			"data":    nil,
		})
		return
	}

	roomCode := utils.GenerateRoomCode()
	for {
		var existingRoom models.Room
		if err := db.Where("room_code = ?", roomCode).First(&existingRoom).Error; err != nil {
			break
		}
		roomCode = utils.GenerateRoomCode()
	}

	room := models.Room{
		ID:           utils.GenerateID("room"),
		RoomCode:     roomCode,
		CreatorID:    userID,
		Status:       1,
		LastActiveAt: time.Now(),
	}

	if err := db.Create(&room).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "创建房间失败",
			"data":    nil,
		})
		return
	}

	member := models.RoomMember{
		ID:        utils.GenerateID("member"),
		RoomID:    room.ID,
		UserID:    userID,
		Nickname:  user.Nickname,
		AvatarURL: user.AvatarURL,
		Balance:   0,
	}

	if err := db.Create(&member).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "加入房间失败",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"roomId":   room.ID,
			"roomCode": room.RoomCode,
		},
	})
}

func JoinRoom(c *gin.Context) {
	userID := c.GetString("userID")
	var req JoinRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

	db := database.GetDB()
	activeRoom, err := findUserActiveRoom(db, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "查询房间失败",
			"data":    nil,
		})
		return
	}
	if activeRoom != nil {
		if activeRoom.RoomCode == req.RoomCode {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "success",
				"data": gin.H{
					"roomId":   activeRoom.ID,
					"roomCode": activeRoom.RoomCode,
				},
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "请先退出当前房间",
			"data":    nil,
		})
		return
	}

	var room models.Room
	if err := db.Where("room_code = ?", req.RoomCode).First(&room).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    2001,
			"message": "房间不存在",
			"data":    nil,
		})
		return
	}

	if room.Status != 1 {
		c.JSON(http.StatusOK, gin.H{
			"code":    2003,
			"message": "房间已结束",
			"data":    nil,
		})
		return
	}

	var memberCount int64
	db.Model(&models.RoomMember{}).Where("room_id = ?", room.ID).Count(&memberCount)
	if memberCount >= 8 {
		c.JSON(http.StatusOK, gin.H{
			"code":    2002,
			"message": "房间已满",
			"data":    nil,
		})
		return
	}

	var existingMember models.RoomMember
	if err := db.Where("room_id = ? AND user_id = ?", room.ID, userID).First(&existingMember).Error; err == nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "success",
			"data": gin.H{
				"roomId":   room.ID,
				"roomCode": room.RoomCode,
			},
		})
		return
	}

	var user models.User
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "用户不存在",
			"data":    nil,
		})
		return
	}

	member := models.RoomMember{
		ID:        utils.GenerateID("member"),
		RoomID:    room.ID,
		UserID:    userID,
		Nickname:  user.Nickname,
		AvatarURL: user.AvatarURL,
		Balance:   0,
	}

	if err := db.Create(&member).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "加入房间失败",
			"data":    nil,
		})
		return
	}

	db.Model(&room).Update("last_active_at", time.Now())
	realtime.GetHub().BroadcastRoomUpdate(room.ID, "member_joined")

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"roomId":   room.ID,
			"roomCode": room.RoomCode,
		},
	})
}

func GetRoom(c *gin.Context) {
	roomID := c.Param("id")
	db := database.GetDB()

	var room models.Room
	if err := db.First(&room, "id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    2001,
			"message": "房间不存在",
			"data":    nil,
		})
		return
	}

	var members []models.RoomMember
	db.Where("room_id = ?", roomID).Order("joined_at ASC").Find(&members)

	memberResponses := make([]MemberResponse, len(members))
	for i, m := range members {
		memberResponses[i] = MemberResponse{
			UserID:    m.UserID,
			Nickname:  m.Nickname,
			AvatarURL: m.AvatarURL,
			Balance:   m.Balance,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": RoomResponse{
			RoomID:       room.ID,
			RoomCode:     room.RoomCode,
			Status:       room.Status,
			Members:      memberResponses,
			LastActiveAt: room.LastActiveAt,
		},
	})
}

func ExitRoom(c *gin.Context) {
	roomID := c.Param("id")
	userID := c.GetString("userID")
	db := database.GetDB()

	var room models.Room
	if err := db.First(&room, "id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    2001,
			"message": "房间不存在",
			"data":    nil,
		})
		return
	}

	if err := db.Where("room_id = ? AND user_id = ?", roomID, userID).Delete(&models.RoomMember{}).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "退出房间失败",
			"data":    nil,
		})
		return
	}

	realtime.GetHub().BroadcastRoomUpdate(roomID, "member_left")

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    nil,
	})
}

func GetActiveRoom(c *gin.Context) {
	userID := c.GetString("userID")
	db := database.GetDB()

	activeRoom, err := findUserActiveRoom(db, userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "查询房间失败",
			"data":    nil,
		})
		return
	}

	if activeRoom == nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "success",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"roomId":   activeRoom.ID,
			"roomCode": activeRoom.RoomCode,
		},
	})
}

func GetRoomQRCode(c *gin.Context) {
	roomID := c.Param("id")
	db := database.GetDB()

	var room models.Room
	if err := db.First(&room, "id = ?", roomID).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    2001,
			"message": "房间不存在",
			"data":    nil,
		})
		return
	}

	scene := roomID + "_" + room.RoomCode
	page := ""

	qrCodeData, err := utils.GenerateQRCode(scene, page)
	if err != nil {
		log.Printf("[GetRoomQRCode] generate failed roomID=%s scene=%s err=%v", roomID, scene, err)
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "生成小程序码失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.Data(http.StatusOK, "image/jpeg", qrCodeData)
}
