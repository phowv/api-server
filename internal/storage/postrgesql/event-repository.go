package postrgesql

import (
	"context"
	"fmt"
	"photo-viewer-server/internal/storage/entity"

	"gorm.io/gorm/clause"
)

const eventBatchSize = 1000

type EventRepository struct {
	*Storage
}

func NewEventRepository(st *Storage) *EventRepository {
	return &EventRepository{Storage: st}
}

func (s *EventRepository) CreateEvents(ctx context.Context, events []entity.Event) error {
	if len(events) == 0 {
		return nil
	}

	err := s.getDB(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(&events, eventBatchSize).Error

	if err != nil {
		return fmt.Errorf("error persist event entities: %w", err)
	}

	return nil
}
