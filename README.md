# Job Runner CLI + Docker Executor

Sistema CLI para ejecutar trabajos aislados en contenedores Docker con control de estado, logs, concurrencia y sistema de reintentos.

## 🚀 Características

- ✅ **Ejecución Aislada**: Ejecuta jobs en contenedores Docker independientes
- ✅ **Control de Estado**: Seguimiento completo del ciclo de vida de los jobs
- ✅ **Logs en Tiempo Real**: Captura y almacenamiento de stdout/stderr
- ✅ **Concurrencia**: Pool de workers configurable para ejecución paralela
- ✅ **Sistema de Reintentos**: Reintentos automáticos con exponential backoff
- ✅ **Límites de Recursos**: Control de CPU y memoria por contenedor
- ✅ **Workflows YAML**: Define pipelines complejos con dependencias
- ✅ **Persistencia**: Base de datos SQLite para historial de ejecución

## 📋 Requisitos

- Go 1.21 o superior
- Docker instalado y corriendo
- Acceso al Docker daemon

## 🔧 Instalación

```bash
# Clonar el repositorio
cd jobrunner

# Descargar dependencias
go mod download

# Compilar
go build -o jr cmd/jobrunner/main.go

# Mover a PATH (opcional)
sudo mv jr /usr/local/bin/
```

## 📖 Uso

### Comandos Principales

#### 1. Ejecutar un Job Simple

```bash
# Ejecutar un comando básico
jr run --image alpine --cmd "echo Hello World"

# Con límites de recursos
jr run --image alpine --cmd "ls -la" --cpu 0.5 --memory 256m

# Con reintentos personalizados
jr run --image python:3.9 --cmd "python script.py" --max-retries 5
```

#### 2. Ejecutar Workflow desde YAML

```bash
jr run --workflow examples/workflow.yaml
```

#### 3. Listar Jobs

```bash
# Listar todos los jobs
jr list

# Filtrar por estado
jr list --status running
jr list --status completed
jr list --status failed

# Limitar resultados
jr list --limit 10
```

#### 4. Ver Logs

```bash
# Ver logs de un job específico
jr logs abc123

# Seguir logs en tiempo real (job en ejecución)
jr logs abc123 --follow
```

#### 5. Detener un Job

```bash
jr kill abc123
```

### Opciones Globales

```bash
# Configurar número de workers
jr run --workers 5 --image alpine --cmd "echo test"

# Configurar reintentos globales
jr --retries 5 run --image alpine --cmd "echo test"
```

## 📝 Formato de Workflow YAML

```yaml
name: Mi Pipeline
description: Descripción del workflow

config:
  max_workers: 4      # Workers concurrentes
  max_retries: 2      # Reintentos por defecto

jobs:
  # Job independiente
  - name: job1
    image: alpine:latest
    command: echo "Hello"
    resources:
      cpu_limit: "0.5"
      memory_limit: "256m"
    retries: 3

  # Job con dependencias
  - name: job2
    image: python:3.9
    command: python script.py
    depends_on:
      - job1
    resources:
      cpu_limit: "1.0"
      memory_limit: "512m"
    environment:
      ENV_VAR: value

  # Jobs paralelos (mismo nivel de dependencia)
  - name: job3
    image: node:16
    command: node app.js
    depends_on:
      - job1

  # Job final (depende de múltiples jobs)
  - name: job4
    image: alpine:latest
    command: sh script.sh
    depends_on:
      - job2
      - job3
```

## 🏗️ Arquitectura

```
jobrunner/
├── cmd/
│   └── jobrunner/
│       └── main.go              # Punto de entrada
├── internal/
│   ├── cli/                     # Comandos CLI
│   │   ├── root.go             # Comando raíz
│   │   ├── run.go              # Ejecutar jobs
│   │   ├── list.go             # Listar jobs
│   │   ├── logs.go             # Ver logs
│   │   └── kill.go             # Detener jobs
│   ├── executor/                # Motor de ejecución
│   │   ├── docker.go           # Integración Docker API
│   │   └── pool.go             # Pool de workers
│   ├── storage/                 # Capa de persistencia
│   │   ├── database.go         # SQLite
│   │   └── models.go           # Modelos de datos
│   ├── workflow/                # Parser de workflows
│   │   └── parser.go           # YAML parser
│   └── config/                  # Configuración
│       └── config.go           # Config management
├── examples/
│   └── workflow.yaml            # Ejemplo de workflow
└── README.md
```

### Componentes Principales

#### 1. **Docker Executor**
- Maneja la integración con Docker Engine API
- Crea y gestiona contenedores
- Captura logs en tiempo real
- Aplica límites de recursos

#### 2. **Worker Pool**
- Pool de workers concurrentes
- Cola de jobs con buffering
- Sistema de reintentos con exponential backoff
- Manejo de errores y timeouts

#### 3. **Storage Layer**
- Base de datos SQLite para persistencia
- Almacena historial de jobs
- Guarda logs capturados
- Índices optimizados para consultas

#### 4. **Workflow Parser**
- Parsea archivos YAML
- Valida estructura y dependencias
- Calcula orden de ejecución (topological sort)
- Soporta ejecución paralela por niveles

## 🔄 Estados de Jobs

| Estado | Descripción |
|--------|-------------|
| `pending` | Job creado, esperando ejecución |
| `running` | Job en ejecución |
| `completed` | Job completado exitosamente |
| `failed` | Job falló (incluso después de reintentos) |
| `killed` | Job detenido manualmente |

## 💾 Persistencia

Los datos se almacenan en `~/.jobrunner/jobs.db`

**Tablas:**
- `jobs`: Historial de jobs ejecutados
- `logs`: Logs capturados de cada job

## 🧪 Ejemplos de Uso

### Ejemplo 1: Pipeline de Procesamiento de Datos

```bash
jr run --workflow examples/data-pipeline.yaml
```

### Ejemplo 2: Job con Recursos Limitados

```bash
jr run \
  --image python:3.9 \
  --cmd "python train_model.py" \
  --cpu 2.0 \
  --memory 4g \
  --max-retries 3
```

### Ejemplo 3: Monitorear Jobs en Tiempo Real

```bash
# Terminal 1: Ejecutar workflow
jr run --workflow pipeline.yaml

# Terminal 2: Monitorear jobs
watch -n 1 'jr list --status running'

# Terminal 3: Ver logs de un job específico
jr logs abc123 --follow
```

## 🎯 Casos de Uso

1. **CI/CD Pipelines**: Ejecutar builds, tests y deployments
2. **Data Processing**: ETL jobs con dependencias
3. **Machine Learning**: Training jobs con límites de recursos
4. **Batch Processing**: Procesamiento paralelo de tareas
5. **Testing**: Ejecutar suites de tests en contenedores aislados

## ⚙️ Configuración Avanzada

### Límites de Recursos

#### CPU
```yaml
resources:
  cpu_limit: "0.5"   # 50% de 1 CPU
  cpu_limit: "1.0"   # 1 CPU completo
  cpu_limit: "2.5"   # 2.5 CPUs
```

#### Memoria
```yaml
resources:
  memory_limit: "256m"   # 256 megabytes
  memory_limit: "1g"     # 1 gigabyte
  memory_limit: "512m"   # 512 megabytes
```

### Sistema de Reintentos

- **Exponential Backoff**: Tiempo de espera = intento² segundos
- **Configurable**: Por job o global
- **Logs**: Cada reintento se registra

## 🔍 Troubleshooting

### Error: "Cannot connect to Docker daemon"

```bash
# Verificar que Docker está corriendo
docker ps

# En Linux, agregar usuario al grupo docker
sudo usermod -aG docker $USER
```

### Error: "Job queue is full"

Aumentar el número de workers:
```bash
jr run --workers 10 --workflow pipeline.yaml
```

### Ver Logs de Debugging

Los logs del sistema se guardan en la base de datos. Para ver errores:
```bash
jr logs <job-id>
```

## 📊 Performance

- **Workers**: 1-20 (recomendado: 3-5)
- **Jobs concurrentes**: Limitado por workers
- **Overhead**: ~50-100ms por job
- **Escalabilidad**: Miles de jobs por hora

## 🛡️ Seguridad

- ✅ Jobs aislados en contenedores
- ✅ Límites de recursos configurables
- ✅ No requiere permisos root (si Docker está configurado)
- ⚠️ Los contenedores tienen acceso a Docker socket

## 🚧 Futuras Mejoras

- [ ] Web UI para visualización
- [ ] Notificaciones (email, Slack)
- [ ] Métricas y estadísticas
- [ ] Scheduling (cron-like)
- [ ] Distributed execution
- [ ] Plugins system

## 📄 Licencia

MIT License - ver LICENSE file

## 🤝 Contribuciones

Las contribuciones son bienvenidas. Por favor:

1. Fork el proyecto
2. Crea una rama (`git checkout -b feature/amazing`)
3. Commit tus cambios (`git commit -m 'Add amazing feature'`)
4. Push a la rama (`git push origin feature/amazing`)
5. Abre un Pull Request

## 📧 Soporte

Para reportar bugs o solicitar features, abre un issue en GitHub.

---

**Desarrollado por Fabricio** 🚀
