package executor

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/fabricio/jobrunner/internal/storage"
)

// DockerExecutor maneja la ejecución de jobs en Docker
type DockerExecutor struct {
	client *client.Client
	db     *storage.Database
}

// NewDockerExecutor crea un nuevo executor
func NewDockerExecutor(db *storage.Database) (*DockerExecutor, error) {
	cli, err := client.NewClientWithOpts(
		client.FromEnv,
		client.WithVersion("1.44"),
	)
	if err != nil {
		return nil, fmt.Errorf("error creating docker client: %w", err)
	}

	return &DockerExecutor{
		client: cli,
		db:     db,
	}, nil
}

// ExecuteJob ejecuta un job en un contenedor Docker
func (e *DockerExecutor) ExecuteJob(ctx context.Context, job *storage.Job) error {
	// Actualizar estado a running
	job.Status = storage.StatusRunning
	now := time.Now()
	job.StartedAt = &now
	if err := e.db.SaveJob(job); err != nil {
		return err
	}

	// Configurar contenedor
	config := &container.Config{
		Image: job.Image,
		Cmd:   strings.Fields(job.Command),
		Tty:   false,
	}

	hostConfig := &container.HostConfig{}

	// Configurar límites de recursos
	if job.CPULimit != "" {
		cpuQuota := parseCPULimit(job.CPULimit)
		hostConfig.CPUQuota = cpuQuota
		hostConfig.CPUPeriod = 100000
	}

	if job.MemoryLimit != "" {
		memBytes := parseMemoryLimit(job.MemoryLimit)
		hostConfig.Memory = memBytes
	}

	// Crear contenedor
	resp, err := e.client.ContainerCreate(ctx, config, hostConfig, nil, nil, "")
	if err != nil {
		return e.handleJobError(job, err)
	}

	job.ContainerID = resp.ID
	if err := e.db.SaveJob(job); err != nil {
		return err
	}

	// Iniciar contenedor
	if err := e.client.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		return e.handleJobError(job, err)
	}

	// Capturar logs en goroutine separada
	go e.captureLogs(ctx, job)

	// Esperar a que termine el contenedor
	statusCh, errCh := e.client.ContainerWait(ctx, resp.ID, container.WaitConditionNotRunning)

	select {
	case err := <-errCh:
		if err != nil {
			return e.handleJobError(job, err)
		}
	case status := <-statusCh:
		job.ExitCode = int(status.StatusCode)

		if status.StatusCode == 0 {
			job.Status = storage.StatusCompleted
		} else {
			job.Status = storage.StatusFailed
		}
	}

	// Actualizar estado final
	finishedTime := time.Now()
	job.FinishedAt = &finishedTime
	if err := e.db.SaveJob(job); err != nil {
		return err
	}

	// Limpiar contenedor
	e.cleanupContainer(context.Background(), resp.ID)

	return nil
}

// captureLogs captura y guarda los logs del contenedor
func (e *DockerExecutor) captureLogs(ctx context.Context, job *storage.Job) {
	options := types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Timestamps: false,
	}

	reader, err := e.client.ContainerLogs(ctx, job.ContainerID, options)
	if err != nil {
		e.saveLog(job.ID, "stderr", fmt.Sprintf("Error capturing logs: %v", err))
		return
	}
	defer reader.Close()

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()

		// Docker prefija cada línea con 8 bytes de header
		// [stream_type][0][0][0][size(4 bytes)]
		if len(line) > 8 {
			line = line[8:]
		}

		stream := "stdout"
		if strings.Contains(line, "error") || strings.Contains(line, "Error") {
			stream = "stderr"
		}

		e.saveLog(job.ID, stream, line)
	}
}

// saveLog guarda una entrada de log
func (e *DockerExecutor) saveLog(jobID, stream, message string) {
	log := &storage.LogEntry{
		JobID:     jobID,
		Timestamp: time.Now(),
		Stream:    stream,
		Message:   message,
	}
	e.db.SaveLog(log)
}

// KillJob detiene un contenedor en ejecución
func (e *DockerExecutor) KillJob(ctx context.Context, jobID string) error {
	job, err := e.db.GetJob(jobID)
	if err != nil {
		return err
	}

	if job.Status != storage.StatusRunning {
		return fmt.Errorf("job is not running")
	}

	if job.ContainerID == "" {
		return fmt.Errorf("no container ID found")
	}

	timeout := 10
	if err := e.client.ContainerStop(ctx, job.ContainerID, container.StopOptions{Timeout: &timeout}); err != nil {
		return fmt.Errorf("error stopping container: %w", err)
	}

	job.Status = storage.StatusKilled
	finishedTime := time.Now()
	job.FinishedAt = &finishedTime

	return e.db.SaveJob(job)
}

// cleanupContainer elimina un contenedor
func (e *DockerExecutor) cleanupContainer(ctx context.Context, containerID string) {
	e.client.ContainerRemove(ctx, containerID, types.ContainerRemoveOptions{
		Force: true,
	})
}

// handleJobError maneja errores durante la ejecución
func (e *DockerExecutor) handleJobError(job *storage.Job, err error) error {
	job.Status = storage.StatusFailed
	finishedTime := time.Now()
	job.FinishedAt = &finishedTime
	e.db.SaveJob(job)

	e.saveLog(job.ID, "stderr", fmt.Sprintf("Job failed: %v", err))

	return err
}

// GetContainerLogs obtiene los logs de un contenedor en tiempo real
func (e *DockerExecutor) GetContainerLogs(ctx context.Context, containerID string) (io.ReadCloser, error) {
	options := types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     false,
		Timestamps: true,
	}

	return e.client.ContainerLogs(ctx, containerID, options)
}

// Close cierra el cliente de Docker
func (e *DockerExecutor) Close() error {
	return e.client.Close()
}

// parseCPULimit convierte límite de CPU a quota
func parseCPULimit(limit string) int64 {
	// Formato: "0.5" = 50% de 1 CPU
	// CPUQuota = CPUPeriod * cores
	// Si limit = "1.5", quota = 100000 * 1.5 = 150000

	var cpus float64
	fmt.Sscanf(limit, "%f", &cpus)
	return int64(cpus * 100000)
}

// parseMemoryLimit convierte límite de memoria a bytes
func parseMemoryLimit(limit string) int64 {
	// Formato: "512m", "1g", "256m"
	limit = strings.ToLower(strings.TrimSpace(limit))

	var value float64
	var unit string
	fmt.Sscanf(limit, "%f%s", &value, &unit)

	switch unit {
	case "k", "kb":
		return int64(value * 1024)
	case "m", "mb":
		return int64(value * 1024 * 1024)
	case "g", "gb":
		return int64(value * 1024 * 1024 * 1024)
	default:
		return int64(value)
	}
}
