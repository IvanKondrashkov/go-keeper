// Package models содержит модели для API
package models

import (
	"database/sql"
	"time"

	"github.com/google/uuid"

	pb "github.com/IvanKondrashkov/go-keeper/internal/proto"
)

// DataRecord представляет информацию о записях в системе
type DataRecord struct {
	ID            uuid.UUID    `json:"id"`
	UserID        uuid.UUID    `json:"user_id"`
	Type          pb.DataType  `json:"type"`
	EncryptedData []byte       `json:"encrypted_data"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     sql.NullTime `json:"updated_at"`
	Version       uint32       `json:"version"`
}

// Card представляет информацию о картах
type Card struct {
	Number string `json:"number"`
	Holder string `json:"holder"`
	Expiry string `json:"expiry"`
	Cvv    string `json:"cvv"`
	Bank   string `json:"bank"`
}
