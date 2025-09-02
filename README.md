# mcpserver-go

Servidor MCP en Go (plantilla inicial)

Este repositorio está listo para iniciar un servidor MCP (Model Context Protocol) implementado en Go. Aún no contiene código fuente; este README sirve como punto de partida para documentar el proyecto y guiar los próximos pasos.

## Requisitos

- Go 1.22+ (recomendado)
- Git

## Estructura del proyecto (propuesta)

```
/ (raíz)
├─ cmd/                # Ejecutables del servidor (main)
├─ pkg/                # Paquetes reutilizables
├─ internal/           # Lógica interna del servidor MCP
├─ api/                # Definiciones/protocolos, tipos y contratos
├─ configs/            # Archivos de configuración
├─ scripts/            # Scripts de desarrollo/CI
└─ README.md
```

## Primeros pasos

1. Inicializa el módulo Go:
   ```bash
   go mod init github.com/jgzzl/mcpserver-go
   go mod tidy
   ```
2. Crea el entrypoint en `cmd/server/main.go` con un servidor mínimo.
3. Define interfaces MCP en `api/` y la implementación en `internal/`.

## Desarrollo

- Formato/lint:
  ```bash
  go fmt ./...
  go vet ./...
  ```
- Tests:
  ```bash
  go test ./...
  ```

## Scripts útiles (sugeridos)

- `scripts/dev.sh`: arranque en modo desarrollo (hot-reload con `air` o similar)
- `scripts/build.sh`: compilación binaria
- `scripts/test.sh`: ejecución de pruebas

## Configuración

- Usa variables de entorno para credenciales y puertos.
- Puedes agregar un archivo `.env` y cargarlo con una librería como `github.com/joho/godotenv` (opcional).

## Roadmap

- [ ] Crear `cmd/server/main.go`
- [ ] Implementar protocolo MCP básico (handshake, capabilities)
- [ ] Endpoints/handlers MCP
- [ ] Observabilidad (logs, métricas)
- [ ] Dockerfile + CI/CD

## Licencia

Este proyecto puede publicarse bajo MIT (o la licencia que elijas). Añade un archivo `LICENSE` si corresponde.

## Contacto

- Autor: JGZZL
- Twitter/GitHub: @jgzzl

— Última actualización: 2025-08-31
