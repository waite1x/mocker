package mockapi

import "os"

func LoadConfig() Config {
	return Config{
		Port:         envOr("PORT", "3000"),
		Hostname:     envOr("REQMOCKER_HOST", envOr("HOSTNAME", "0.0.0.0")),
		MockPrefix:   envOr("MOCK_API_PREFIX", "/mock"),
		BasePath:     envOr("WEB_SUB_PATH", ""),
		DatabasePath: envOr("DATABASE_PATH", "data/mock-api.sqlite"),
		DownloadsDir: envOr("DOWNLOADS_DIR", "downloads"),
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
