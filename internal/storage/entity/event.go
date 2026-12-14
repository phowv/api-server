package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	EventId       uuid.UUID       `gorm:"column:event_id;primaryKey;type:uuid"`
	EventType     string          `gorm:"column:event_type;not null"`
	SessionId     uuid.UUID       `gorm:"column:session_id;type:uuid;not null"`
	OccurredAt    time.Time       `gorm:"column:occurred_at;not null"`
	ReceivedAt    time.Time       `gorm:"column:received_at;->"`
	SchemaVersion int             `gorm:"column:schema_version;not null"`
	Payload       json.RawMessage `gorm:"column:payload;type:jsonb;serializer:json;not null"`
}

func (Event) TableName() string {
	return "public.events"
}
