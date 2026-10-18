package config

import (
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Host              string
	Port              string
	DataDir           string
	DBPath            string
	SuperuserName     string
	SuperuserPassword string
	InitialToken      string
	ContextPath       string
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func Load() *Config {
	host := getEnv("LD_SERVER_HOST", getEnv("HOST", "0.0.0.0"))
	port := getEnv("LD_SERVER_PORT", getEnv("PORT", "9090"))
	dataDir := getEnv("LD_HOST_DATA_DIR", getEnv("LD_DATA_DIR", getEnv("DATA_DIR", "./data")))

	contextPath := getEnv("LD_CONTEXT_PATH", "")
	if contextPath != "" && !strings.HasPrefix(contextPath, "/") {
		contextPath = "/" + contextPath
	}
	if contextPath != "" && !strings.HasSuffix(contextPath, "/") {
		contextPath = contextPath + "/"
	}

	return &Config{
		Host:              host,
		Port:              port,
		DataDir:           dataDir,
		DBPath:            filepath.Join(dataDir, "linkding.db"),
		SuperuserName:     getEnv("LD_SUPERUSER_NAME", "admin"),
		SuperuserPassword: getEnv("LD_SUPERUSER_PASSWORD", "admin123"),
		InitialToken:      getEnv("LD_TOKEN", ""),
		ContextPath:       contextPath,
	}
}

