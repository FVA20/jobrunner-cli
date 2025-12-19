package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

var killCommand = &cobra.Command{
	Use:   "kill <job-id>",
	Short: "Stop a running job",
	Long: `Forcefully stop a running job by killing its Docker container.

Examples:
  # Kill a running job
  jr kill abc123`,
	Args: cobra.ExactArgs(1),
	RunE: killJob,
}

func init() {
	rootCmd.AddCommand(killCommand)
}

func killJob(cmd *cobra.Command, args []string) error {
	jobID := args[0]

	// Verificar que el job existe
	job, err := db.GetJob(jobID)
	if err != nil {
		return fmt.Errorf("job not found: %s", jobID)
	}

	// Verificar que está corriendo
	if job.Status != "running" {
		return fmt.Errorf("job is not running (status: %s)", job.Status)
	}

	fmt.Printf("⏹  Killing job %s...\n", jobID)

	// Detener el job
	ctx := context.Background()
	if err := exec.KillJob(ctx, jobID); err != nil {
		return fmt.Errorf("error killing job: %w", err)
	}

	fmt.Printf("✓ Job %s has been killed\n", jobID)

	return nil
}
