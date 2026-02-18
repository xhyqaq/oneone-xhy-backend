package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type SettlementResult []MemberBalance

type MemberBalance struct {
	UserID    string  `json:"userId"`
	Nickname  string  `json:"nickname"`
	AvatarURL string  `json:"avatarUrl"`
	Balance   float64 `json:"balance"`
}

func (s SettlementResult) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (s *SettlementResult) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, s)
}

type Settlement struct {
	ID        string           `gorm:"column:id;primaryKey;type:varchar(32)" json:"id"`
	RoomID    string           `gorm:"column:room_id;type:varchar(32);not null;index:idx_settlements_room" json:"roomId"`
	Result    SettlementResult `gorm:"column:result;type:jsonb;not null" json:"result"`
	SettledAt time.Time        `gorm:"column:settled_at;autoCreateTime" json:"settledAt"`
}

func (Settlement) TableName() string {
	return "settlements"
}
