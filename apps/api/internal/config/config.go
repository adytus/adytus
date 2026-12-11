package config

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"

	"github.com/reaganiwadha/adytus/apps/api/internal/crypto"
	"github.com/reaganiwadha/adytus/apps/api/internal/ebook"
)

type Config struct {
	Addr        string `env:"ADDR" envDefault:":8080"`
	DatabaseURL string `env:"DATABASE_URL" envDefault:"postgres://adytus:adytus@localhost:5432/adytus?sslmode=disable"`

	// ServerKey wraps DEKs of objects the user opted into offline processing.
	// Base64, 32 bytes. Objects without opt-in are never readable with it.
	ServerKeyB64 string `env:"SERVER_KEY,required"`
	ServerKey    []byte `env:"-"`

	// LLMProvider is "openrouter", "ollama" or "nearai". These and
	// MODELS_FILE only seed the database on first start; the backoffice owns
	// them after. An empty LLM_BASE_URL means the provider's usual one.
	LLMProvider  string `env:"LLM_PROVIDER" envDefault:"ollama"`
	LLMBaseURL   string `env:"LLM_BASE_URL"`
	LLMAPIKey    string `env:"LLM_API_KEY"`
	ModelsFile   string `env:"MODELS_FILE" envDefault:"models.ollama.json"`
	SystemPrompt string `env:"SYSTEM_PROMPT" envDefault:"You are Adytus, a concise and helpful assistant."`

	// Budgeting. Money is in micro-USD. BillingMode is "prepaid" (default)
	// or "disabled" (self-hosted local mode without credit gating or payments).
	BillingMode    string        `env:"BILLING_MODE" envDefault:"prepaid"`
	DailyCapMicros int64         `env:"DAILY_CAP_MICROS" envDefault:"2000000"`
	HoldTTL        time.Duration `env:"HOLD_TTL" envDefault:"10m"`
	ChatPerMinute  int           `env:"CHAT_PER_MINUTE" envDefault:"20"`
	AuthPerMinute  int           `env:"AUTH_PER_MINUTE" envDefault:"10"`

	SessionTTL   time.Duration `env:"SESSION_TTL" envDefault:"24h"`
	SessionIdle  time.Duration `env:"SESSION_IDLE" envDefault:"2h"`
	CookieSecure bool          `env:"COOKIE_SECURE" envDefault:"false"`

	S3Endpoint     string `env:"S3_ENDPOINT" envDefault:"http://localhost:9000"`
	S3Bucket       string `env:"S3_BUCKET" envDefault:"adytus"`
	S3AccessKey    string `env:"S3_ACCESS_KEY" envDefault:"adytus"`
	S3SecretKey    string `env:"S3_SECRET_KEY" envDefault:"adytus-secret"`
	MaxUploadBytes int    `env:"MAX_UPLOAD_BYTES" envDefault:"26214400"`
	Ebook          ebook.Config

	// Tools. An empty SEARXNG_URL leaves web search out. The Python sandbox
	// is always on: it runs Pyodide under Deno, from the directory that
	// deploy/pyodide/fetch.ts fills (the image has it at /app/pyodide).
	SearxngURL     string        `env:"SEARXNG_URL" envDefault:"http://127.0.0.1:8888"`
	BrowserURL     string        `env:"BROWSER_WORKER_URL"`
	BrowserToken   string        `env:"BROWSER_WORKER_TOKEN"`
	PyodideDir     string        `env:"PYODIDE_DIR" envDefault:".pyodide"`
	PythonWarm     int           `env:"PYTHON_WARM" envDefault:"1"`
	PythonTimeout  time.Duration `env:"PYTHON_TIMEOUT" envDefault:"30s"`
	PythonMemoryMB int           `env:"PYTHON_MEMORY_MB" envDefault:"1024"`
	PythonParallel int           `env:"PYTHON_PARALLEL" envDefault:"2"`
	ToolMaxSteps   int           `env:"TOOL_MAX_STEPS" envDefault:"25"`
	// ReplyTimeout bounds a whole reply, every tool round included.
	ReplyTimeout time.Duration `env:"REPLY_TIMEOUT" envDefault:"15m"`

	// Crypto payments on Base. Off unless BASE_XPUB is set. The xpub is a
	// public key: deposit addresses are derived from it, and funds are swept
	// with keys that never touch this server. BASE_USDC and BASE_ETH_USD_FEED
	// default to mainnet; BASE_CHAIN_ID=84532 selects Base Sepolia, whose
	// addresses must then be set (see .env.example).
	BaseRPCURL        string        `env:"BASE_RPC_URL"`
	BaseXPub          string        `env:"BASE_XPUB"`
	BaseChainID       int64         `env:"BASE_CHAIN_ID" envDefault:"8453"`
	BaseUSDC          string        `env:"BASE_USDC" envDefault:"0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913"`
	BaseETHUSDFeed    string        `env:"BASE_ETH_USD_FEED" envDefault:"0x71041dddad3595F9CEd3DcCFBe3D1F4b0a16Bb70"`
	CryptoConfirms    int64         `env:"CRYPTO_CONFIRMATIONS" envDefault:"12"`
	CryptoQuoteTTL    time.Duration `env:"CRYPTO_QUOTE_TTL" envDefault:"15m"`
	CryptoMinMicros   int64         `env:"CRYPTO_MIN_MICROS" envDefault:"5000000"`
	CryptoDustMicros  int64         `env:"CRYPTO_DUST_MICROS" envDefault:"100000"`
	CryptoToleranceBP int64         `env:"CRYPTO_ETH_TOLERANCE_BPS" envDefault:"100"`
	CryptoPoll        time.Duration `env:"CRYPTO_POLL" envDefault:"6s"`
	CryptoFullScan    time.Duration `env:"CRYPTO_FULL_SCAN" envDefault:"5m"`

	// BackofficeDir holds the built backoffice UI (apps/backoffice/dist),
	// served to admins only. WebDir optionally holds the static web bundle
	// (built with ADAPTER=static) for single-origin self-hosted deployments.
	BackofficeDir string `env:"BACKOFFICE_DIR" envDefault:"../backoffice/dist"`
	WebDir        string `env:"WEB_DIR"`

	// KDF is not configurable from the environment; tests lower it.
	KDF crypto.KDFParams `env:"-"`
}

func (c *Config) BillingDisabled() bool {
	return c.BillingMode == "disabled"
}

func Load() (*Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return nil, err
	}
	key, err := base64.StdEncoding.DecodeString(c.ServerKeyB64)
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("SERVER_KEY must be 32 bytes, base64 encoded")
	}
	c.ServerKey = key
	if c.BrowserURL != "" && c.BrowserToken == "" {
		return nil, fmt.Errorf("BROWSER_WORKER_TOKEN is required when BROWSER_WORKER_URL is set")
	}
	switch c.LLMProvider {
	case "openrouter", "ollama", "nearai":
	default:
		return nil, fmt.Errorf("LLM_PROVIDER must be openrouter, ollama or nearai, got %q", c.LLMProvider)
	}
	switch c.BillingMode {
	case "prepaid", "disabled":
	default:
		return nil, fmt.Errorf("BILLING_MODE must be prepaid or disabled, got %q", c.BillingMode)
	}
	if !c.BillingDisabled() && c.BaseXPub != "" {
		if c.BaseRPCURL == "" {
			return nil, fmt.Errorf("BASE_RPC_URL is required when BASE_XPUB is set")
		}
		if c.CryptoConfirms < 1 || c.CryptoToleranceBP < 0 || c.CryptoToleranceBP >= 10_000 {
			return nil, fmt.Errorf("CRYPTO_CONFIRMATIONS must be at least 1 and CRYPTO_ETH_TOLERANCE_BPS in [0, 10000)")
		}
	}
	c.KDF = crypto.DefaultKDF
	return &c, nil
}
