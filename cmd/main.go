package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/handler"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
	"github.com/ardhisparahita/cinema-booking-api/internal/routes"
	"github.com/ardhisparahita/cinema-booking-api/internal/seeders"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
	"github.com/ardhisparahita/cinema-booking-api/internal/worker"
	appMiddleware "github.com/ardhisparahita/cinema-booking-api/middleware"
	"github.com/ardhisparahita/cinema-booking-api/pkg/config"
	"github.com/ardhisparahita/cinema-booking-api/pkg/database"
	"github.com/ardhisparahita/cinema-booking-api/pkg/jwt"
	"github.com/ardhisparahita/cinema-booking-api/pkg/logger"
	"github.com/ardhisparahita/cinema-booking-api/pkg/telemetry"
	"github.com/ardhisparahita/cinema-booking-api/pkg/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"

	recoverer "github.com/gofiber/fiber/v3/middleware/recover"

	redisstore "github.com/ardhisparahita/cinema-booking-api/pkg/redis"
	fiberotel "github.com/gofiber/contrib/v3/otel"
	fiberprometheus "github.com/gofiber/contrib/v3/prometheus"
)

func main() {
	appLogger := logger.New()
	slog.SetDefault(appLogger)

	config.LoadEnv()

	otelServiceName := os.Getenv("OTEL_SERVICE_NAME")
	if otelServiceName == "" {
		otelServiceName = "cinema-booking-api"
	}

	otelEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "127.0.0.1:4317"
	}

	otelShutdown, err := telemetry.InitTracer(
		context.Background(),
		otelServiceName,
		otelEndpoint,
	)
	if err != nil {
		appLogger.Error(
			"failed to initialize OpenTelemetry",
			"error", err,
		)
		os.Exit(1)
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := otelShutdown(shutdownCtx); err != nil {
			appLogger.Error(
				"failed to shutdown Opentelemetry",
				"error", err,
			)
		}
	}()

	appLogger.Info(
		"OpenTelemetry initialized",
		"service", otelServiceName,
		"endpoint", otelEndpoint,
	)

	appLogger.Info("application starting")

	db, err := database.ConnectDB()

	if err != nil {
		appLogger.Error(
			"failed to connect database",
			"error", err,
		)
		os.Exit(1)
	}

	defer func() {
		sqlDB, err := db.DB()
		if err != nil {
			return
		}

		if err := sqlDB.Close(); err != nil {
			appLogger.Error(
				"failed to close database",
				"error", err,
			)
		}
	}()

	if err := db.Use(otelgorm.NewPlugin()); err != nil {
		appLogger.Error(
			"failed to initialize GORM OpenTelemetry plugin",
			"error", err,
		)
		os.Exit(1)
	}

	if err := seeders.SeedAdmin(db); err != nil {
		appLogger.Error(
			"failed to run admin seeder",
			"error", err,
		)
		os.Exit(1)
	}

	accessMinutes, err := strconv.Atoi(os.Getenv("ACCESS_TOKEN_MINUTES"))
	if err != nil {
		appLogger.Error(
			"invalid ACCESS_TOKEN_MINUTES",
			"error", err,
		)
		os.Exit(1)
	}

	refreshDays, err := strconv.Atoi(os.Getenv("REFRESH_TOKEN_DAYS"))
	if err != nil {
		appLogger.Error(
			"invalid REFRESH_TOKEN_DAYS",
			"error", err,
		)
		os.Exit(1)
	}

	seatLockMinutes, err := strconv.Atoi(os.Getenv("SEAT_LOCK_MINUTES"))
	if err != nil {
		appLogger.Error(
			"invalid SEAT_LOCK_MINUTES",
			"error", err,
		)
		os.Exit(1)
	}

	if err := config.ValidateJWT(os.Getenv("JWT_SECRET"), os.Getenv("JWT_ISSUER")); err != nil {
		appLogger.Error(
			"invalid JWT configuration",
			"error", err,
		)
		os.Exit(1)
	}

	jwtManager := jwt.NewManager(
		os.Getenv("JWT_SECRET"),
		os.Getenv("JWT_ISSUER"),
	)

	accessTTL := time.Duration(accessMinutes) * time.Minute
	refreshTTL := time.Duration(refreshDays) * 24 * time.Hour
	seatLockTTL := time.Duration(seatLockMinutes) * time.Minute

	redisDB, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
		appLogger.Error(
			"invalid REDIS_DB",
			"error", err,
		)
		os.Exit(1)
	}

	redisClient, err := redisstore.NewClient(
		os.Getenv("REDIS_ADDR"),
		os.Getenv("REDIS_PASSWORD"),
		redisDB,
	)

	if err != nil {
		appLogger.Error(
			"failed to connect redis",
			"error", err,
			"address", os.Getenv("REDIS_ADDR"),
		)
		os.Exit(1)
	}

	if err := redisotel.InstrumentTracing(redisClient); err != nil {
		appLogger.Error(
			"failed to initialize Redis OpenTelemtry tracing",
			"error", err,
		)
		os.Exit(1)
	}

	defer redisClient.Close()

	seatLocker := redisstore.NewSeatLocker(redisClient)
	appLogger.Info(
		"redis connected",
		"address", os.Getenv("REDIS_ADDR"),
		"db", redisDB,
	)

	healthHandler := handler.NewHealthHandler(db, redisClient)

	app := fiber.New(fiber.Config{
		ErrorHandler: utils.ErrorHandler,
		BodyLimit:    1 << 20, // 1 MiB; bawaan Fiber 4 MiB terlalu besar untuk API JSON ini
	})

	app.Use(recoverer.New())
	app.Use(requestid.New())

	corsOrigins := config.ParseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if len(corsOrigins) == 0 {
		appLogger.Warn("CORS_ALLOWED_ORIGINS is empty, browsers on other origins cannot call this API")
	}

	app.Use(appMiddleware.CORS(corsOrigins))

	authRateLimit := 10

	if raw := os.Getenv("AUTH_RATE_LIMIT_PER_MINUTE"); raw != "" {
		authRateLimit, err = strconv.Atoi(raw)
		if err != nil || authRateLimit < 1 {
			appLogger.Error(
				"invalid AUTH_RATE_LIMIT_PER_MINUTE",
				"value", raw,
				"error", err,
			)
			os.Exit(1)
		}
	}

	authLimiter := appMiddleware.RateLimit(authRateLimit, time.Minute)
	app.Use("/api/v1/auth/login", authLimiter)
	app.Use("/api/v1/auth/register", authLimiter)

	app.Use(fiberotel.Middleware(
		fiberotel.WithTraceResponseHeader("X-Trace-Id"),
	))

	app.Use(fiberprometheus.New(fiberprometheus.Config{
		ServiceName: "cinema-booking-api",
	}))

	app.Use(appMiddleware.RequestLogger(appLogger))

	app.Get("/livez", healthHandler.Liveness)
	app.Get("/readyz", healthHandler.Readiness)

	userRepo := repository.NewUserRepository(db)
	genreRepo := repository.NewGenreRepository(db)
	movieRepo := repository.NewMovieRepository(db)
	theaterRepo := repository.NewTheaterRepository(db)
	studioRepo := repository.NewStudioRepository(db)
	seatRepo := repository.NewSeatRepository(db)
	showtimeRepo := repository.NewShowtimeRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	authService := service.NewAuthService(
		userRepo,
		*jwtManager,
		accessTTL,
		refreshTTL,
	)
	userService := service.NewUserService(userRepo)
	genreService := service.NewGenreService(genreRepo)
	movieService := service.NewMovieService(movieRepo, db)
	theaterService := service.NewTheaterService(theaterRepo)
	studioService := service.NewStudioService(studioRepo, theaterRepo)
	seatService := service.NewSeatService(seatRepo, studioRepo)
	showtimeService := service.NewShowtimeService(showtimeRepo, movieRepo, studioRepo)
	seatAvailabilityService := service.NewSeatAvailabilityService(showtimeRepo, seatRepo, bookingRepo, seatLocker)
	bookingService := service.NewBookingService(bookingRepo, showtimeRepo, seatRepo, db, seatLocker, seatLockTTL)
	bookingExpiryWorker := worker.NewBookingExpiryWorker(bookingService, 1*time.Minute)
	paymentService := service.NewPaymentService(paymentRepo, bookingRepo, db, seatLocker)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	genreHandler := handler.NewGenreHandler(genreService)
	movieHandler := handler.NewMovieHandler(movieService)
	theaterHandler := handler.NewTheaterHandler(theaterService)
	studioHandler := handler.NewStudioHandler(studioService)
	seatHandler := handler.NewSeatHandler(seatService)
	showtimeHandler := handler.NewShowtimeHandler(showtimeService)
	showtimeSeatHandler := handler.NewShowtimeSeatHandler(seatAvailabilityService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	paymentHandler := handler.NewPaymentHandler(paymentService)

	routes.SetupRoutes(
		app,
		authHandler,
		userHandler,
		jwtManager,
		genreHandler,
		movieHandler,
		theaterHandler,
		studioHandler,
		seatHandler,
		showtimeHandler,
		bookingHandler,
		paymentHandler,
		showtimeSeatHandler,
	)

	port, err := config.ParsePort(os.Getenv("PORT"))
	if err != nil {
		appLogger.Error(
			"invalid PORT",
			"error", err,
		)
		os.Exit(1)
	}

	// ctx dibatalkan saat menerima Ctrl+C atau SIGTERM, lalu server dan worker berhenti rapi.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	workerDone := make(chan struct{})

	go func() {
		defer close(workerDone)
		bookingExpiryWorker.Start(ctx)
	}()

	app.Hooks().OnPostShutdown(func(err error) error {
		if err != nil {
			appLogger.Error(
				"http server did not shut down cleanly",
				"error", err,
			)

			return nil
		}

		appLogger.Info("http server stopped, no longer accepting requests")

		return nil
	})

	appLogger.Info(
		"server starting",
		"address", port,
	)

	if err := app.Listen(":"+port, fiber.ListenConfig{
		GracefulContext: ctx,
		ShutdownTimeout: 10 * time.Second,
	}); err != nil && ctx.Err() == nil {
		appLogger.Error(
			"server stopped",
			"error", err,
		)
		os.Exit(1)
	}

	stop()

	appLogger.Info("shutting down: waiting for the booking expiry worker")

	select {
	case <-workerDone:
	case <-time.After(10 * time.Second):
		appLogger.Warn("booking expiry worker did not stop in time")
	}

	appLogger.Info("shutdown complete")
}
