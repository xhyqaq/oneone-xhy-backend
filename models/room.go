package models

import (
	"time"
)

type Room struct {
	ID           string     `gorm:"column:id;primaryKey;type:varchar(32)" json:"id"`
	RoomCode     string     `gorm:"column:room_code;uniqueIndex;type:varchar(20);not null" json:"roomCode"`
	CreatorID    string     `gorm:"column:creator_id;type:varchar(32);not null" json:"creatorId"`
	Status       int16      `gorm:"column:status;type:smallint;default:1" json:"status"`
	CreatedAt    time.Time  `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
	LastActiveAt time.Time  `gorm:"column:last_active_at;default:CURRENT_TIMESTAMP" json:"lastActiveAt"`
	EndedAt      *time.Time `gorm:"column:ended_at" json:"endedAt,omitempty"`
}

func (Room) TableName() string {
	return "rooms"
}
