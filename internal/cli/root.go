package cli

import (
	"fmt"

	"github.com/fabricio/jobrunner/internal/config"
	"github.com/fabricio/jobrunner/internal/executor"
	"github.com/fabricio/jobrunner/internal/storage"
	"github.com/spf13/cobra"
)

var (
	cfg  *config.Config
	db   *storage.Database
	exec *executor.DockerExecutor
	pool *executor.WorkerPool

	// Flags globales
	maxWorkers int
	maxRetries int
)

var rootCmd = &cobra.Command{
	Use:   "jr",
	Short: "Job Runner - Execute jobs in Docker containers",
	Long: `Job Runner is a CLI tool for executing jobs in isolated Docker containers
with support for concurrency, logging, and retry mechanisms.`,
	PersistentPreRunE:  initializeApp,
	PersistentPostRunE: cleanupApp,
}

func init() {
	rootCmd.PersistentFlags().IntVarP(&maxWorkers, "workers", "w", 3,
		"Maximum number of concurrent workers")
	rootCmd.PersistentFlags().IntVarP(&maxRetries, "retries", "r", 3,
		"Maximum number of retries for failed jobs")
}

// Execute ejecuta el comando root
func Execute() error {
	return rootCmd.Execute()
}

// initializeApp inicializa la aplicación
func initializeApp(cmd *cobra.Command, args []string) error {
	var err error

	// Cargar configuración
	cfg = config.DefaultConfig()
	cfg.SetMaxWorkers(maxWorkers)
	cfg.SetMaxRetries(maxRetries)

	// Inicializar base de datos
	db, err = storage.NewDatabase(cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("error initializing database: %w", err)
	}

	// Inicializar executor
	exec, err = executor.NewDockerExecutor(db)
	if err != nil {
		return fmt.Errorf("error initializing docker executor: %w", err)
	}

	// Inicializar pool de workers
	pool = executor.NewWorkerPool(cfg.MaxWorkers, exec, db)

	return nil
}

// cleanupApp limpia recursos
func cleanupApp(cmd *cobra.Command, args []string) error {
	if pool != nil {
		pool.Stop()
	}
	if exec != nil {
		exec.Close()
	}
	if db != nil {
		db.Close()
	}
	return nil
}
