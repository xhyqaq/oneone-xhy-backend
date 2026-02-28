package handlers

import (
	"net/http"
	"oneone-backend/database"
	"oneone-backend/models"
	"oneone-backend/realtime"
	"oneone-backend/utils"
	"time"

	"github.com/gin-gonic/gin"
)

type SettlementMemberResponse struct {
	UserID    string  `json:"userId"`
	Nickname  string  `json:"nickname"`
	AvatarURL string  `json:"avatarUrl"`
	Balance   float64 `json:"balance"`
}

type SettlementResponse struct {
	Members           []SettlementMemberResponse `json:"members"`
	TotalTransactions int64                      `json:"totalTransactions"`
}

func GetSettlement(c *gin.Context) {
	roomID := c.Param("roomId")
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
	db.Where("room_id = ?", roomID).Order("balance DESC").Find(&members)

	var totalTransactions int64
	db.Model(&models.Transaction{}).Where("room_id = ?", roomID).Count(&totalTransactions)

	memberResponses := make([]SettlementMemberResponse, len(members))
	for i, m := range members {
		memberResponses[i] = SettlementMemberResponse{
			UserID:    m.UserID,
			Nickname:  m.Nickname,
			AvatarURL: m.AvatarURL,
			Balance:   m.Balance,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": SettlementResponse{
			Members:           memberResponses,
			TotalTransactions: totalTransactions,
		},
	})
}

func CreateSettlement(c *gin.Context) {
	roomID := c.Param("roomId")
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

	if room.Status != 1 {
		c.JSON(http.StatusOK, gin.H{
			"code":    2003,
			"message": "房间已结束",
			"data":    nil,
		})
		return
	}

	var members []models.RoomMember
	db.Where("room_id = ?", roomID).Find(&members)

	settlementResult := make(models.SettlementResult, len(members))
	for i, m := range members {
		settlementResult[i] = models.MemberBalance{
			UserID:    m.UserID,
			Nickname:  m.Nickname,
			AvatarURL: m.AvatarURL,
			Balance:   m.Balance,
		}
	}

	settlement := models.Settlement{
		ID:     utils.GenerateID("settle"),
		RoomID: roomID,
		Result: settlementResult,
	}

	if err := db.Create(&settlement).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "结算失败",
			"data":    nil,
		})
		return
	}

	now := time.Now()
	db.Model(&room).Updates(map[string]interface{}{
		"status":   2,
		"ended_at": &now,
	})

	realtime.GetHub().BroadcastRoomUpdate(roomID, "settlement_created")

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"settlementId": settlement.ID,
		},
	})
}
