package cli

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/fabricio/jobrunner/internal/executor"
	"github.com/fabricio/jobrunner/internal/storage"
	"github.com/fabricio/jobrunner/internal/workflow"
	"github.com/spf13/cobra"
)

var (
	runImage    string
	runCmd      string
	runCPU      string
	runMemory   string
	runWorkflow string
	runRetries  int
)

// generateJobID genera un ID único para un job
func generateJobID() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

var runCommand = &cobra.Command{
	Use:   "run",
	Short: "Execute a job in a Docker container",
	Long: `Execute a job in an isolated Docker container with resource limits and retry support.

Examples:
  # Run a simple command
  jr run --image alpine --cmd "echo Hello World"
  
  # Run with resource limits
  jr run --image alpine --cmd "ls -la" --cpu 0.5 --memory 256m
  
  # Run from a workflow file
  jr run --workflow workflow.yaml`,
	RunE: runJob,
}

func init() {
	rand.Seed(time.Now().UnixNano())

	runCommand.Flags().StringVar(&runImage, "image", "", "Docker image to use")
	runCommand.Flags().StringVar(&runCmd, "cmd", "", "Command to execute")
	runCommand.Flags().StringVar(&runCPU, "cpu", "", "CPU limit (e.g., 0.5, 1.0)")
	runCommand.Flags().StringVar(&runMemory, "memory", "", "Memory limit (e.g., 256m, 1g)")
	runCommand.Flags().StringVar(&runWorkflow, "workflow", "", "Path to workflow YAML file")
	runCommand.Flags().IntVar(&runRetries, "max-retries", 3, "Maximum number of retries")

	rootCmd.AddCommand(runCommand)
}

func runJob(cmd *cobra.Command, args []string) error {
	// Modo workflow
	if runWorkflow != "" {
		return runWorkflowFile(runWorkflow)
	}

	// Validar parámetros
	if runImage == "" || runCmd == "" {
		return fmt.Errorf("--image and --cmd are required when not using --workflow")
	}

	// Crear job
	job := &storage.Job{
		ID:          generateJobID(),
		Image:       runImage,
		Command:     runCmd,
		Status:      storage.StatusPending,
		CreatedAt:   time.Now(),
		MaxRetries:  runRetries,
		CPULimit:    runCPU,
		MemoryLimit: runMemory,
	}

	// Guardar job
	if err := db.SaveJob(job); err != nil {
		return fmt.Errorf("error saving job: %w", err)
	}

	fmt.Printf("✓ Job created: %s\n", job.ID)
	fmt.Printf("  Image: %s\n", job.Image)
	fmt.Printf("  Command: %s\n", job.Command)

	// Iniciar worker pool
	pool.Start()

	// Submeter job
	if err := pool.Submit(job); err != nil {
		return fmt.Errorf("error submitting job: %w", err)
	}

	fmt.Printf("  Status: %s\n", job.Status)
	fmt.Printf("\n⏳ Executing job...\n")

	// Esperar a que termine
	pool.WaitAll()

	// Obtener estado final
	finalJob, err := db.GetJob(job.ID)
	if err != nil {
		return err
	}

	// Mostrar resultado
	fmt.Printf("\n")
	if finalJob.Status == storage.StatusCompleted {
		fmt.Printf("✓ Job completed successfully\n")
	} else {
		fmt.Printf("✗ Job failed with status: %s (exit code: %d)\n",
			finalJob.Status, finalJob.ExitCode)
	}

	fmt.Printf("\nUse 'jr logs %s' to view output\n", job.ID)

	return nil
}

func runWorkflowFile(path string) error {
	// Parsear workflow
	wf, err := workflow.ParseWorkflow(path)
	if err != nil {
		return fmt.Errorf("error parsing workflow: %w", err)
	}

	fmt.Printf("📋 Workflow: %s\n", wf.Name)
	if wf.Description != "" {
		fmt.Printf("   %s\n", wf.Description)
	}
	fmt.Printf("   Jobs: %d\n\n", len(wf.Jobs))

	// Configurar pool si está definido en workflow
	if wf.Config.MaxWorkers > 0 {
		cfg.SetMaxWorkers(wf.Config.MaxWorkers)
		pool = executor.NewWorkerPool(cfg.MaxWorkers, exec, db)
	}

	// Obtener orden de ejecución
	executionOrder, err := wf.GetExecutionOrder()
	if err != nil {
		return fmt.Errorf("error calculating execution order: %w", err)
	}

	// Iniciar workers
	pool.Start()

	// Ejecutar jobs por niveles
	for level, jobs := range executionOrder {
		if len(jobs) == 0 {
			continue
		}

		fmt.Printf("📦 Level %d (%d jobs)\n", level, len(jobs))

		// Crear y submeter jobs de este nivel
		levelJobs := make([]*storage.Job, 0, len(jobs))

		for _, wfJob := range jobs {
			job := &storage.Job{
				ID:          generateJobID(),
				Image:       wfJob.Image,
				Command:     wfJob.Command,
				Status:      storage.StatusPending,
				CreatedAt:   time.Now(),
				MaxRetries:  wfJob.Retries,
				CPULimit:    wfJob.Resources.CPULimit,
				MemoryLimit: wfJob.Resources.MemoryLimit,
			}

			if job.MaxRetries == 0 {
				job.MaxRetries = cfg.MaxRetries
			}

			if err := db.SaveJob(job); err != nil {
				return err
			}

			fmt.Printf("  ✓ %s (%s)\n", wfJob.Name, job.ID)

			if err := pool.Submit(job); err != nil {
				return err
			}

			levelJobs = append(levelJobs, job)
		}

		// Esperar a que terminen todos los jobs de este nivel
		pool.WaitAll()

		// Verificar resultados
		allSuccess := true
		for _, job := range levelJobs {
			finalJob, err := db.GetJob(job.ID)
			if err != nil {
				return err
			}

			if finalJob.Status != storage.StatusCompleted {
				allSuccess = false
				fmt.Printf("    ✗ Job %s failed\n", finalJob.ID)
			}
		}

		if !allSuccess {
			return fmt.Errorf("jobs in level %d failed, stopping workflow", level)
		}

		fmt.Printf("\n")
	}

	fmt.Printf("✓ Workflow completed successfully\n")
	return nil
}
