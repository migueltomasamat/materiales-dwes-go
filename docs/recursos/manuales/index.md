# Manuales adicionales

Guías prácticas paso a paso para configurar el entorno de aula y trabajar con solvencia durante todo el curso en **Go 1.27** y **Laravel for Go**.

| Manual | Contenido principal | Unidades |
| :--- | :--- | :---: |
| [**Instalación de Go, GoLand y VS Code**](instalacion-go-goland-vscode.md) | Instalación de Go 1.27, `gopls`, Delve (`dlv`), comparativa GoLand vs VS Code (sin necesidad de compilador C). | UD1–UD9 |
| [**Guía de `go mod`, `gofmt`, `go vet` y `-race`**](go-mod-vet-testing.md) | Módulos Go, caché compartida / `go mod vendor` para modo *offline*, formato oficial, análisis estático y detector de carreras. | UD1–UD9 |
| [**Flujo de trabajo con Git y GitHub**](git-github.md) | Ramas, *commits* semánticos, `.gitignore` para Go (`bin/`, `node_modules/`, `.env`, `*.sqlite`) y Pull Requests. | UD1–UD9 |
| [**Laravel for Go CLI, SQLite y Docker**](laravel-go-cli-docker.md) | Instalación de `laravel` CLI, creación de proyectos `--go`, SQLite puro Go en tests y Docker PostgreSQL 18 + Redis. | UD6–UD9 |
| [**Guía rápida de Goroutines y `context.Context`**](goroutines-context-guia.md) | Cómo atiende `net/http` cada petición en una goroutine, `sync.RWMutex`, cancelación con `context.Context` y detección con `-race`. | UD5–UD9 |
