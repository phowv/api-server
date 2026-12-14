package view

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"photo-viewer-server/internal/lib/api/response"
	"photo-viewer-server/internal/lib/logger/sl"
	"photo-viewer-server/internal/service"
	"photo-viewer-server/internal/storage"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
	DefaultSkip  = 0
)

type PhotosResponse struct {
	Photos []service.PhotoInfo `json:"photos"`
	Total  int                 `json:"total"`
	Skip   int                 `json:"skip"`
	Limit  int                 `json:"limit"`
}

func parsePagination(r *http.Request) (limit, skip int, err error) {
	limit = DefaultLimit
	skip = DefaultSkip

	query := r.URL.Query()

	if value := query.Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)

		if err != nil || limit <= 0 || limit > MaxLimit {
			return 0, 0, errors.New("invalid limit")
		}
	}

	if value := query.Get("skip"); value != "" {
		skip, err = strconv.Atoi(value)

		if err != nil || skip < 0 {
			return 0, 0, errors.New("invalid skip")
		}
	}

	return limit, skip, nil
}

// ViewPhotos lists public photos with pagination.
//
//	@Summary		List photos
//	@Tags			photos
//	@Produce		json
//	@Param			owner_login	query		string	false	"Owner login; without the param — all public photos"
//	@Param			limit		query		int		false	"Number of photos per page"	default(20)	minimum(1)	maximum(100)
//	@Param			skip		query		int		false	"Number of photos to skip"	default(0)	minimum(0)
//	@Success		200			{object}	PhotosResponse
//	@Failure		400			{object}	response.Response	"invalid pagination parameters"
//	@Failure		404			{object}	response.Response	"owner not found"
//	@Failure		500			{object}	response.Response	"internal error"
//	@Router			/photos [get]
func ViewPhotos(lg *slog.Logger, photoService *service.PhotoService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := lg.With(
			slog.String("op", "handlers.view.ViewPhotos"),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		limit, skip, err := parsePagination(r)
		if err != nil {
			render.Status(r, http.StatusBadRequest)
			render.JSON(w, r, response.Error(err.Error()))
			return
		}

		ownerLogin := r.URL.Query().Get("owner_login")

		photos, total, err := photoService.GetPhotos(r.Context(), ownerLogin, limit, skip)

		if err != nil {
			if errors.Is(err, storage.ErrUserNotFound) {
				render.Status(r, http.StatusNotFound)
				render.JSON(w, r, response.Error("owner not found"))
				return
			}

			log.Error("error get photos", sl.Err(err))

			render.Status(r, http.StatusInternalServerError)
			render.JSON(w, r, response.Error("internal error"))
			return
		}

		if photos == nil {
			photos = []service.PhotoInfo{}
		}

		log.Info(
			"success get photos",
			slog.Int("length", len(photos)),
			slog.Int("total", total),
			slog.Int("skip", skip),
			slog.Int("limit", limit),
		)

		render.JSON(w, r, PhotosResponse{
			Photos: photos,
			Total:  total,
			Skip:   skip,
			Limit:  limit,
		})
	}
}
