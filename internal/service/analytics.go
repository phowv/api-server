package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"photo-viewer-server/internal/storage"
	"photo-viewer-server/internal/storage/entity"
	"time"

	"github.com/google/uuid"
)

type (
	AnalyticsEvent struct {
		EventId       uuid.UUID
		EventType     string
		OccuredAt     time.Time
		SessionId     uuid.UUID
		SchemaVersion int
		Payload       json.RawMessage
	}

	AnalyticsService struct {
		log       *slog.Logger
		txManager storage.TxManager
		eventRepo EventRepository
	}
)

func NewAnalyticsService(log *slog.Logger, txManager storage.TxManager, eventRepo EventRepository) *AnalyticsService {
	return &AnalyticsService{
		log:       log,
		txManager: txManager,
		eventRepo: eventRepo,
	}
}

func (s *AnalyticsService) CreateEvents(ctx context.Context, events []AnalyticsEvent) error {
	eventsEntities := make([]entity.Event, 0, len(events))
	for _, event := range events {
		eventsEntities = append(eventsEntities, entity.Event{
			EventId:       event.EventId,
			EventType:     event.EventType,
			SessionId:     event.SessionId,
			OccurredAt:    event.OccuredAt,
			SchemaVersion: event.SchemaVersion,
			Payload:       event.Payload,
		})
	}

	return s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		return s.eventRepo.CreateEvents(txCtx, eventsEntities)
	})
}
