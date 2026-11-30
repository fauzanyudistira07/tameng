package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	AppName     string
	AppEnv      string
	AppDebug    bool
	AppURL      string
	FrontendURL string
	AppTimezone string

	DBHost     string
	DBPort     string
	DBDatabase string
	DBName     string
	DBUsername string
	DBUser     string
	DBPassword string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	MailMailer      string
	MailHost        string
	MailPort        int
	MailUsername    string
	MailPassword    string
	MailFromAddress string
	MailFromName    string

	SessionCookieName   string
	SessionCookieSecure bool
	SessionSecret       string

	// Security Scanner Engine Suite (20 Engines)
	EnableRealEngines       bool
	EngineRuntime           string
	EngineTimeoutSeconds    int
	DockerBinary            string
	RepositoryWorkspaceRoot string
	EngineOutputRoot        string
	EngineRulesRoot         string
	EngineImages            map[string]string

	// Git Webhook Automation
	GitWebhookAutoScan bool
	GitWebhookSecret   string

	// AI & LLM Cyber Intelligence Engine
	AIProvider       string
	GeminiAPIKey     string
	GeminiModel      string
	OpenAIAPIKey     string
	OpenAIModel      string
	DeepSeekAPIKey   string
	DeepSeekModel    string
	OllamaHost       string
	OllamaModel      string
	AITimeoutSeconds int
}

func LoadConfig() *Config {
	// Try loading .env from current dir or project root
	if err := godotenv.Load(); err != nil {
		if err := godotenv.Load("/opt/tameng/tameng/backend-go/.env"); err != nil {
			log.Println("[CONFIG] Notice: .env file not found, using environment variables")
		}
	}

	mailPort, _ := strconv.Atoi(getEnv("MAIL_PORT", "587"))
	dbDatabase := getEnv("DB_DATABASE", "secsys")
	dbUsername := getEnv("DB_USERNAME", "secsys")
	aiTimeout, _ := strconv.Atoi(getEnv("AI_TIMEOUT_SECONDS", "30"))
	engineTimeout, _ := strconv.Atoi(getEnv("SECSYS_ENGINE_TIMEOUT_SECONDS", "600"))
	if engineTimeout <= 0 {
		engineTimeout = 600
	}

	gitWebhookAutoScan := strings.EqualFold(
		getEnvFallback("SECSYS_GIT_WEBHOOK_AUTO_SCAN", "GIT_WEBHOOK_AUTO_SCAN_ENABLED", "false"),
		"true",
	)
	appURL := getEnv("APP_URL", "http://localhost:8001")
	defaultCookieSecure := strings.HasPrefix(strings.ToLower(appURL), "https://")
	sessionCookieSecure := getEnvBool("SESSION_COOKIE_SECURE", defaultCookieSecure)

	engineImages := map[string]string{
		"semgrep":          getEnv("SECSYS_SEMGREP_IMAGE", "semgrep/semgrep:1.74.0"),
		"codeql":           getEnv("SECSYS_CODEQL_IMAGE", "mcr.microsoft.com/cstsectools/codeql-container:latest"),
		"sonarqube":        getEnv("SECSYS_SONARQUBE_IMAGE", "sonarsource/sonar-scanner-cli:latest"),
		"gitleaks":         getEnv("SECSYS_GITLEAKS_IMAGE", "zricethezav/gitleaks:v8.28.0"),
		"trufflehog":       getEnv("SECSYS_TRUFFLEHOG_IMAGE", "trufflesecurity/trufflehog:3.68.0"),
		"trivy":            getEnv("SECSYS_TRIVY_IMAGE", "aquasec/trivy:latest"),
		"osv":              getEnv("SECSYS_OSV_IMAGE", "ghcr.io/google/osv-scanner:latest"),
		"dependency_check": getEnv("SECSYS_DEPENDENCY_CHECK_IMAGE", "owasp/dependency-check:9.0.9"),
		"syft":             getEnv("SECSYS_SYFT_IMAGE", "anchore/syft:v0.105.0"),
		"grype":            getEnv("SECSYS_GRYPE_IMAGE", "anchore/grype:v0.74.0"),
		"hadolint":         getEnv("SECSYS_HADOLINT_IMAGE", "hadolint/hadolint:v2.12.0"),
		"checkov":          getEnv("SECSYS_CHECKOV_IMAGE", "bridgecrew/checkov:3.2.35"),
		"kubescape":        getEnv("SECSYS_KUBESCAPE_IMAGE", "quay.io/kubescape/kubescape:latest"),
		"zap":              getEnv("SECSYS_ZAP_IMAGE", "ghcr.io/zaproxy/zaproxy:stable"),
		"nuclei":           getEnv("SECSYS_NUCLEI_IMAGE", "projectdiscovery/nuclei:v3.1.8"),
		"nikto":            getEnv("SECSYS_NIKTO_IMAGE", "frapsoft/nikto:latest"),
		"wapiti":           getEnv("SECSYS_WAPITI_IMAGE", "wapiti/wapiti:3.1.8"),
		"wuppiefuzz":       getEnv("SECSYS_WUPPIEFUZZ_IMAGE", "secsys/wuppiefuzz:latest"),
		"mobsf":            getEnv("SECSYS_MOBSF_IMAGE", "opensecurity/mobsfscan:latest"),
		"testssl":          getEnv("SECSYS_TESTSSL_IMAGE", "drwetter/testssl.sh:3.0"),
	}

	return &Config{
		Port:                    getEnv("PORT", "8001"),
		AppName:                 getEnv("APP_NAME", "TAMENG"),
		AppEnv:                  getEnv("APP_ENV", "local"),
		AppDebug:                strings.EqualFold(getEnv("APP_DEBUG", "true"), "true"),
		AppURL:                  appURL,
		FrontendURL:             getEnv("FRONTEND_URL", "http://127.0.0.1:5174"),
		AppTimezone:             getEnv("APP_TIMEZONE", "Asia/Jakarta"),
		DBHost:                  getEnv("DB_HOST", "127.0.0.1"),
		DBPort:                  getEnv("DB_PORT", "3307"),
		DBDatabase:              dbDatabase,
		DBName:                  dbDatabase,
		DBUsername:              dbUsername,
		DBUser:                  dbUsername,
		DBPassword:              getEnv("DB_PASSWORD", "secsys_secret"),
		RedisHost:               getEnv("REDIS_HOST", "127.0.0.1"),
		RedisPort:               getEnv("REDIS_PORT", "6380"),
		RedisPassword:           getEnv("REDIS_PASSWORD", ""),
		MailMailer:              getEnv("MAIL_MAILER", "smtp"),
		MailHost:                getEnv("MAIL_HOST", "smtp.gmail.com"),
		MailPort:                mailPort,
		MailUsername:            getEnv("MAIL_USERNAME", ""),
		MailPassword:            getEnv("MAIL_PASSWORD", ""),
		MailFromAddress:         getEnv("MAIL_FROM_ADDRESS", "noreply@tameng.local"),
		MailFromName:            getEnv("MAIL_FROM_NAME", "TAMENG SOC"),
		SessionCookieName:       getEnv("SESSION_COOKIE_NAME", "secsys_session"),
		SessionCookieSecure:     sessionCookieSecure,
		SessionSecret:           getEnv("SESSION_SECRET", "tameng-secret-key"),
		EnableRealEngines:       strings.EqualFold(getEnv("SECSYS_ENABLE_REAL_ENGINES", "true"), "true"),
		EngineRuntime:           getEnv("SECSYS_ENGINE_RUNTIME", "docker"),
		EngineTimeoutSeconds:    engineTimeout,
		DockerBinary:            getEnv("SECSYS_DOCKER_BINARY", "docker"),
		RepositoryWorkspaceRoot: getEnv("SECSYS_REPOSITORY_WORKSPACE_ROOT", "/data/repository-workspaces"),
		EngineOutputRoot:        getEnv("SECSYS_ENGINE_OUTPUT_ROOT", "/tmp/tameng-scan"),
		EngineRulesRoot:         getEnv("SECSYS_ENGINE_RULES_ROOT", "/opt/tameng/tameng/backend-go/rules"),
		EngineImages:            engineImages,
		GitWebhookAutoScan:      gitWebhookAutoScan,
		GitWebhookSecret:        getEnvFallback("SECSYS_GIT_WEBHOOK_SECRET", "GIT_WEBHOOK_SECRET", ""),
		AIProvider:              getEnv("AI_PROVIDER", "gemini"),
		GeminiAPIKey:            getEnv("GEMINI_API_KEY", ""),
		GeminiModel:             getEnv("GEMINI_MODEL", "gemini-3.5-flash-lite"),
		OpenAIAPIKey:            getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:             getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		DeepSeekAPIKey:          getEnv("DEEPSEEK_API_KEY", ""),
		DeepSeekModel:           getEnv("DEEPSEEK_MODEL", "deepseek-chat"),
		OllamaHost:              getEnv("OLLAMA_HOST", "http://localhost:11434"),
		OllamaModel:             getEnv("OLLAMA_MODEL", "llama3"),
		AITimeoutSeconds:        aiTimeout,
	}
}

// GetEngineImage resolves the configured container image for a given engine key.
func (c *Config) GetEngineImage(engineKey string) string {
	key := strings.ToLower(strings.TrimSpace(engineKey))
	if key == "dependency-check" {
		key = "dependency_check"
	}
	if c != nil && c.EngineImages != nil {
		if img, ok := c.EngineImages[key]; ok && img != "" {
			return img
		}
	}
	return ""
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvFallback(primary, secondary, fallback string) string {
	if val, ok := os.LookupEnv(primary); ok && val != "" {
		return val
	}
	if val, ok := os.LookupEnv(secondary); ok && val != "" {
		return val
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return fallback
	}
}
