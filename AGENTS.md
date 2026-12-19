# Instrucciones para agentes de IA (`materiales-dwes-go`)

Este repositorio contiene la **edición en Go 1.27 + Laravel for Go (beta)** de los apuntes públicos del módulo **Desarrollo Web en Entorno Servidor (DWES · 2.º DAW)**, construida con **Zensical** y desplegada en **GitHub Pages** (`.github/workflows/docs.yml`).

## Reglas editoriales y técnicas del proyecto

1. **Mantenimiento curso a curso:** antes de actualizar Go, dependencias o `go.laravel.com` (`v0.4.x` → `v0.5+`/`v1.0`), consulta [`MANTENIMIENTO_CURSOS.md`](./MANTENIMIENTO_CURSOS.md) y el documento interno [`DUDAS_IMPLEMENTACION_GO.md`](./DUDAS_IMPLEMENTACION_GO.md) *(documento interno docente: **nunca** enlazarlo ni publicarlo en `docs/`)*.
2. **Proyectos Go reales en `proyectos-go/`:**
   - `proyectos-go/netflix-go/` (UD2–UD5 + arranque de UD6): Go 1.27 puro sin framework web (`net/http`, `html/template`, `log/slog`, `sync.RWMutex`, Argon2id y `database/sql` + `modernc.org/sqlite`). Debe pasar `go vet ./... && go test -race ./...`.
   - `proyectos-go/inmobiliaria-laravel-go/` (UD6–UD9): portal **DAWmobiliaria** sobre **Laravel for Go `v0.4.0`** (`sqlite.Driver` en memoria en tests + `postgres.Driver` en producción). Debe pasar `go vet ./... && go test -race ./...`.
   - **Nunca inventar APIs de Laravel for Go** copiando PHP o Rust: contrastar siempre con el código y los tests reales en `proyectos-go/inmobiliaria-laravel-go/`.
3. **Estructura de páginas:** Guía (`docs/guia/index.md`), cada UD (`docs/temario/udXX/index.md`) y cada Boletín (`docs/ejercicios/udXX.md`) en **una sola página** con `hide: [navigation]`. No crear *Temporalización*, *Recuperación*, *Horarios* ni páginas internas de dudas docentes en `docs/`.
4. **Iconos y estilos:** `zensical.toml` mantiene `pymdownx.emoji` (`to_svg`/`twemoji`) activo y `docs/stylesheets/extra.css` aplica tablas al **100 % de ancho** con encabezado azul marino.
5. **Figuras interactivas (`docs/assets/udXX/*.html`):** HTML 100 % autocontenido (sin CDNs), con `anatomy-theme`, `anatomy-resize` + `ResizeObserver`, controles por clic y botón **`▶ Play`** (2 s entre pasos).
6. **Compilación y despliegue:** antes de `commit`/`push`, verificar `go vet` + `go test -race` en ambos proyectos y `uvx zensical build --clean` (`No issues found`) + `audit_site.py audit`.
