package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Database maneja la persistencia de datos
type Database struct {
	db *sql.DB
}

// NewDatabase crea una nueva instancia de base de datos
func NewDatabase(dbPath string) (*Database, error) {
	// Crear directorio si no existe
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("error creating database directory: %w", err)
	}

	// Abrir base de datos
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	database := &Database{db: db}

	// Inicializar schema
	if err := database.initSchema(); err != nil {
		return nil, err
	}

	return database, nil
}

// initSchema crea las tablas necesarias
func (d *Database) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS jobs (
		id TEXT PRIMARY KEY,
		image TEXT NOT NULL,
		command TEXT NOT NULL,
		status TEXT NOT NULL,
		container_id TEXT,
		exit_code INTEGER,
		cpu_limit TEXT,
		memory_limit TEXT,
		max_retries INTEGER,
		created_at DATETIME NOT NULL,
		started_at DATETIME,
		finished_at DATETIME
	);

	CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
	CREATE INDEX IF NOT EXISTS idx_jobs_created_at ON jobs(created_at);

	CREATE TABLE IF NOT EXISTS logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		job_id TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		stream TEXT NOT NULL,
		message TEXT NOT NULL,
		FOREIGN KEY (job_id) REFERENCES jobs(id)
	);

	CREATE INDEX IF NOT EXISTS idx_logs_job_id ON logs(job_id);
	`

	_, err := d.db.Exec(schema)
	return err
}

// SaveJob guarda o actualiza un job
func (d *Database) SaveJob(job *Job) error {
	query := `
	INSERT OR REPLACE INTO jobs (
		id, image, command, status, container_id, exit_code,
		cpu_limit, memory_limit, max_retries, created_at, started_at, finished_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query,
		job.ID, job.Image, job.Command, job.Status, job.ContainerID, job.ExitCode,
		job.CPULimit, job.MemoryLimit, job.MaxRetries, job.CreatedAt, job.StartedAt, job.FinishedAt,
	)

	return err
}

// GetJob obtiene un job por ID
func (d *Database) GetJob(id string) (*Job, error) {
	query := `
	SELECT id, image, command, status, container_id, exit_code,
		   cpu_limit, memory_limit, max_retries, created_at, started_at, finished_at
	FROM jobs WHERE id = ?
	`

	job := &Job{}
	var containerID, cpuLimit, memoryLimit sql.NullString
	var exitCode, maxRetries sql.NullInt64
	var startedAt, finishedAt sql.NullTime

	err := d.db.QueryRow(query, id).Scan(
		&job.ID, &job.Image, &job.Command, &job.Status, &containerID, &exitCode,
		&cpuLimit, &memoryLimit, &maxRetries, &job.CreatedAt, &startedAt, &finishedAt,
	)

	if err != nil {
		return nil, err
	}

	// Manejar valores NULL
	if containerID.Valid {
		job.ContainerID = containerID.String
	}
	if exitCode.Valid {
		job.ExitCode = int(exitCode.Int64)
	}
	if cpuLimit.Valid {
		job.CPULimit = cpuLimit.String
	}
	if memoryLimit.Valid {
		job.MemoryLimit = memoryLimit.String
	}
	if maxRetries.Valid {
		job.MaxRetries = int(maxRetries.Int64)
	}
	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if finishedAt.Valid {
		job.FinishedAt = &finishedAt.Time
	}

	return job, nil
}

// ListJobs lista todos los jobs con filtros opcionales
func (d *Database) ListJobs(status string, limit int) ([]*Job, error) {
	query := "SELECT id, image, command, status, container_id, exit_code, cpu_limit, memory_limit, max_retries, created_at, started_at, finished_at FROM jobs"
	args := []interface{}{}

	if status != "" {
		query += " WHERE status = ?"
		args = append(args, status)
	}

	query += " ORDER BY created_at DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*Job
	for rows.Next() {
		job := &Job{}
		var containerID, cpuLimit, memoryLimit sql.NullString
		var exitCode, maxRetries sql.NullInt64
		var startedAt, finishedAt sql.NullTime

		err := rows.Scan(
			&job.ID, &job.Image, &job.Command, &job.Status, &containerID, &exitCode,
			&cpuLimit, &memoryLimit, &maxRetries, &job.CreatedAt, &startedAt, &finishedAt,
		)
		if err != nil {
			return nil, err
		}

		// Manejar valores NULL
		if containerID.Valid {
			job.ContainerID = containerID.String
		}
		if exitCode.Valid {
			job.ExitCode = int(exitCode.Int64)
		}
		if cpuLimit.Valid {
			job.CPULimit = cpuLimit.String
		}
		if memoryLimit.Valid {
			job.MemoryLimit = memoryLimit.String
		}
		if maxRetries.Valid {
			job.MaxRetries = int(maxRetries.Int64)
		}
		if startedAt.Valid {
			job.StartedAt = &startedAt.Time
		}
		if finishedAt.Valid {
			job.FinishedAt = &finishedAt.Time
		}

		jobs = append(jobs, job)
	}

	return jobs, rows.Err()
}

// SaveLog guarda una entrada de log
func (d *Database) SaveLog(log *LogEntry) error {
	query := "INSERT INTO logs (job_id, timestamp, stream, message) VALUES (?, ?, ?, ?)"
	_, err := d.db.Exec(query, log.JobID, log.Timestamp, log.Stream, log.Message)
	return err
}

// GetLogs obtiene los logs de un job
func (d *Database) GetLogs(jobID string) ([]*LogEntry, error) {
	query := "SELECT id, job_id, timestamp, stream, message FROM logs WHERE job_id = ? ORDER BY timestamp ASC"

	rows, err := d.db.Query(query, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*LogEntry
	for rows.Next() {
		log := &LogEntry{}
		var id int64
		err := rows.Scan(&id, &log.JobID, &log.Timestamp, &log.Stream, &log.Message)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, rows.Err()
}

// UpdateJobStatus actualiza solo el estado de un job
func (d *Database) UpdateJobStatus(jobID string, status JobStatus) error {
	query := "UPDATE jobs SET status = ? WHERE id = ?"
	_, err := d.db.Exec(query, status, jobID)
	return err
}

// Close cierra la conexión a la base de datos
func (d *Database) Close() error {
	return d.db.Close()
}
