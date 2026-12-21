package main

import (
	"context"
	"expvar"
	"flag"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/codercollo/lumet/internal/data"
	"github.com/codercollo/lumet/internal/mailer"
	"github.com/jackc/pgx/v5/pgxpool"
)

var version = "dev"

type config struct {
	port int
	env  string
	db   struct {
		dsn string
	}
	smtp struct {
		host     string
		port     int
		username string
		password string
		sender   string
	}
	uploadsDir string
	devtools   bool
}

type application struct {
	config config
	logger *slog.Logger
	models data.Models
	mailer *mailer.Mailer
	wg     sync.WaitGroup
}

func main() {
	var cfg config
	flag.IntVar(&cfg.port, "port", 4000, "API server port")
	flag.StringVar(&cfg.env, "env", envOrDefault("APP_ENV", "development"), "Environment")
	flag.StringVar(&cfg.db.dsn, "db-dsn", os.Getenv("DB_DSN"), "PostgreSQL DSN")
	flag.StringVar(&cfg.smtp.host, "smtp-host", envOrDefault("SMTP_HOST", "localhost"), "SMTP host")
	flag.IntVar(&cfg.smtp.port, "smtp-port", 1025, "SMTP port")
	flag.StringVar(&cfg.smtp.username, "smtp-username", os.Getenv("SMTP_USERNAME"), "SMTP username")
	flag.StringVar(&cfg.smtp.password, "smtp-password", os.Getenv("SMTP_PASSWORD"), "SMTP password")
	flag.StringVar(&cfg.smtp.sender, "smtp-sender", envOrDefault("SMTP_SENDER", "Lumet <no-reply@lumet.local>"), "SMTP sender")
	flag.StringVar(&cfg.uploadsDir, "uploads-dir", envOrDefault("UPLOADS_DIR", "/data/uploads"), "Uploads directory")
	flag.BoolVar(&cfg.devtools, "devtools", os.Getenv("DEVTOOLS") == "true", "Enable devtools")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if cfg.devtools && cfg.env == "production" {
		logger.Error("refusing to start with DEVTOOLS=true in production")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.db.dsn)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	ml, err := mailer.New(cfg.smtp.host, cfg.smtp.port, cfg.smtp.username, cfg.smtp.password, cfg.smtp.sender)
	if err != nil {
		logger.Error("mailer init failed", "err", err)
		os.Exit(1)
	}

	expvar.NewString("version").Set(version)
	app := &application{
		config: cfg,
		logger: logger,
		models: data.NewModels(pool),
		mailer: ml,
	}

	if err := app.serve(); err != nil {
		logger.Error("server error", "err", err)
		os.Exit(1)
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
