# 📚 Job Runner - Índice de Documentación

Bienvenido al sistema **Job Runner CLI + Docker Executor**. Este índice te ayudará a encontrar rápidamente la información que necesitas.

## 🚀 Inicio Rápido

**¿Primera vez usando Job Runner?** → [QUICK_START.md](QUICK_START.md)
- Instalación en 5 minutos
- Comandos esenciales
- Ejemplos prácticos

## 📖 Documentación Principal

### [README.md](README.md) - Documentación Completa
- Características del sistema
- Instalación detallada
- Guía de uso completa
- Formato de workflows YAML
- Casos de uso
- Troubleshooting

### [ARCHITECTURE.md](ARCHITECTURE.md) - Arquitectura Técnica
- Componentes del sistema
- Flujos de ejecución
- Decisiones de diseño
- Patrones de concurrencia
- Extensibilidad

## 🎯 Por Tipo de Usuario

### 👤 Usuario Final
1. [QUICK_START.md](QUICK_START.md) - Empieza aquí
2. [README.md](README.md) - Documentación completa
3. [examples/](examples/) - Workflows de ejemplo

### 👨‍💻 Desarrollador
1. [ARCHITECTURE.md](ARCHITECTURE.md) - Arquitectura del sistema
2. [internal/](internal/) - Código fuente organizado
3. Tests: `internal/workflow/parser_test.go`

### 🔧 DevOps / SysAdmin
1. [Makefile](Makefile) - Comandos de build
2. [install.sh](install.sh) - Script de instalación
3. [README.md#configuración-avanzada](README.md) - Configuración

## 📁 Estructura del Proyecto

```
jobrunner/
├── 📄 INDEX.md              ← Estás aquí
├── 📄 QUICK_START.md        ← Guía rápida
├── 📄 README.md             ← Documentación principal
├── 📄 ARCHITECTURE.md       ← Arquitectura técnica
├── 📄 LICENSE               ← Licencia MIT
├── 📄 Makefile              ← Comandos de build
├── 🔧 install.sh            ← Script de instalación
├── 📄 go.mod                ← Dependencias
├── 📄 .gitignore            ← Archivos ignorados
│
├── 📂 cmd/
│   └── jobrunner/main.go    ← Punto de entrada
│
├── 📂 internal/
│   ├── cli/                 ← Comandos CLI
│   ├── executor/            ← Ejecución Docker
│   ├── storage/             ← Persistencia
│   ├── workflow/            ← Parser YAML
│   └── config/              ← Configuración
│
└── 📂 examples/
    ├── workflow.yaml        ← Ejemplo básico
    └── ml-pipeline.yaml     ← Pipeline ML
```

## 🎓 Guías por Escenario

### Ejecutar tu primer job
```bash
jr run --image alpine --cmd "echo Hello"
```
Ver: [QUICK_START.md#paso-3-primer-job](QUICK_START.md)

### Crear un workflow
1. Ver formato YAML: [README.md#formato-de-workflow-yaml](README.md)
2. Ejemplos: [examples/workflow.yaml](examples/workflow.yaml)
3. Ejecutar: `jr run --workflow mi-workflow.yaml`

### Monitorear jobs
```bash
jr list                    # Ver todos
jr list --status running   # Solo corriendo
jr logs <job-id>          # Ver logs
```
Ver: [README.md#comandos-principales](README.md)

### Configurar recursos
```yaml
resources:
  cpu_limit: "1.0"
  memory_limit: "512m"
```
Ver: [README.md#configuración-avanzada](README.md)

## 🔍 Búsqueda Rápida

| Necesito... | Ve a... |
|------------|---------|
| Instalar el sistema | [install.sh](install.sh) o [QUICK_START.md](QUICK_START.md) |
| Comandos básicos | [QUICK_START.md#comandos-esenciales](QUICK_START.md) |
| Crear workflows | [README.md#formato-de-workflow-yaml](README.md) |
| Ejemplos de uso | [examples/](examples/) |
| Solucionar problemas | [README.md#troubleshooting](README.md) |
| Entender arquitectura | [ARCHITECTURE.md](ARCHITECTURE.md) |
| Contribuir código | [ARCHITECTURE.md#extensibilidad](ARCHITECTURE.md) |
| Límites de recursos | [README.md#configuración-avanzada](README.md) |

## 🛠️ Comandos de Referencia Rápida

### Instalación
```bash
./install.sh              # Instalación automatizada
make build               # Compilar manualmente
make install             # Instalar en sistema
```

### Ejecución
```bash
jr run --image <img> --cmd "<cmd>"     # Job simple
jr run --workflow file.yaml            # Workflow
jr list                                # Listar jobs
jr logs <id>                          # Ver logs
jr kill <id>                          # Detener job
```

### Desarrollo
```bash
make build               # Compilar
make test                # Tests
make clean               # Limpiar
make help                # Ver ayuda
```

## 📊 Ejemplos Incluidos

### [workflow.yaml](examples/workflow.yaml)
Pipeline de procesamiento de datos con 5 etapas y dependencias.

### [ml-pipeline.yaml](examples/ml-pipeline.yaml)
Pipeline completo de Machine Learning: preparación, entrenamiento, evaluación.

## ❓ FAQ Rápido

**P: ¿Cómo instalo Job Runner?**
R: `./install.sh` o ver [QUICK_START.md](QUICK_START.md)

**P: ¿Dónde se guardan los datos?**
R: `~/.jobrunner/jobs.db` (SQLite)

**P: ¿Cómo limito CPU/memoria?**
R: `--cpu 1.0 --memory 512m` o en YAML. Ver [README.md](README.md)

**P: ¿Cómo funcionan las dependencias?**
R: Ver [ARCHITECTURE.md#workflow-layer](ARCHITECTURE.md)

**P: ¿Puedo ejecutar jobs en paralelo?**
R: Sí, usa `--workers N` o configura en workflow YAML

## 🤝 Contribuir

Interesado en contribuir? Ver:
- [ARCHITECTURE.md#extensibilidad](ARCHITECTURE.md) - Cómo extender
- [README.md#contribuciones](README.md) - Guidelines

## 📧 Soporte

- **Issues**: Reporta bugs en GitHub
- **Preguntas**: Revisa [README.md#troubleshooting](README.md)
- **Features**: Sugiere mejoras via Pull Request

## 🔗 Enlaces Externos

- [Docker Documentation](https://docs.docker.com/)
- [Go Documentation](https://golang.org/doc/)
- [Cobra CLI](https://github.com/spf13/cobra)

---

**Última actualización**: Diciembre 2024
**Versión**: 1.0.0
**Autor**: Fabricio
**Licencia**: MIT

---

💡 **Tip**: Si es tu primera vez, empieza con [QUICK_START.md](QUICK_START.md)
