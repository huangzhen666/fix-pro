package config

import (
	"errors"
	"github.com/fixpro/server/internal/platform/logging"
	"os"
	"strconv"
	"strings"
	"time"
)

const DefaultAdminPassword = "12345678"

type Config struct {
	BookingSlotLimit      int
	Payment               Payment
	Logging               logging.Config
	WechatAppID           string
	WechatSecret          string
	CustomerOrgID         int64
	CustomerTTL           time.Duration
	MobileEncryptionKey   string
	MobileHashKey         string
	Env                   string
	HTTPAddr              string
	DBDSN                 string
	DBMaxOpen             int
	DBMaxIdle             int
	MediaDriver           string
	MediaLocalRoot        string
	MediaOSS              MediaOSS
	AdminUsername         string
	AdminPassword         string
	AdminBasicCompat      bool
	AdminCookieSecure     bool
	WorkerDevTokenEnabled bool
	CORSAllowedOrigins    []string
	ShutdownTimeout       time.Duration
}

func Load() (Config, error) {
	c := Config{
		WechatAppID: os.Getenv("WECHAT_MINI_APP_ID"), WechatSecret: os.Getenv("WECHAT_MINI_APP_SECRET"), CustomerOrgID: int64(envInt("CUSTOMER_DEFAULT_ORG_ID", 1)), CustomerTTL: 168 * time.Hour, MobileEncryptionKey: os.Getenv("CUSTOMER_MOBILE_ENCRYPTION_KEY"), MobileHashKey: os.Getenv("CUSTOMER_MOBILE_HASH_KEY"),
		Env: env("APP_ENV", "local"), HTTPAddr: env("HTTP_ADDR", ":8080"),
		DBDSN:     env("DB_DSN", "postgres://fixpro:fixpro-local@localhost:5433/fix_pro?sslmode=disable&timezone=UTC"),
		DBMaxOpen: envInt("DB_MAX_OPEN_CONNS", 20), DBMaxIdle: envInt("DB_MAX_IDLE_CONNS", 5),
		MediaDriver: env("MEDIA_DRIVER", "local"), MediaLocalRoot: env("MEDIA_LOCAL_ROOT", os.TempDir()+"/fixpro-media"),
		MediaOSS:      LoadMediaOSS(),
		AdminUsername: env("APP_ADMIN_USERNAME", "admin"), AdminPassword: strings.TrimSpace(os.Getenv("APP_ADMIN_PASSWORD")),
		AdminBasicCompat: envBool("APP_ADMIN_BASIC_COMPAT", false), AdminCookieSecure: envBool("APP_ADMIN_COOKIE_SECURE", false),
		WorkerDevTokenEnabled: envBool("WORKER_DEV_TOKEN_ENABLED", false),
		CORSAllowedOrigins:    split(env("CORS_ALLOWED_ORIGINS", "http://localhost:5173")), ShutdownTimeout: 15 * time.Second,
	}
	if c.Env == "local" && c.AdminPassword == "" {
		c.AdminPassword = DefaultAdminPassword
	}
	c.BookingSlotLimit = envInt("BOOKING_SLOT_LIMIT", 0)
	if c.BookingSlotLimit < 0 {
		return Config{}, errors.New("BOOKING_SLOT_LIMIT must be nonnegative")
	}
	c.Payment = Payment{MockEnabled: envBool("PAYMENT_MOCK_ENABLED", false), WechatEnabled: envBool("PAYMENT_WECHAT_ENABLED", false), CollectionPaused: envBool("PAYMENT_COLLECTION_PAUSED", false), OrderTTL: 15 * time.Minute, AppID: c.WechatAppID, MerchantID: os.Getenv("PAYMENT_MERCHANT_ID"), BridgeURL: os.Getenv("PAYMENT_BRIDGE_URL"), BridgeSecret: os.Getenv("PAYMENT_BRIDGE_SECRET"), TicketSecret: os.Getenv("PAYMENT_TICKET_SECRET"), CloudEnv: os.Getenv("PAYMENT_CLOUD_ENV"), CloudFunction: os.Getenv("PAYMENT_CLOUD_FUNCTION")}
	if v := os.Getenv("PAYMENT_ORDER_TTL"); v != "" {
		d, e := time.ParseDuration(v)
		if e != nil {
			return Config{}, e
		}
		c.Payment.OrderTTL = d
	}
	if e := c.Payment.Validate(c.Env, c.HTTPAddr); e != nil {
		return Config{}, e
	}
	var logErr error
	c.Logging, logErr = logging.Load(c.Env)
	if logErr != nil {
		return Config{}, logErr
	}
	if v := os.Getenv("CUSTOMER_SESSION_TTL"); v != "" {
		d, e := time.ParseDuration(v)
		if e != nil || d <= 0 {
			return Config{}, errors.New("invalid CUSTOMER_SESSION_TTL")
		}
		c.CustomerTTL = d
	}
	if c.DBDSN == "" {
		return Config{}, errors.New("DB_DSN is required")
	}
	if c.Env == "production" {
		if c.WechatAppID == "" || c.WechatSecret == "" || c.MobileEncryptionKey == "" || c.MobileHashKey == "" {
			return Config{}, errors.New("production customer login configuration required")
		}
		if c.AdminPassword == DefaultAdminPassword || c.AdminPassword == "change-me-in-production" {
			return Config{}, errors.New("production default admin password is forbidden")
		}
		if c.MediaDriver == "local" {
			return Config{}, errors.New("production local media driver is forbidden")
		}
		if strings.Contains(strings.ToLower(c.DBDSN), "sslmode=disable") {
			return Config{}, errors.New("production database TLS cannot be disabled")
		}
		if c.AdminBasicCompat {
			return Config{}, errors.New("production Basic Auth compatibility must be disabled")
		}
		if c.WorkerDevTokenEnabled {
			return Config{}, errors.New("production Worker development token must be disabled")
		}
		if !c.AdminCookieSecure {
			return Config{}, errors.New("production admin session cookie must be Secure")
		}
	}
	switch c.MediaDriver {
	case "local":
	case "oss":
		if err := c.MediaOSS.Validate(); err != nil {
			return Config{}, err
		}
	default:
		return Config{}, errors.New("MEDIA_DRIVER must be local or oss")
	}
	return c, nil
}

func envBool(k string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(k)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func env(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}
func envInt(k string, fallback int) int {
	v, err := strconv.Atoi(os.Getenv(k))
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}
func split(v string) []string {
	out := []string{}
	for _, x := range strings.Split(v, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}
