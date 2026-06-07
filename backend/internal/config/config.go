package config

import (
	"os"
	"strings"
)

var defaultAllowedOrigins = []string{
	"http://localhost:3000",
	"http://localhost:3001",
	"http://localhost:3002",
}

type Config struct {
	Port                  string
	AllowedOrigins        []string
	DatabasePath          string
	MigrationPath         string
	OpenAIAPIKey          string
	OpenAIRealtimeBaseURL string
	OpenAIRealtimeModel   string
	OpenAIRealtimeVoice   string
	ProfileStorageDir     string
}

func Load() Config {
	return Config{
		Port:                  envOrDefault("PORT", "8080"),
		AllowedOrigins:        splitEnvList("ALLOWED_ORIGINS", defaultAllowedOrigins),
		DatabasePath:          strings.TrimSpace(os.Getenv("DATABASE_PATH")),
		MigrationPath:         envOrDefault("MIGRATION_PATH", "migrations/001_initial_schema.sql"),
		OpenAIAPIKey:          strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
		OpenAIRealtimeBaseURL: envOrDefault("OPENAI_REALTIME_BASE_URL", "https://api.openai.com"),
		OpenAIRealtimeModel:   envOrDefault("OPENAI_REALTIME_MODEL", "gpt-realtime"),
		OpenAIRealtimeVoice:   envOrDefault("OPENAI_REALTIME_VOICE", "marin"),
		ProfileStorageDir:     envOrDefault("PROFILE_STORAGE_DIR", "data/profiles"),
	}
}

func envOrDefault(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func splitEnvList(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	values := strings.Split(raw, ",")
	origins := make([]string, 0, len(values))
	for _, value := range values {
		origin := strings.TrimSpace(value)
		if origin != "" {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		return fallback
	}
	return origins
}
