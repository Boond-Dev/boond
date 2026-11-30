package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr             string
	DatabaseURL      string
	PublicURL        *url.URL
	APIURL           *url.URL
	AppURL           *url.URL
	MediaURL         *url.URL
	PageDomain       string
	CookieName       string
	CookieDomain     string
	CookieSameSite   string
	SecureCookies    bool
	SessionTTL       time.Duration
	AllowedOrigins   []string
	JWTSecret        []byte
	JWTDoneURIs      []string
	AutoConfirmEmail bool
	BootstrapEmail   string
	BootstrapUser    string
	BootstrapPass    string
	MigrateOnStart   bool
	MaxBodyBytes     int64
	MaxUploadBytes   int64
	UserQuotaBytes   int64
	RateLimitPerMin  int
	LinkCacheMaxSize int64
	ExportMaxBytes   int64
	ArchiveMaxBytes  int64
	StoragePath      string
	SMTPHost         string
	SMTPPort         int
	SMTPUsername     string
	SMTPPassword     string
	SMTPFrom         string
	SMTPImplicitTLS  bool
	SMTPStartTLS     bool
	AutoBackup       bool
	BackupInterval   time.Duration
	BackupRetention  int
	S3Enabled        bool
	S3Endpoint       string
	S3Region         string
	S3Bucket         string
	S3Prefix         string
	S3AccessKey      string
	S3SecretKey      string
	S3PathStyle      bool
	S3SSE            string
	RenderURL        string
}

func Load() (Config, error) {
	public, err := envURL("BOOND_PUBLIC_URL", "http://localhost:8080")
	if err != nil {
		return Config{}, err
	}
	api, err := envURL("BOOND_API_URL", public.String())
	if err != nil {
		return Config{}, err
	}
	app, err := envURL("BOOND_APP_URL", public.String())
	if err != nil {
		return Config{}, err
	}
	media, err := envURL("BOOND_MEDIA_URL", strings.TrimRight(public.String(), "/")+"/media")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Addr:             env("BOOND_ADDR", ":8080"),
		DatabaseURL:      env("BOOND_DATABASE_URL", "postgres://boond:boond@localhost:5432/boond?sslmode=disable"),
		PublicURL:        public,
		APIURL:           api,
		AppURL:           app,
		MediaURL:         media,
		PageDomain:       env("BOOND_PUBLIC_PAGE_DOMAIN", public.Hostname()),
		CookieName:       env("BOOND_COOKIE_NAME", "boond_session"),
		CookieDomain:     os.Getenv("BOOND_COOKIE_DOMAIN"),
		CookieSameSite:   env("BOOND_COOKIE_SAMESITE", "lax"),
		SessionTTL:       envDuration("BOOND_SESSION_TTL", 30*24*time.Hour),
		AllowedOrigins:   envList("BOOND_ALLOWED_ORIGINS", []string{public.Scheme + "://" + public.Host, api.Scheme + "://" + api.Host, app.Scheme + "://" + app.Host}),
		JWTDoneURIs:      envList("BOOND_JWT_DONE_URIS", []string{app.Scheme + "://" + app.Host, public.Scheme + "://" + public.Host}),
		AutoConfirmEmail: envBool("BOOND_AUTO_CONFIRM_EMAIL", true),
		BootstrapEmail:   os.Getenv("BOOND_BOOTSTRAP_EMAIL"),
		BootstrapUser:    env("BOOND_BOOTSTRAP_USER", "admin"),
		BootstrapPass:    os.Getenv("BOOND_BOOTSTRAP_PASSWORD"),
		MigrateOnStart:   envBool("BOOND_MIGRATE_ON_START", true),
		MaxBodyBytes:     envInt64("BOOND_MAX_BODY_BYTES", 32<<20),
		MaxUploadBytes:   envInt64("BOOND_MAX_UPLOAD_BYTES", 300<<20),
		UserQuotaBytes:   envInt64("BOOND_USER_QUOTA_BYTES", 100<<30),
		RateLimitPerMin:  int(envInt64("BOOND_RATE_LIMIT_PER_MIN", 600)),
		LinkCacheMaxSize: envInt64("BOOND_LINKS_MAX_BYTES", 64<<20),
		ExportMaxBytes:   envInt64("BOOND_EXPORT_MAX_BYTES", 256<<20),
		ArchiveMaxBytes:  envInt64("BOOND_ARCHIVE_MAX_BYTES", 70<<20),
		StoragePath:      env("BOOND_STORAGE_PATH", "./data/media"),
		SMTPHost:         os.Getenv("BOOND_SMTP_HOST"),
		SMTPPort:         int(envInt64("BOOND_SMTP_PORT", 0)),
		SMTPUsername:     os.Getenv("BOOND_SMTP_USERNAME"),
		SMTPPassword:     os.Getenv("BOOND_SMTP_PASSWORD"),
		SMTPFrom:         env("BOOND_SMTP_FROM", "Boond <no-reply@localhost>"),
		SMTPImplicitTLS:  envBool("BOOND_SMTP_IMPLICIT_TLS", false),
		SMTPStartTLS:     envBool("BOOND_SMTP_STARTTLS", true),
		AutoBackup:       envBool("BOOND_AUTO_BACKUP", false),
		BackupInterval:   envDuration("BOOND_BACKUP_INTERVAL", 24*time.Hour),
		BackupRetention:  int(envInt64("BOOND_BACKUP_RETENTION", 30)),
		S3Enabled:        envBool("BOOND_S3_ENABLED", false),
		S3Endpoint:       os.Getenv("BOOND_S3_ENDPOINT"),
		S3Region:         env("BOOND_S3_REGION", "us-east-1"),
		S3Bucket:         os.Getenv("BOOND_S3_BUCKET"),
		S3Prefix:         env("BOOND_S3_PREFIX", "boond-backups"),
		S3AccessKey:      os.Getenv("BOOND_S3_ACCESS_KEY"),
		S3SecretKey:      os.Getenv("BOOND_S3_SECRET_KEY"),
		S3PathStyle:      envBool("BOOND_S3_PATH_STYLE", true),
		S3SSE:            os.Getenv("BOOND_S3_SSE"),
		RenderURL:        os.Getenv("BOOND_RENDER_URL"),
	}
	cfg.SecureCookies = envBool("BOOND_SECURE_COOKIES", public.Scheme == "https")

	if v := os.Getenv("BOOND_JWT_SECRET"); v != "" {
		cfg.JWTSecret = []byte(v)
	} else {
		secret := make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return Config{}, err
		}
		cfg.JWTSecret = secret
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("BOOND_DATABASE_URL is required")
	}
	if cfg.SessionTTL <= 0 {
		return Config{}, errors.New("BOOND_SESSION_TTL must be positive")
	}
	if cfg.MaxBodyBytes <= 0 {
		return Config{}, errors.New("BOOND_MAX_BODY_BYTES must be positive")
	}
	if cfg.MaxUploadBytes > cfg.UserQuotaBytes {
		return Config{}, fmt.Errorf("BOOND_MAX_UPLOAD_BYTES (%d) exceeds BOOND_USER_QUOTA_BYTES (%d)", cfg.MaxUploadBytes, cfg.UserQuotaBytes)
	}
	if len(cfg.AllowedOrigins) == 0 {
		return Config{}, errors.New("BOOND_ALLOWED_ORIGINS must not be empty")
	}
	if cfg.BackupInterval <= 0 {
		return Config{}, errors.New("BOOND_BACKUP_INTERVAL must be positive")
	}
	if cfg.BackupRetention < 1 {
		return Config{}, errors.New("BOOND_BACKUP_RETENTION must be at least 1")
	}
	if cfg.S3Enabled {
		if cfg.S3Bucket == "" || cfg.S3AccessKey == "" || cfg.S3SecretKey == "" {
			return Config{}, errors.New("BOOND_S3_BUCKET, BOOND_S3_ACCESS_KEY, and BOOND_S3_SECRET_KEY are required when S3 is enabled")
		}
	}
	return cfg, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envURL(key, def string) (*url.URL, error) {
	raw := env(key, def)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%s must be an absolute URL, got %q", key, raw)
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return u, nil
}

func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func envInt64(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}

func envList(key string, def []string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func RandomSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
