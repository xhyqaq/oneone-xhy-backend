package models

import (
	"time"
)

type Transaction struct {
	ID          string    `gorm:"column:id;primaryKey;type:varchar(32)" json:"id"`
	RoomID      string    `gorm:"column:room_id;type:varchar(32);not null;index:idx_transactions_room" json:"roomId"`
	PayerID     string    `gorm:"column:payer_id;type:varchar(32);not null;index:idx_transactions_payer" json:"payerId"`
	PayerName   string    `gorm:"column:payer_name;type:varchar(50)" json:"payerName"`
	PayerAvatar string    `gorm:"column:payer_avatar;type:varchar(255)" json:"payerAvatar"`
	PayeeID     string    `gorm:"column:payee_id;type:varchar(32);not null;index:idx_transactions_payee" json:"payeeId"`
	PayeeName   string    `gorm:"column:payee_name;type:varchar(50)" json:"payeeName"`
	PayeeAvatar string    `gorm:"column:payee_avatar;type:varchar(255)" json:"payeeAvatar"`
	Amount      float64   `gorm:"column:amount;type:decimal(10,2);not null" json:"amount"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"createdAt"`
}

func (Transaction) TableName() string {
	return "transactions"
}
