package tasks

import (
	"log"
	"oneone-backend/database"
	"oneone-backend/models"
	"time"

	"github.com/go-co-op/gocron"
)

func StartAutoDissolveTask() {
	s := gocron.NewScheduler(time.UTC)

	s.Every(30).Minutes().Do(func() {
		autoDissolveInactiveRooms()
	})

	s.StartAsync()
	log.Println("Auto dissolve task started (every 30 minutes)")
}

func autoDissolveInactiveRooms() {
	db := database.GetDB()

	threshold := time.Now().Add(-24 * time.Hour)

	var rooms []models.Room
	db.Where("status = 1 AND last_active_at < ?", threshold).Find(&rooms)

	if len(rooms) == 0 {
		return
	}

	log.Printf("Found %d inactive rooms to dissolve", len(rooms))

	for _, room := range rooms {
		var members []models.RoomMember
		db.Where("room_id = ?", room.ID).Find(&members)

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
			ID:     generateSettlementID(room.ID),
			RoomID: room.ID,
			Result: settlementResult,
		}

		if err := db.Create(&settlement).Error; err != nil {
			log.Printf("Failed to create settlement for room %s: %v", room.ID, err)
			continue
		}

		now := time.Now()
		db.Model(&room).Updates(map[string]interface{}{
			"status":   2,
			"ended_at": &now,
		})

		log.Printf("Auto dissolved room %s (inactive since %s)", room.RoomCode, room.LastActiveAt)
	}
}

func generateSettlementID(roomID string) string {
	return "settle_" + roomID + "_" + time.Now().Format("20060102150405")
}
