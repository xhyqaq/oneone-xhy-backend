package handlers

import (
	"fmt"
	"net/http"
	"oneone-backend/database"
	"oneone-backend/models"
	"oneone-backend/utils"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateTransactionRequest struct {
	RoomID  string  `json:"roomId" binding:"required"`
	PayeeID string  `json:"payeeId" binding:"required"`
	Amount  float64 `json:"amount" binding:"required,gt=0"`
}

type TransactionResponse struct {
	ID          string    `json:"id"`
	PayerID     string    `json:"payerId"`
	PayerName   string    `json:"payerName"`
	PayerAvatar string    `json:"payerAvatar"`
	PayeeID     string    `json:"payeeId"`
	PayeeName   string    `json:"payeeName"`
	PayeeAvatar string    `json:"payeeAvatar"`
	Amount      float64   `json:"amount"`
	CreatedAt   time.Time `json:"createdAt"`
}

type TransactionListResponse struct {
	Total        int64                 `json:"total"`
	Page         int                   `json:"page"`
	Limit        int                   `json:"limit"`
	Transactions []TransactionResponse `json:"transactions"`
}

func CreateTransaction(c *gin.Context) {
	userID := c.GetString("userID")
	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

	if req.Amount < 0.01 || req.Amount > 100000 {
		c.JSON(http.StatusOK, gin.H{
			"code":    3002,
			"message": "金额无效",
			"data":    nil,
		})
		return
	}

	db := database.GetDB()

	var room models.Room
	if err := db.First(&room, "id = ?", req.RoomID).Error; err != nil {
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

	var payerMember models.RoomMember
	if err := db.Where("room_id = ? AND user_id = ?", req.RoomID, userID).First(&payerMember).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    2004,
			"message": "用户不在房间内",
			"data":    nil,
		})
		return
	}

	var payeeMember models.RoomMember
	if err := db.Where("room_id = ? AND user_id = ?", req.RoomID, req.PayeeID).First(&payeeMember).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    2004,
			"message": "收款人不在房间内",
			"data":    nil,
		})
		return
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		transaction := models.Transaction{
			ID:          utils.GenerateID("trans"),
			RoomID:      req.RoomID,
			PayerID:     userID,
			PayerName:   payerMember.Nickname,
			PayerAvatar: payerMember.AvatarURL,
			PayeeID:     req.PayeeID,
			PayeeName:   payeeMember.Nickname,
			PayeeAvatar: payeeMember.AvatarURL,
			Amount:      req.Amount,
		}

		if err := tx.Create(&transaction).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.RoomMember{}).
			Where("room_id = ? AND user_id = ?", req.RoomID, userID).
			Update("balance", gorm.Expr("balance - ?", req.Amount)).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.RoomMember{}).
			Where("room_id = ? AND user_id = ?", req.RoomID, req.PayeeID).
			Update("balance", gorm.Expr("balance + ?", req.Amount)).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Room{}).
			Where("id = ?", req.RoomID).
			Update("last_active_at", time.Now()).Error; err != nil {
			return err
		}

		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "success",
			"data": gin.H{
				"transactionId": transaction.ID,
			},
		})

		return nil
	})

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "转账失败",
			"data":    nil,
		})
	}
}

func GetTransactions(c *gin.Context) {
	roomID := c.Query("roomId")
	if roomID == "" {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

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
