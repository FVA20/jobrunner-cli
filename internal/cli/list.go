package cli

import (
	"fmt"
	"strings"

	"github.com/fabricio/jobrunner/internal/storage"
	"github.com/spf13/cobra"
)

var (
	listStatus string
	listLimit  int
)

var listCommand = &cobra.Command{
	Use:   "list",
	Short: "List jobs",
	Long: `List all jobs with optional filtering by status.

Examples:
  # List all jobs
  jr list
  
  # List running jobs
  jr list --status running
  
  # List last 10 jobs
  jr list --limit 10`,
	RunE: listJobs,
}

func init() {
	listCommand.Flags().StringVar(&listStatus, "status", "",
		"Filter by status (pending, running, completed, failed, killed)")
	listCommand.Flags().IntVar(&listLimit, "limit", 20,
		"Maximum number of jobs to show")

	rootCmd.AddCommand(listCommand)
}

func listJobs(cmd *cobra.Command, args []string) error {
	var status storage.JobStatus
	if listStatus != "" {
		status = storage.JobStatus(listStatus)
	}

	jobs, err := db.ListJobs(string(status), listLimit)
	if err != nil {
		return fmt.Errorf("error listing jobs: %w", err)
	}

	if len(jobs) == 0 {
		fmt.Println("No jobs found")
		return nil
	}

	// Encabezado
	fmt.Printf("\n%-10s %-20s %-30s %-12s %-10s %s\n",
		"ID", "IMAGE", "COMMAND", "STATUS", "EXIT CODE", "CREATED")
	fmt.Println(strings.Repeat("-", 110))

	// Jobs
	for _, job := range jobs {
		cmd := job.Command
		if len(cmd) > 30 {
			cmd = cmd[:27] + "..."
		}

		image := job.Image
		if len(image) > 20 {
			image = image[:17] + "..."
		}

		exitCode := "-"
		if job.ExitCode != 0 || job.Status == storage.StatusCompleted {
			exitCode = fmt.Sprintf("%d", job.ExitCode)
		}

		fmt.Printf("%-10s %-20s %-30s %-12s %-10s %s\n",
			job.ID,
			image,
			cmd,
			job.Status,
			exitCode,
			job.CreatedAt.Format("2006-01-02 15:04"),
		)
	}

	fmt.Printf("\nTotal: %d jobs\n\n", len(jobs))

	return nil
}
