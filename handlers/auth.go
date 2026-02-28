package handlers

import (
	"net/http"
	"oneone-backend/database"
	"oneone-backend/models"
	"oneone-backend/utils"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Code string `json:"code" binding:"required"`
}

type UpdateNicknameRequest struct {
	Nickname string `json:"nickname" binding:"required"`
}

type UpdateProfileRequest struct {
	Nickname  string `json:"nickname" binding:"required"`
	AvatarURL string `json:"avatarUrl" binding:"required"`
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

	session, err := utils.Code2Session(req.Code)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "微信登录失败",
			"data":    nil,
		})
		return
	}

	db := database.GetDB()
	var user models.User
	result := db.Where("open_id = ?", session.OpenID).First(&user)

	if result.Error != nil {
		user = models.User{
			ID:        utils.GenerateID("user"),
			OpenID:    session.OpenID,
			Nickname:  "微信用户",
			AvatarURL: "",
		}
		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{
				"code":    9999,
				"message": "创建用户失败",
				"data":    nil,
			})
			return
		}
	}

	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "生成 token 失败",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"token":     token,
			"userId":    user.ID,
			"nickname":  user.Nickname,
			"avatarUrl": user.AvatarURL,
		},
	})
}

func UpdateNickname(c *gin.Context) {
	userID := c.GetString("userID")
	var req UpdateNicknameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

	db := database.GetDB()
	if err := db.Model(&models.User{}).Where("id = ?", userID).Update("nickname", req.Nickname).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "更新昵称失败",
			"data":    nil,
		})
		return
	}

	if err := db.Model(&models.RoomMember{}).Where("user_id = ?", userID).Update("nickname", req.Nickname).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "更新房间昵称失败",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    nil,
	})
}

func UpdateProfile(c *gin.Context) {
	userID := c.GetString("userID")
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1001,
			"message": "参数错误",
			"data":    nil,
		})
		return
	}

	db := database.GetDB()
	if err := db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"nickname":   req.Nickname,
		"avatar_url": req.AvatarURL,
	}).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "更新用户资料失败",
			"data":    nil,
		})
		return
	}

	if err := db.Model(&models.RoomMember{}).Where("user_id = ?", userID).Updates(map[string]interface{}{
		"nickname":   req.Nickname,
		"avatar_url": req.AvatarURL,
	}).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    9999,
			"message": "更新房间资料失败",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    nil,
	})
}

func GetProfile(c *gin.Context) {
	userID := c.GetString("userID")
	db := database.GetDB()

	var user models.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code":    1002,
			"message": "用户不存在",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"userId":    user.ID,
			"nickname":  user.Nickname,
			"avatarUrl": user.AvatarURL,
		},
	})
}
