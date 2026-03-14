package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/linkshortner/internal/cache/lfu"
	"github.com/linkshortner/internal/config"
	"github.com/linkshortner/internal/cron"
	"github.com/linkshortner/internal/handler"
	"github.com/linkshortner/internal/logging"
	"github.com/linkshortner/internal/middleware"
	"github.com/linkshortner/internal/service"
	"github.com/linkshortner/internal/store"
	"github.com/linkshortner/internal/store/sqlite"
	"go.uber.org/zap"
)

func main() {
	if err := config.Load(); err != nil {
		log.Fatal(err)
	}
	cfg := config.Get()
	if err := logging.Init(cfg.Logging); err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := logging.Sync(); err != nil {
			log.Printf("error syncing logger: %v", err)
		}
	}()

	ensureDataDirs(cfg)
	store := mustNewStore(cfg.Store.DBPath)
	defer store.Close()

	cache := lfu.New(cfg.Cache.UpperBound, cfg.Cache.LowerBound)
	svc := service.New(store, cache)
	killSwitch := middleware.NewKillSwitch(cfg.KillSwitch.On)
	limiters := newRateLimiters(cfg)

	mux := http.NewServeMux()
	registerRoutes(mux, cfg, limiters, svc, killSwitch)

	stopBackgroundJobs := startBackgroundJobs(cfg)
	defer stopBackgroundJobs()

	handler := middleware.GlobalRateLimit(limiters.global, middleware.KillSwitchMiddleware(killSwitch, "/kill", mux))
	addr := ":" + cfg.Server.Port
	logging.L().Info("server listening", zap.String("addr", addr))
	if err := http.ListenAndServe(addr, handler); err != nil {
		logging.L().Error("server failed", zap.Error(err))
		log.Fatal(err)
	}
}

func ensureDataDirs(cfg *config.Config) {
	if err := os.MkdirAll(filepath.Dir(cfg.Store.DBPath), 0755); err != nil {
		log.Fatal(err)
	}
}

func mustNewStore(dbPath string) store.Store {
	s, err := sqlite.New(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	return s
}

type rateLimiters struct {
	global     *middleware.RateLimiter
	redirect   *middleware.RateLimiter
	create     *middleware.RateLimiter
	killSwitch *middleware.RateLimiter
}

func newRateLimiters(cfg *config.Config) *rateLimiters {
	return &rateLimiters{
		global:     middleware.NewRateLimiter(cfg.RateLimit.GlobalRPM, cfg.RateLimit.GlobalBurst),
		redirect:   middleware.NewRateLimiter(cfg.RateLimit.RedirectRPM, cfg.RateLimit.RedirectBurst),
		create:     middleware.NewRateLimiter(cfg.RateLimit.CreateRPM, cfg.RateLimit.CreateBurst),
		killSwitch: middleware.NewRateLimiter(cfg.RateLimit.KillSwitchRPM, cfg.RateLimit.KillSwitchBurst),
	}
}

func registerRoutes(
	mux *http.ServeMux,
	cfg *config.Config,
	limiters *rateLimiters,
	svc *service.Shortener,
	killSwitch *middleware.KillSwitch,
) {
	if cfg.Endpoints.KillSwitchEnabled {
		mux.HandleFunc("/kill", middleware.RateLimit(limiters.killSwitch, middleware.Auth(handler.Kill(killSwitch))))
	}
	if cfg.Endpoints.CreateEnabled {
		mux.HandleFunc("/new", middleware.RateLimit(limiters.create, middleware.Auth(handler.Create(svc))))
	}
	if cfg.Endpoints.RedirectEnabled {
		mux.HandleFunc("/", middleware.RateLimit(limiters.redirect, handler.Redirect(svc)))
	}
}

func startBackgroundJobs(cfg *config.Config) (stopFunc func()) {
	var stopBackup func()
	var err error

	if cfg.S3Backup.Enabled && cfg.S3Backup.Bucket != "" {
		stopBackup, err = cron.StartS3Backup(cfg.S3Backup.Bucket, cfg.S3Backup.KeyPrefix, cfg.S3Backup.DBPath, cfg.S3Backup.CronExpr)
		if err != nil {
			logging.L().Error("failed to start s3 backup cron", zap.Error(err))
		} else {
			logging.L().Info(
				"s3 backup cron started",
				zap.String("bucket", cfg.S3Backup.Bucket),
				zap.String("key_prefix", cfg.S3Backup.KeyPrefix),
				zap.String("cron", cfg.S3Backup.CronExpr),
			)
		}
	}

	return func() {
		if stopBackup != nil {
			stopBackup()
		}
	}
}
