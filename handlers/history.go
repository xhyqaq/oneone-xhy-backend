package handlers

import (
	"fmt"
	"net/http"
	"oneone-backend/database"
	"oneone-backend/models"

	"github.com/gin-gonic/gin"
)

type HistoryRoomResponse struct {
	RoomID           string  `json:"roomId"`
	RoomCode         string  `json:"roomCode"`
	CreatedAt        string  `json:"createdAt"`
	EndedAt          string  `json:"endedAt"`
	MemberCount      int64   `json:"memberCount"`
	MyBalance        float64 `json:"myBalance"`
	TransactionCount int64   `json:"transactionCount"`
}

type HistoryRoomListResponse struct {
	Total int64                 `json:"total"`
	Page  int                   `json:"page"`
	Limit int                   `json:"limit"`
	Rooms []HistoryRoomResponse `json:"rooms"`
}

func GetHistoryRooms(c *gin.Context) {
	userID := c.GetString("userID")

	page := 1
	limit := 20
	if p := c.Query("page"); p != "" {
		if _, err := fmt.Sscanf(p, "%d", &page); err != nil || page < 1 {
			page = 1
		}
	}
	if l := c.Query("limit"); l != "" {
		if _, err := fmt.Sscanf(l, "%d", &limit); err != nil || limit < 1 || limit > 100 {
			limit = 20
		}
	}

	db := database.GetDB()

	var roomIDs []string
	db.Model(&models.RoomMember{}).
		Where("user_id = ?", userID).
		Pluck("room_id", &roomIDs)

	var total int64
	db.Model(&models.Room{}).
		Where("id IN ? AND status = 2", roomIDs).
		Count(&total)

	var rooms []models.Room
	offset := (page - 1) * limit
	db.Where("id IN ? AND status = 2", roomIDs).
		Order("ended_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rooms)

	responses := make([]HistoryRoomResponse, len(rooms))
	for i, room := range rooms {
		var memberCount int64
		db.Model(&models.RoomMember{}).Where("room_id = ?", room.ID).Count(&memberCount)

		var member models.RoomMember
		db.Where("room_id = ? AND user_id = ?", room.ID, userID).First(&member)

		var transactionCount int64
		db.Model(&models.Transaction{}).Where("room_id = ?", room.ID).Count(&transactionCount)

		endedAt := ""
		if room.EndedAt != nil {
			endedAt = room.EndedAt.Format("2006-01-02T15:04:05Z07:00")
		}

		responses[i] = HistoryRoomResponse{
			RoomID:           room.ID,
			RoomCode:         room.RoomCode,
			CreatedAt:        room.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			EndedAt:          endedAt,
			MemberCount:      memberCount,
			MyBalance:        member.Balance,
			TransactionCount: transactionCount,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": HistoryRoomListResponse{
			Total: total,
			Page:  page,
			Limit: limit,
			Rooms: responses,
		},
	})
}

func GetHistoryRoomTransactions(c *gin.Context) {
	roomID := c.Param("id")
	userID := c.GetString("userID")

	page := 1
	limit := 20
	if p := c.Query("page"); p != "" {
		if _, err := fmt.Sscanf(p, "%d", &page); err != nil || page < 1 {
			page = 1
		}
	}
	if l := c.Query("limit"); l != "" {
		if _, err := fmt.Sscanf(l, "%d", &limit); err != nil || limit < 1 || limit > 100 {
			limit = 20
		}
	}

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

	var member models.RoomMember
	if err := db.Where("room_id = ? AND user_id = ?", roomID, userID).First(&member).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    2004,
			"message": "用户不在房间内",
			"data":    nil,
		})
		return
	}

	var total int64
	db.Model(&models.Transaction{}).Where("room_id = ?", roomID).Count(&total)

	var transactions []models.Transaction
	offset := (page - 1) * limit
	db.Where("room_id = ?", roomID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions)

	responses := make([]TransactionResponse, len(transactions))
	for i, t := range transactions {
		responses[i] = TransactionResponse{
			ID:          t.ID,
			PayerID:     t.PayerID,
			PayerName:   t.PayerName,
			PayerAvatar: t.PayerAvatar,
			PayeeID:     t.PayeeID,
			PayeeName:   t.PayeeName,
			PayeeAvatar: t.PayeeAvatar,
			Amount:      t.Amount,
			CreatedAt:   t.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": TransactionListResponse{
			Total:        total,
			Page:         page,
			Limit:        limit,
			Transactions: responses,
		},
	})
}
