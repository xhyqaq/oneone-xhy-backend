package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

func GenerateID(prefix string) string {
	timestamp := time.Now().UnixNano() / 1000000
	randomNum, _ := rand.Int(rand.Reader, big.NewInt(10000))
	return fmt.Sprintf("%s_%d%04d", prefix, timestamp, randomNum.Int64())
}

func GenerateRoomCode() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	code := make([]byte, 4)
	for i := range code {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		code[i] = charset[num.Int64()]
	}
	return string(code)
}
