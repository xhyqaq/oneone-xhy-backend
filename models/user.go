package models

import (
	"time"
)

// User 用户表
type User struct {
	ID         string    `gorm:"column:id;primaryKey;type:varchar(32)" json:"id"`
	OpenID     string    `gorm:"column:open_id;uniqueIndex;type:varchar(64);not null" json:"openId"`
	Nickname   string    `gorm:"column:nickname;type:varchar(50)" json:"nickname"`
	AvatarURL  string    `gorm:"column:avatar_url;type:varchar(255)" json:"avatarUrl"`
	TotalScore float64   `gorm:"column:total_score;type:decimal(10,2);default:0" json:"totalScore"`
	WinRate    float64   `gorm:"column:win_rate;type:decimal(5,2);default:0" json:"winRate"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updatedAt"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
