package config

import (
	"os"
	"path/filepath"
)

// Config contiene la configuración del sistema
type Config struct {
	DatabasePath string
	MaxWorkers   int
	MaxRetries   int
	LogLevel     string
}

// DefaultConfig retorna la configuración por defecto
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".jobrunner")
	
	// Crear directorio si no existe
	os.MkdirAll(dataDir, 0755)

	return &Config{
		DatabasePath: filepath.Join(dataDir, "jobs.db"),
		MaxWorkers:   3,
		MaxRetries:   3,
		LogLevel:     "info",
	}
}

// SetMaxWorkers establece el número máximo de workers
func (c *Config) SetMaxWorkers(workers int) {
	if workers > 0 {
		c.MaxWorkers = workers
	}
}

// SetMaxRetries establece el número máximo de reintentos
func (c *Config) SetMaxRetries(retries int) {
	if retries >= 0 {
		c.MaxRetries = retries
	}
}
