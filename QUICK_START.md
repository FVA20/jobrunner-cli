# 🚀 Quick Start Guide - Job Runner

Guía rápida para empezar a usar Job Runner en 5 minutos.

## Paso 1: Verificar Requisitos

```bash
# Verificar que Go está instalado
go version

# Verificar que Docker está corriendo
docker ps
```

## Paso 2: Compilar

```bash
# Opción A: Usar Makefile
make build

# Opción B: Compilar manualmente
go build -o jr cmd/jobrunner/main.go
```

## Paso 3: Primer Job

```bash
# Ejecutar tu primer job
./bin/jr run --image alpine --cmd "echo 'Mi primer job!'"
```

**Salida esperada:**
```
✓ Job created: abc12345
  Image: alpine
  Command: echo 'Mi primer job!'
  Status: pending

⏳ Executing job...

✓ Job completed successfully

Use 'jr logs abc12345' to view output
```

## Paso 4: Ver el Resultado

```bash
# Ver los logs del job
./bin/jr logs abc12345
```

## Paso 5: Probar un Workflow

```bash
# Ejecutar workflow de ejemplo
./bin/jr run --workflow examples/workflow.yaml
```

## 🎯 Comandos Esenciales

### Ejecutar Jobs

```bash
# Job simple
jr run --image alpine --cmd "ls -la"

# Con límites de recursos
jr run --image python:3.9 --cmd "python script.py" --cpu 1.0 --memory 512m

# Con reintentos
jr run --image node:16 --cmd "npm test" --max-retries 5
```

### Administrar Jobs

```bash
# Listar todos los jobs
jr list

# Listar solo jobs corriendo
jr list --status running

# Ver últimos 10 jobs
jr list --limit 10

# Ver logs
jr logs <job-id>

# Detener job
jr kill <job-id>
```

### Configuración Global

```bash
# Ejecutar con más workers
jr --workers 10 run --workflow pipeline.yaml

# Configurar reintentos globales
jr --retries 5 run --image alpine --cmd "echo test"
```

## 📝 Tu Primer Workflow

Crea un archivo `mi-workflow.yaml`:

```yaml
name: Mi Primer Workflow
description: Pipeline de prueba

jobs:
  - name: preparar
    image: alpine:latest
    command: echo "Preparando datos..."
    
  - name: procesar
    image: alpine:latest
    command: echo "Procesando datos..."
    depends_on:
      - preparar
    
  - name: finalizar
    image: alpine:latest
    command: echo "Finalizando..."
    depends_on:
      - procesar
```

Ejecutar:
```bash
jr run --workflow mi-workflow.yaml
```

## 🔥 Ejemplos Prácticos

### 1. Backup de Base de Datos

```bash
jr run \
  --image postgres:15 \
  --cmd "pg_dump -U user mydb > backup.sql" \
  --max-retries 3
```

### 2. Ejecutar Tests

```bash
jr run \
  --image node:18 \
  --cmd "npm install && npm test" \
  --cpu 2.0 \
  --memory 2g
```

### 3. Procesamiento de Imágenes

```bash
jr run \
  --image python:3.9 \
  --cmd "python resize_images.py" \
  --cpu 1.5 \
  --memory 1g
```

### 4. Pipeline CI/CD

```yaml
name: CI/CD Pipeline
jobs:
  - name: checkout
    image: alpine/git
    command: git clone https://github.com/user/repo.git
    
  - name: install
    image: node:18
    command: cd repo && npm install
    depends_on: [checkout]
    
  - name: test
    image: node:18
    command: cd repo && npm test
    depends_on: [install]
    
  - name: build
    image: node:18
    command: cd repo && npm run build
    depends_on: [test]
    
  - name: deploy
    image: alpine
    command: echo "Deploying to production..."
    depends_on: [build]
```

## 🐛 Solución de Problemas

### "Cannot connect to Docker daemon"

```bash
# Iniciar Docker
sudo systemctl start docker

# O en Mac
open -a Docker
```

### "Permission denied"

```bash
# Agregar usuario al grupo docker
sudo usermod -aG docker $USER

# Cerrar sesión y volver a iniciar
```

### Ver Base de Datos

```bash
# Ubicación de la base de datos
ls -la ~/.jobrunner/

# Ver con sqlite3
sqlite3 ~/.jobrunner/jobs.db "SELECT * FROM jobs LIMIT 5;"
```

## 📚 Próximos Pasos

1. Leer el [README completo](README.md)
2. Explorar [ejemplos avanzados](examples/)
3. Crear tus propios workflows
4. Configurar límites de recursos según tus necesidades

## 💡 Tips

- Usa `--workers` para controlar concurrencia
- Configura `max_retries` para jobs críticos
- Limita CPU/memoria para evitar sobrecarga
- Usa `jr list` frecuentemente para monitorear
- Los logs se guardan automáticamente en la DB

## ❓ Ayuda

```bash
# Ver ayuda general
jr --help

# Ver ayuda de un comando específico
jr run --help
jr list --help
```

---

**¡Listo para ejecutar jobs!** 🎉

Para más información: [README.md](README.md)
