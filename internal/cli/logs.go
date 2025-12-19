package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	logsFollow bool
)

var logsCommand = &cobra.Command{
	Use:   "logs <job-id>",
	Short: "View logs of a job",
	Long: `View the stdout and stderr logs captured from a job execution.

Examples:
  # View logs of a job
  jr logs abc123
  
  # Follow logs in real-time (for running jobs)
  jr logs abc123 --follow`,
	Args: cobra.ExactArgs(1),
	RunE: showLogs,
}

func init() {
	logsCommand.Flags().BoolVarP(&logsFollow, "follow", "f", false,
		"Follow log output (for running jobs)")

	rootCmd.AddCommand(logsCommand)
}

func showLogs(cmd *cobra.Command, args []string) error {
	jobID := args[0]

	// Verificar que el job existe
	job, err := db.GetJob(jobID)
	if err != nil {
		return fmt.Errorf("job not found: %s", jobID)
	}

	// Obtener logs
	logs, err := db.GetLogs(jobID)
	if err != nil {
		return fmt.Errorf("error retrieving logs: %w", err)
	}

	// Mostrar información del job
	fmt.Printf("\n📋 Job: %s\n", job.ID)
	fmt.Printf("   Image: %s\n", job.Image)
	fmt.Printf("   Command: %s\n", job.Command)
	fmt.Printf("   Status: %s\n", job.Status)
	if job.ExitCode != 0 || job.Status == "completed" {
		fmt.Printf("   Exit Code: %d\n", job.ExitCode)
	}
	fmt.Printf("\n")

	if len(logs) == 0 {
		fmt.Println("No logs available")
		return nil
	}

	// Separador
	fmt.Println("─────────────────────────────────────────────────────────")

	// Mostrar logs
	for _, log := range logs {
		timestamp := log.Timestamp.Format("15:04:05")

		// Colorear según el stream
		prefix := ""
		if log.Stream == "stderr" {
			prefix = "[ERROR] "
		}

		fmt.Printf("%s %s%s\n", timestamp, prefix, log.Message)
	}

	fmt.Println("─────────────────────────────────────────────────────────")
	fmt.Printf("\nTotal log entries: %d\n\n", len(logs))

	return nil
}
