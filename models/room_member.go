package models

import (
	"time"
)

type RoomMember struct {
	ID        string    `gorm:"column:id;primaryKey;type:varchar(32)" json:"id"`
	RoomID    string    `gorm:"column:room_id;type:varchar(32);not null;index:idx_room_members_room" json:"roomId"`
	UserID    string    `gorm:"column:user_id;type:varchar(32);not null;index:idx_room_members_user" json:"userId"`
	Nickname  string    `gorm:"column:nickname;type:varchar(50)" json:"nickname"`
	AvatarURL string    `gorm:"column:avatar_url;type:varchar(255)" json:"avatarUrl"`
	Balance   float64   `gorm:"column:balance;type:decimal(10,2);default:0" json:"balance"`
	JoinedAt  time.Time `gorm:"column:joined_at;autoCreateTime" json:"joinedAt"`
}

func (RoomMember) TableName() string {
	return "room_members"
}
