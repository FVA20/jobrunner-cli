#!/bin/bash

# Job Runner - Script de Instalación Automatizada
# Este script compila e instala Job Runner en tu sistema

set -e

# Colores
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Variables
BINARY_NAME="jr"
INSTALL_PATH="/usr/local/bin"
BUILD_DIR="bin"

echo -e "${GREEN}"
echo "╔════════════════════════════════════════╗"
echo "║   Job Runner - Instalación             ║"
echo "╚════════════════════════════════════════╝"
echo -e "${NC}"

# Verificar Go
echo -e "${YELLOW}[1/5]${NC} Verificando Go..."
if ! command -v go &> /dev/null; then
    echo -e "${RED}✗ Go no está instalado${NC}"
    echo "Por favor instala Go desde: https://golang.org/dl/"
    exit 1
fi
echo -e "${GREEN}✓ Go instalado:${NC} $(go version)"

# Verificar Docker
echo -e "${YELLOW}[2/5]${NC} Verificando Docker..."
if ! command -v docker &> /dev/null; then
    echo -e "${RED}✗ Docker no está instalado${NC}"
    echo "Por favor instala Docker desde: https://docs.docker.com/get-docker/"
    exit 1
fi

if ! docker ps &> /dev/null; then
    echo -e "${YELLOW}⚠ Docker está instalado pero no está corriendo${NC}"
    echo "Por favor inicia Docker antes de continuar"
    exit 1
fi
echo -e "${GREEN}✓ Docker está corriendo${NC}"

# Descargar dependencias
echo -e "${YELLOW}[3/5]${NC} Descargando dependencias..."
go mod download
go mod tidy
echo -e "${GREEN}✓ Dependencias descargadas${NC}"

# Compilar
echo -e "${YELLOW}[4/5]${NC} Compilando Job Runner..."
mkdir -p $BUILD_DIR
go build -o $BUILD_DIR/$BINARY_NAME cmd/jobrunner/main.go
echo -e "${GREEN}✓ Compilación exitosa${NC}"

# Instalar
echo -e "${YELLOW}[5/5]${NC} Instalando en sistema..."

if [ -w "$INSTALL_PATH" ]; then
    cp $BUILD_DIR/$BINARY_NAME $INSTALL_PATH/
else
    echo "Se requieren permisos de administrador para instalar en $INSTALL_PATH"
    sudo cp $BUILD_DIR/$BINARY_NAME $INSTALL_PATH/
fi

echo -e "${GREEN}✓ Instalado en: $INSTALL_PATH/$BINARY_NAME${NC}"

# Verificar instalación
echo ""
echo -e "${GREEN}╔════════════════════════════════════════╗"
echo "║   ✓ Instalación Completada            ║"
echo "╚════════════════════════════════════════╝${NC}"
echo ""

# Ejecutar prueba
echo "Ejecutando prueba..."
$BINARY_NAME --help

echo ""
echo -e "${GREEN}¡Todo listo!${NC} Ahora puedes usar el comando '${YELLOW}jr${NC}'"
echo ""
echo "Prueba tu primer job:"
echo -e "  ${YELLOW}jr run --image alpine --cmd \"echo 'Hello World!'\"${NC}"
echo ""
echo "Para más información:"
echo -e "  ${YELLOW}jr --help${NC}"
echo -e "  Ver ${YELLOW}QUICK_START.md${NC} para una guía rápida"
echo ""
