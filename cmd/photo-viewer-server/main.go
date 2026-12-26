// @title Photo Viewer API
// @version dev
// @BasePath /api/v1
// @schemes     http
//
// @securityDefinitions.apiKey BearerAuth
// @in           header
// @name         Authorization
// @description  Format: "Bearer <access_token>"
package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	_ "photo-viewer-server/docs"
	"photo-viewer-server/internal/client/recommendations"
	"photo-viewer-server/internal/config"
	"photo-viewer-server/internal/http-server/handlers/auth"
	"photo-viewer-server/internal/http-server/handlers/url/create"
	"photo-viewer-server/internal/http-server/handlers/url/healthcheck"
	"photo-viewer-server/internal/http-server/handlers/url/remove"
	"photo-viewer-server/internal/http-server/handlers/url/update"
	"photo-viewer-server/internal/http-server/handlers/url/upload"
	"photo-viewer-server/internal/http-server/handlers/url/view"
	adminmw "photo-viewer-server/internal/http-server/middleware/admin-mw"
	emptytokenmw "photo-viewer-server/internal/http-server/middleware/empty-token-mw"
	jwtmiddleware "photo-viewer-server/internal/http-server/middleware/jwt-middleware"
	mwlogger "photo-viewer-server/internal/http-server/middleware/mw-logger"
	omitemptyjwtmw "photo-viewer-server/internal/http-server/middleware/omitempty-jwt-mw"
	ratelimitmw "photo-viewer-server/internal/http-server/middleware/rate-limit-mw"
	libauth "photo-viewer-server/internal/lib/auth"
	"photo-viewer-server/internal/lib/image"
	"photo-viewer-server/internal/lib/logger/sl"
	"photo-viewer-server/internal/lib/mail"
	ratelimiter "photo-viewer-server/internal/lib/rate-limiter"
	"photo-viewer-server/internal/lib/signer"
	"photo-viewer-server/internal/lib/validatorx"
	"photo-viewer-server/internal/realtime"
	"photo-viewer-server/internal/service"
	"photo-viewer-server/internal/storage/minio"
	"photo-viewer-server/internal/storage/postrgesql"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	swagger "github.com/swaggo/http-swagger"
)

func main() {
	cfg := config.MustLoad()

	isDevEnv := cfg.AppEnv == config.AppEnvDev
	authConfig := &libauth.AuthConfig{
		IsDevEnv:          isDevEnv,
		JwtAccessExpires:  cfg.JwtAccessExpires,
		JwtRefreshExpires: cfg.JwtRefreshExpires,
	}

	log := setupLogger(cfg.AppEnv)

	log.Info("photo viewer server started", slog.String("env", cfg.AppEnv))
	log.Debug("debug messages are enabled")
	log.Debug("storage configuration",
		slog.String("db_host", cfg.DatabaseHost), slog.Int("db_port", cfg.DatabasePort),
		slog.String("storage_host", cfg.StorageHost), slog.Int("storage_port", cfg.StoragePort),
	)

	metadataStorage, err := postrgesql.New(
		cfg.DatabaseHost, cfg.DatabasePort, cfg.DatabaseName, cfg.DatabaseUser, cfg.DatabasePassword,
	)

	if err != nil {
		log.Error("failed init postrgesql", sl.Err(err))
		os.Exit(1)
	}

	analyticsDataStorage, err := postrgesql.New(
		cfg.DatabaseHost, cfg.DatabasePort, cfg.AnalyticsDatabaseName, cfg.AnalyticsDatabaseUser, cfg.AnalyticsDatabasePassword,
	)
	if err != nil {
		log.Error("failed init analytics connection postrgesql", sl.Err(err))
		os.Exit(1)
	}

	photoRepository := postrgesql.NewPhotoRepository(metadataStorage)
	userRepository := postrgesql.NewUserRepository(metadataStorage)
	authRepository := postrgesql.NewAuthReposotory(metadataStorage)
	accessRepo := postrgesql.NewAccessReposotory(metadataStorage)
	collectionRepo := postrgesql.NewCollectionRepository(metadataStorage)
	txManager := postrgesql.NewTransactionManager(metadataStorage)

	analyticsEventsRepo := postrgesql.NewEventRepository(analyticsDataStorage)
	analyticsTxManager := postrgesql.NewTransactionManager(analyticsDataStorage)

	storage, err := minio.New(cfg.StorageHost, cfg.StoragePort, cfg.StorageUser, cfg.StoragePassword, false)
	if err != nil {
		log.Error("failed init minio storage", sl.Err(err))
		os.Exit(1)
	}

	recommendationClient, err := recommendations.NewClient(
		cfg.RecommendationsAddr,
		cfg.RecommendationsTimeout,
	)
	if err != nil {
		log.Error("failed to connect to recommendations service", sl.Err(err))
		os.Exit(1)
	}

	defer recommendationClient.Close()

	hostPort := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))

	hub := realtime.NewHub(cfg.FrontendOrigin)

	validator := validatorx.NewValidator()

	keySigner := signer.NewKeySigner(cfg.KeySignerSecret, cfg.FileAccessExpires)

	image.Initialize()

	imageProcessor := image.NewProcessor()

	analyticsService := service.NewAnalyticsService(log, analyticsTxManager, analyticsEventsRepo)

	photoService := service.NewPhotoService(log, photoRepository, storage, cfg.PhotosBucketName, userRepository, &imageProcessor, txManager, accessRepo, hub, keySigner, recommendationClient)

	tagService := service.NewTagService(log, photoRepository, txManager)

	mailService := mail.NewMailService(cfg)

	userService := service.NewUserService(
		log,
		&mailService,
		userRepository,
		authRepository,
		authRepository,
		staticVerificationCodeGenerator(cfg.VerificationCode),
		storage,
		cfg.InitialPhotosQuota,
		txManager,
	)

	collectionService := service.NewCollectionService(
		log,
		collectionRepo,
		userRepository,
		txManager,
		accessRepo,
		keySigner,
		photoRepository,
	)

	adminService := service.NewAdminService(
		log,
		userRepository,
		txManager,
	)

	healthcheckService := service.NewHealthcheckService([]service.Healthchecker{storage, metadataStorage})

	authRateLimit := 5
	if isDevEnv {
		authRateLimit = 100
	}

	rateLimits := map[string]ratelimitmw.RateLimit{
		"/api/v1/auth/login":    {Limit: authRateLimit, Window: time.Minute},
		"/api/v1/auth/register": {Limit: authRateLimit, Window: time.Minute},
		"/api/v1/auth/refresh":  {Limit: authRateLimit, Window: time.Minute},
		"/api/v1/auth/verify":   {Limit: authRateLimit, Window: time.Minute},
	}

	rateLimiter := ratelimiter.NewInMemoryRateLimiter()

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(mwlogger.New(log))
	router.Use(middleware.Recoverer)
	router.Use(middleware.RealIP)
	router.Use(middleware.URLFormat)
	router.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			return true
		},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	if isDevEnv {
		swagUrlBuilder := strings.Builder{}
		swagUrlBuilder.WriteString("http://")
		swagUrlBuilder.WriteString(cfg.Host)
		swagUrlBuilder.WriteByte(':')
		swagUrlBuilder.WriteString(strconv.Itoa(cfg.Port))
		swagUrlBuilder.WriteString("/swagger/doc.json")

		router.Get("/swagger/*", swagger.Handler(
			swagger.URL(swagUrlBuilder.String()),
		))
	}

	router.Get("/ws", hub.ServeWS)

	router.Route("/api/v1", func(apiv1Router chi.Router) {
		apiv1Router.Group(func(r chi.Router) {
			r.Get("/health", healthcheck.Healthcheck(log, healthcheckService))

			r.Get("/tags", view.ViewTags(log, tagService))
		})

		apiv1Router.Group(func(r chi.Router) {
			r.Use(emptytokenmw.New(cfg.JwtAccessSecret))
			r.Use(ratelimitmw.New(log, rateLimiter, rateLimits))

			r.Post("/auth/register", auth.RegisterUser(log, validator, userService))
			r.Post("/auth/login", auth.LoginUser(log, validator, "/api/v1", cfg.JwtAccessSecret, cfg.JwtRefreshSecret, userService, authConfig))
			r.Post("/auth/refresh", auth.RefreshUser(log, "/api/v1", cfg.JwtAccessSecret, cfg.JwtRefreshSecret, userService, authConfig))
			r.Post("/auth/verify", auth.VerifyUser(log, validator, userService))
		})

		apiv1Router.Group(func(r chi.Router) {
			r.Use(omitemptyjwtmw.New(cfg.JwtAccessSecret))

			r.Get("/photos", view.ViewPhotos(log, photoService))
			r.Get("/photo/{photo_uuid}/file", view.ViewPhoto(log, photoService))
			r.Get("/photo/{photo_uuid}", view.ViewPhotoInfo(log, photoService))

			r.Get("/collections", view.ViewCollections(log, collectionService))
			r.Get("/collection/{collection_uuid}", view.ViewCollection(log, collectionService))
		})

		apiv1Router.Group(func(r chi.Router) {
			r.Use(jwtmiddleware.New(cfg.JwtAccessSecret))

			r.Get("/auth/me", auth.GetMe(log, userService))
			r.Post("/auth/logout", auth.LogoutUser(log, userService))

			r.Post("/analytics/events", upload.UploadEvents(log, validator, analyticsService))

			r.Get("/me/photos", view.ViewSelfPhotos(log, photoService))
			r.Get("/me/collections", view.ViewSelfCollections(log, collectionService))

			r.Post("/photo/{photo_uuid}/like", update.LikePhoto(log, photoService))
			r.Delete("/photo/{photo_uuid}/like", update.UnlikePhoto(log, photoService))

			r.Post("/photos", upload.UploadPhoto(log, validator, photoService))
			r.Delete("/photo/{photo_uuid}", remove.RemovePhoto(log, photoService))
			r.Patch("/photo/{photo_uuid}", update.UpdatePhoto(log, photoService))

			r.Post("/photo/{photo_uuid}/secret", create.CreatePhotoAccessSecret(log, photoService))
			r.Delete("/photo/{photo_uuid}/secret", remove.RemovePhotoAccessSecret(log, photoService))

			r.Post("/tags", upload.UploadTag(log, validator, tagService))

			r.Post("/collections", upload.UploadCollection(log, validator, collectionService))
			r.Post("/collection/{collection_uuid}/photos", update.AddPhotoToCollection(log, collectionService))
			r.Delete("/collection/{collection_uuid}/photo/{photo_uuid}", update.RemovePhotoFromCollection(log, collectionService))
			r.Delete("/collection/{collection_uuid}", remove.RemoveCollection(log, collectionService))

			r.Post("/collection/{collection_uuid}/secret", create.CreateCollectionAccessSecret(log, collectionService))
			r.Delete("/collection/{collection_uuid}/secret", remove.RemoveCollectionAccessSecret(log, collectionService))
		})

		apiv1Router.Group(func(r chi.Router) {
			r.Use(adminmw.New(cfg.JwtAccessSecret))

			r.Get("/users", view.ViewUsers(log, adminService))
			r.Patch("/users/{user_uuid}", update.UpdateUser(log, adminService))
			r.Delete("/tags/{tag_uuid}", remove.RemoveTag(log, tagService))
		})
	})

	log.Info("starting server", slog.String("host", cfg.Host), slog.Int("port", cfg.Port))

	srv := &http.Server{
		Addr:         hostPort,
		Handler:      router,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
		IdleTimeout:  cfg.Timeout,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Error("failed to start server", sl.Err(err))
	}

	if err := srv.Shutdown(context.Background()); err != nil {
		log.Error("failed to stop server", sl.Err(err))
	}

	log.Info("server stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case config.AppEnvDev:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case config.AppEnvProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelWarn}),
		)
	}

	return log
}

func staticVerificationCodeGenerator(code string) func() (string, error) {
	return func() (string, error) {
		return code, nil
	}
}
