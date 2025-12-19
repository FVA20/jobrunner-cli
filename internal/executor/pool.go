package executor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fabricio/jobrunner/internal/storage"
)

// WorkerPool maneja la ejecución concurrente de jobs
type WorkerPool struct {
	maxWorkers int
	executor   *DockerExecutor
	db         *storage.Database
	jobs       chan *storage.Job
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewWorkerPool crea un nuevo pool de workers
func NewWorkerPool(maxWorkers int, executor *DockerExecutor, db *storage.Database) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		maxWorkers: maxWorkers,
		executor:   executor,
		db:         db,
		jobs:       make(chan *storage.Job, maxWorkers*2),
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start inicia los workers
func (p *WorkerPool) Start() {
	for i := 0; i < p.maxWorkers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// worker procesa jobs de la cola
func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case <-p.ctx.Done():
			return
		case job, ok := <-p.jobs:
			if !ok {
				return
			}
			p.processJob(job, id)
		}
	}
}

// processJob ejecuta un job con manejo de reintentos
func (p *WorkerPool) processJob(job *storage.Job, workerID int) {
	fmt.Printf("[Worker %d] Processing job %s\n", workerID, job.ID)

	for attempt := 0; attempt <= job.MaxRetries; attempt++ {
		if attempt > 0 {
			fmt.Printf("[Worker %d] Retry %d/%d for job %s\n",
				workerID, attempt, job.MaxRetries, job.ID)

			// Esperar antes de reintentar (exponential backoff)
			backoff := time.Duration(attempt*attempt) * time.Second
			time.Sleep(backoff)

			job.Retries = attempt
			p.db.SaveJob(job)
		}
		// Crear contexto con timeout de 5 minutos para el job
		jobCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		err := p.executor.ExecuteJob(jobCtx, job)

		if err == nil && job.Status == storage.StatusCompleted {
			fmt.Printf("[Worker %d] Job %s completed successfully\n", workerID, job.ID)
			return
		}

		if err != nil {
			fmt.Printf("[Worker %d] Job %s failed: %v\n", workerID, job.ID, err)
		}

		// Si fue killed, no reintentar
		if job.Status == storage.StatusKilled {
			fmt.Printf("[Worker %d] Job %s was killed\n", workerID, job.ID)
			return
		}
	}

	// Todos los reintentos fallaron
	fmt.Printf("[Worker %d] Job %s failed after %d retries\n",
		workerID, job.ID, job.MaxRetries)
}

// Submit agrega un job a la cola
func (p *WorkerPool) Submit(job *storage.Job) error {
	select {
	case p.jobs <- job:
		return nil
	case <-p.ctx.Done():
		return fmt.Errorf("worker pool is shutting down")
	default:
		return fmt.Errorf("job queue is full")
	}
}

// Stop detiene el pool de workers
func (p *WorkerPool) Stop() {
	close(p.jobs)
	p.cancel()
	p.wg.Wait()
}

// WaitAll espera a que todos los jobs terminen
func (p *WorkerPool) WaitAll() {
	// Esperar a que la cola se vacíe
	for len(p.jobs) > 0 {
		time.Sleep(100 * time.Millisecond)
	}

	// Dar tiempo a los workers para terminar
	time.Sleep(500 * time.Millisecond)
}

// GetQueueSize retorna el número de jobs en cola
func (p *WorkerPool) GetQueueSize() int {
	return len(p.jobs)
}
