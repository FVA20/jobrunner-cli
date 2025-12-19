# Arquitectura Técnica - Job Runner

## 📐 Visión General

Job Runner es un sistema de ejecución de trabajos distribuidos basado en contenedores Docker, diseñado con una arquitectura modular, escalable y mantenible.

## 🏗️ Componentes Principales

### 1. CLI Layer (Command Line Interface)

**Ubicación**: `internal/cli/`

**Responsabilidades**:
- Parseo de argumentos y flags
- Validación de entrada del usuario
- Orquestación de comandos
- Formateo de salida

**Componentes**:
- `root.go`: Comando raíz y configuración global
- `run.go`: Ejecución de jobs individuales y workflows
- `list.go`: Listado y filtrado de jobs
- `logs.go`: Visualización de logs
- `kill.go`: Terminación de jobs

**Tecnología**: Cobra CLI framework

### 2. Executor Layer

**Ubicación**: `internal/executor/`

**Responsabilidades**:
- Interacción con Docker Engine API
- Gestión del ciclo de vida de contenedores
- Captura de logs en tiempo real
- Aplicación de límites de recursos

**Componentes**:

#### 2.1 Docker Executor (`docker.go`)
```go
type DockerExecutor struct {
    client *client.Client
    db     *storage.Database
}
```

**Funciones clave**:
- `ExecuteJob()`: Crea y ejecuta contenedor
- `captureLogs()`: Captura stdout/stderr
- `KillJob()`: Detiene contenedor
- `cleanupContainer()`: Limpia recursos

**Manejo de recursos**:
- CPU: CPUQuota = CPUPeriod * cores
- Memory: Conversión de unidades (k, m, g)

#### 2.2 Worker Pool (`pool.go`)
```go
type WorkerPool struct {
    maxWorkers int
    jobs       chan *storage.Job
    wg         sync.WaitGroup
    ctx        context.Context
}
```

**Patrón**: Worker Pool con buffered channel

**Características**:
- Concurrencia limitada y configurable
- Cola de jobs con buffer
- Graceful shutdown
- Context-based cancellation

**Algoritmo de reintentos**:
```
backoff = attempt² segundos
maxAttempts = job.MaxRetries
```

### 3. Storage Layer

**Ubicación**: `internal/storage/`

**Responsabilidades**:
- Persistencia de estado
- Historial de ejecución
- Almacenamiento de logs

**Tecnología**: SQLite

**Esquema de base de datos**:

```sql
-- Tabla de jobs
CREATE TABLE jobs (
    id TEXT PRIMARY KEY,
    image TEXT NOT NULL,
    command TEXT NOT NULL,
    status TEXT NOT NULL,
    container_id TEXT,
    exit_code INTEGER DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    retries INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    cpu_limit TEXT,
    memory_limit TEXT
);

-- Tabla de logs
CREATE TABLE logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    job_id TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    stream TEXT NOT NULL,
    message TEXT NOT NULL,
    FOREIGN KEY (job_id) REFERENCES jobs(id)
);
```

**Índices**:
- `idx_jobs_status`: Filtrado rápido por estado
- `idx_jobs_created_at`: Ordenamiento temporal
- `idx_logs_job_id`: Búsqueda de logs por job

### 4. Workflow Layer

**Ubicación**: `internal/workflow/`

**Responsabilidades**:
- Parseo de archivos YAML
- Validación de estructura
- Resolución de dependencias
- Cálculo de orden de ejecución

**Algoritmo de ejecución**:

```
1. Parsear YAML
2. Validar sintaxis y dependencias
3. Topological Sort → Niveles de ejecución
4. Ejecutar por niveles (paralelo dentro del nivel)
5. Verificar éxito antes de siguiente nivel
```

**Estructura YAML**:
```yaml
name: string
description: string (optional)
config:
  max_workers: int
  max_retries: int
jobs:
  - name: string
    image: string
    command: string
    depends_on: []string
    resources:
      cpu_limit: string
      memory_limit: string
    retries: int
```

### 5. Configuration Layer

**Ubicación**: `internal/config/`

**Configuración por defecto**:
```go
DatabasePath: ~/.jobrunner/jobs.db
MaxWorkers: 3
MaxRetries: 3
LogLevel: info
```

## 🔄 Flujo de Ejecución

### Job Individual

```
1. Usuario ejecuta: jr run --image alpine --cmd "echo test"
   ↓
2. CLI valida parámetros
   ↓
3. Crea objeto Job con ID único
   ↓
4. Guarda en DB con status=pending
   ↓
5. Inicia Worker Pool
   ↓
6. Submit job a la cola
   ↓
7. Worker procesa job:
   a. Actualiza status=running
   b. Crea contenedor Docker
   c. Inicia contenedor
   d. Goroutine captura logs
   e. Espera finalización
   f. Actualiza status final
   g. Limpia contenedor
   ↓
8. Usuario ve resultado
```

### Workflow

```
1. Usuario ejecuta: jr run --workflow file.yaml
   ↓
2. Parse YAML → Workflow object
   ↓
3. Valida estructura y dependencias
   ↓
4. Topological Sort → Niveles [L0, L1, L2, ...]
   ↓
5. Para cada nivel:
   a. Crear jobs del nivel
   b. Submit todos a Worker Pool
   c. Esperar a que todos terminen
   d. Verificar éxito
   e. Si falla alguno → detener workflow
   ↓
6. Workflow completado
```

## 🔐 Manejo de Concurrencia

### Patrones utilizados:

1. **Worker Pool Pattern**
   - N goroutines workers
   - Buffered channel para jobs
   - WaitGroup para sincronización

2. **Context Propagation**
   - Cancellation cascading
   - Graceful shutdown

3. **Mutex-free design**
   - Channel-based communication
   - Immutable job states

### Ejemplo de concurrencia:

```go
// Worker Pool
for i := 0; i < maxWorkers; i++ {
    go worker(jobsChan)
}

// Submit jobs
for _, job := range jobs {
    jobsChan <- job
}

// Wait
close(jobsChan)
wg.Wait()
```

## 📊 Estados de Job

```
pending → running → completed
                 ↘ failed
                 ↘ killed
```

**Transiciones válidas**:
- pending → running (al iniciar)
- running → completed (éxito)
- running → failed (error/timeout)
- running → killed (kill manual)

## 🎯 Decisiones de Diseño

### ¿Por qué SQLite?

✅ **Ventajas**:
- Zero-configuration
- Embebido (sin servidor externo)
- Suficiente para miles de jobs
- Transaccional
- Portable

❌ **Limitaciones**:
- No apto para alta concurrencia de escritura
- No distribuido

**Alternativa futura**: PostgreSQL para escenarios enterprise

### ¿Por qué Worker Pool?

✅ **Ventajas**:
- Control de concurrencia
- Prevención de sobrecarga
- Backpressure automático
- Resource management

### ¿Por qué Cobra CLI?

✅ **Ventajas**:
- Estándar de facto en Go
- Auto-generated help
- Subcomandos anidados
- Flag parsing robusto

## 🔧 Extensibilidad

### Agregar nuevo comando:

```go
// internal/cli/nuevo.go
var nuevoCmd = &cobra.Command{
    Use: "nuevo",
    RunE: func(cmd *cobra.Command, args []string) error {
        // Implementación
        return nil
    },
}

func init() {
    rootCmd.AddCommand(nuevoCmd)
}
```

### Agregar nuevo executor:

```go
// internal/executor/kubernetes.go
type K8sExecutor struct {
    client *kubernetes.Clientset
    db     *storage.Database
}

func (e *K8sExecutor) ExecuteJob(job *storage.Job) error {
    // Implementación para Kubernetes
}
```

## 📈 Optimizaciones

### Actuales:
- Buffered channels (reduce contention)
- Índices de DB optimizados
- Reuso de conexiones Docker
- Cleanup asíncrono de contenedores

### Futuras:
- Connection pooling para DB
- Log rotation
- Métricas con Prometheus
- Distributed tracing

## 🧪 Testing Strategy

### Unit Tests
```bash
go test ./internal/workflow/
go test ./internal/storage/
```

### Integration Tests
```bash
# Requiere Docker corriendo
go test -tags=integration ./...
```

### E2E Tests
```bash
./test/e2e.sh
```

## 📦 Dependencias

### Core:
- `github.com/docker/docker`: Docker SDK
- `github.com/spf13/cobra`: CLI framework
- `github.com/mattn/go-sqlite3`: SQLite driver
- `gopkg.in/yaml.v3`: YAML parser

### Transitive:
- `github.com/docker/go-connections`: Docker networking
- `github.com/opencontainers/*`: Container specs

## 🚀 Deployment

### Binary único:
```bash
go build -o jr cmd/jobrunner/main.go
```

### Multi-platform:
```bash
GOOS=linux GOARCH=amd64 go build -o jr-linux
GOOS=darwin GOARCH=amd64 go build -o jr-mac
GOOS=windows GOARCH=amd64 go build -o jr.exe
```

## 🔮 Roadmap Técnico

### v2.0
- [ ] Distributed execution (multi-node)
- [ ] Web API (REST/gRPC)
- [ ] Kubernetes executor
- [ ] Plugin system

### v3.0
- [ ] Real-time metrics
- [ ] Advanced scheduling (cron)
- [ ] Job prioritization
- [ ] Resource quotas

---

**Diseñado y desarrollado con ❤️ por Fabricio**
