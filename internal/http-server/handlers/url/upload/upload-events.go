package upload

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"photo-viewer-server/internal/lib/api/response"
	"photo-viewer-server/internal/lib/logger/sl"
	"photo-viewer-server/internal/service"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/google/uuid"

	vlpkg "github.com/go-playground/validator/v10"
)

type (
	requestAnalyticsEvent struct {
		EventId       string          `json:"event_id" validate:"required"`
		EventType     string          `json:"event_type" validate:"required"`
		OccuredAt     int64           `json:"occurred_at" validate:"required,min=0"`
		SchemaVersion int             `json:"schema_version" validate:"required,min=1"`
		Payload       json.RawMessage `json:"payload" validate:"required"`
	}
	uploadEventsRequset struct {
		Events []requestAnalyticsEvent `json:"events" validate:"required"`
	}
)

// UploadEvents godoc
//
//	@Summary		Upload analytics events
//	@Description	Accepts a batch of analytics events. `occurred_at` is a Unix timestamp in milliseconds.
//	@Tags			analytics
//	@Security		BearerAuth
//	@Accept			json
//	@Produce		json
//	@Param			body	body	upload.uploadEventsRequset	true	"Events to upload"
//	@Success		201		{object}	response.Response	"Events created"
//	@Failure		400		{object}	response.Response	"Invalid JSON, validation error, or invalid event UUID"
//	@Failure		401		{object}	response.Response	"Unauthorized"
//	@Failure		500		{object}	response.Response	"Internal error"
//	@Router			/analytics/events [post]
func UploadEvents(lg *slog.Logger, validator *vlpkg.Validate, analyticsService *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := lg.With(
			slog.String("op", "handlers.upload.UploadEvents"),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var eventsRequest uploadEventsRequset
		if err := json.NewDecoder(r.Body).Decode(&eventsRequest); err != nil {
			log.Error("failed to decode metadata", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error("invalid metadata"))
			return
		}

		if err := validator.Struct(eventsRequest); err != nil {
			validateErr, ok := err.(vlpkg.ValidationErrors)
			if !ok {
				log.Error("unknown validation error", sl.Err(err))

				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, response.Error("validation error"))
				return
			}

			log.Error("error validate request metadata", sl.Err(err))

			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.ValidationErrors(validateErr))
			return
		}

		log.Info("request metadata decoded")

		session_id, ok := r.Context().Value("session_uuid").(uuid.UUID)
		if !ok {
			log.Error("failed to get session uuid")

			render.Status(r, http.StatusUnauthorized)
			render.JSON(w, r, response.Error("unauthorized"))
			return
		}

		events := make([]service.AnalyticsEvent, 0, len(eventsRequest.Events))

		for _, event := range eventsRequest.Events {
			event_id, err := uuid.Parse(event.EventId)
			if err != nil {
				log.Error("failed to decode event uuid", sl.Err(err))

				render.Status(r, http.StatusBadRequest)
				render.JSON(w, r, response.Error("invalid event uuid"))
				return
			}

			occured_at := time.UnixMilli(event.OccuredAt)

			events = append(events, service.AnalyticsEvent{
				EventId:       event_id,
				EventType:     event.EventType,
				SessionId:     session_id,
				OccuredAt:     occured_at,
				SchemaVersion: event.SchemaVersion,
				Payload:       event.Payload,
			})
		}

		err := analyticsService.CreateEvents(r.Context(), events)

		if err != nil {
			log.Error("failed to save events", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("internal error"))
			return
		}

		log.Info("saved events", slog.Any("count", len(events)))

		render.Status(r, http.StatusCreated)
		render.JSON(w, r, response.OK())
	}
}
