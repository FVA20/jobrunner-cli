package workflow

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Workflow representa un workflow definido en YAML
type Workflow struct {
	Name        string         `yaml:"name"`
	Description string         `yaml:"description,omitempty"`
	Jobs        []WorkflowJob  `yaml:"jobs"`
	Config      WorkflowConfig `yaml:"config,omitempty"`
}

// WorkflowJob representa un job en el workflow
type WorkflowJob struct {
	Name        string            `yaml:"name"`
	Image       string            `yaml:"image"`
	Command     string            `yaml:"command"`
	Environment map[string]string `yaml:"environment,omitempty"`
	Resources   Resources         `yaml:"resources,omitempty"`
	Retries     int               `yaml:"retries,omitempty"`
	DependsOn   []string          `yaml:"depends_on,omitempty"`
}

// WorkflowConfig contiene configuración global del workflow
type WorkflowConfig struct {
	MaxWorkers int `yaml:"max_workers,omitempty"`
	MaxRetries int `yaml:"max_retries,omitempty"`
}

// Resources define límites de recursos
type Resources struct {
	CPULimit    string `yaml:"cpu_limit,omitempty"`
	MemoryLimit string `yaml:"memory_limit,omitempty"`
}

// ParseWorkflow lee y parsea un archivo de workflow YAML
func ParseWorkflow(path string) (*Workflow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading workflow file: %w", err)
	}

	var workflow Workflow
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		return nil, fmt.Errorf("error parsing workflow YAML: %w", err)
	}

	// Validar workflow
	if err := workflow.Validate(); err != nil {
		return nil, fmt.Errorf("invalid workflow: %w", err)
	}

	return &workflow, nil
}

// Validate valida que el workflow esté correctamente definido
func (w *Workflow) Validate() error {
	if w.Name == "" {
		return fmt.Errorf("workflow name is required")
	}

	if len(w.Jobs) == 0 {
		return fmt.Errorf("workflow must have at least one job")
	}

	// Validar jobs
	jobNames := make(map[string]bool)
	for i, job := range w.Jobs {
		if job.Name == "" {
			return fmt.Errorf("job %d: name is required", i)
		}

		if job.Image == "" {
			return fmt.Errorf("job %s: image is required", job.Name)
		}

		if job.Command == "" {
			return fmt.Errorf("job %s: command is required", job.Name)
		}

		// Verificar nombres duplicados
		if jobNames[job.Name] {
			return fmt.Errorf("duplicate job name: %s", job.Name)
		}
		jobNames[job.Name] = true
	}

	// Validar dependencias
	for _, job := range w.Jobs {
		for _, dep := range job.DependsOn {
			if !jobNames[dep] {
				return fmt.Errorf("job %s: dependency %s not found", job.Name, dep)
			}
		}
	}

	return nil
}

// GetExecutionOrder retorna el orden de ejecución de los jobs
// basado en las dependencias (topological sort simple)
func (w *Workflow) GetExecutionOrder() ([][]WorkflowJob, error) {
	// Crear mapa de jobs por nombre
	jobMap := make(map[string]*WorkflowJob)
	for i := range w.Jobs {
		jobMap[w.Jobs[i].Name] = &w.Jobs[i]
	}

	// Calcular nivel de cada job
	levels := make(map[string]int)

	var calculateLevel func(string) (int, error)
	calculateLevel = func(name string) (int, error) {
		if level, ok := levels[name]; ok {
			return level, nil
		}

		job := jobMap[name]
		maxDepLevel := -1

		for _, dep := range job.DependsOn {
			depLevel, err := calculateLevel(dep)
			if err != nil {
				return 0, err
			}
			if depLevel > maxDepLevel {
				maxDepLevel = depLevel
			}
		}

		levels[name] = maxDepLevel + 1
		return maxDepLevel + 1, nil
	}

	// Calcular niveles
	for _, job := range w.Jobs {
		if _, err := calculateLevel(job.Name); err != nil {
			return nil, err
		}
	}

	// Organizar jobs por nivel
	maxLevel := 0
	for _, level := range levels {
		if level > maxLevel {
			maxLevel = level
		}
	}

	result := make([][]WorkflowJob, maxLevel+1)
	for _, job := range w.Jobs {
		level := levels[job.Name]
		result[level] = append(result[level], job)
	}

	return result, nil
}
