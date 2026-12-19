# Mantenimiento curso a curso (`materiales-dwes-go`)

Guía técnica para revisar y actualizar las versiones de **Go** y **Laravel for Go (`go.laravel.com`)** al iniciar cada curso escolar.

## Versiones vigentes (`v0.1.0-alpha.1`)

| Componente | Versión actual | Dónde se referencia |
| :--- | :--- | :--- |
| **Go** | `1.27.5` (`go 1.27`) | `proyectos-go/*/go.mod`, UD1–UD9, Recursos |
| **Laravel for Go** | `go.laravel.com v0.4.0` (beta) + `laravel` CLI `0.5.2` | `proyectos-go/inmobiliaria-laravel-go/go.mod`, UD6–UD9 |
| **Docker base Go** | `golang:1.27-bookworm` *(multi-stage a `debian:bookworm-slim` o `distroless`)* | UD1, UD6, UD9, Manuales |
| **Bases de datos** | SQLite puro Go (`sqlite.Driver` / `modernc.org/sqlite`, sin CGO) + PostgreSQL `18` + Redis `8` | UD6–UD9, `netflix-go`, `inmobiliaria-laravel-go` |
| **Frontend Inertia** | Inertia v3 + React 19 + Vite | UD7, `inmobiliaria-laravel-go` |
| **Versión de apuntes** | `0.1.0-alpha.1` | `VERSION`, `CHANGELOG.md`, `docs/versiones.md`, `docs/index.md`, `zensical.toml` |

## Checklist de revisión anual

1. **Actualizar y congelar `go.sum` al inicio de curso:** actualizar `go.laravel.com` a la versión estable vigente (apuesta directa por Laravel for Go), validar en el entorno Docker del aula y congelar `go.mod`/`go.sum` durante todo el año académico.
2. **Ejecutar las suites reales con detector de carreras:**
   - `cd proyectos-go/netflix-go && go vet ./... && go test -race ./...`
   - `cd proyectos-go/inmobiliaria-laravel-go && go vet ./... && go test -race ./...`
3. **Revisar la guía interna** [`DUDAS_IMPLEMENTACION_GO.md`](./DUDAS_IMPLEMENTACION_GO.md) (solo en la raíz; no publicar en `docs/`).
4. **Compilar y auditar Zensical:** `uvx zensical build --clean` (`No issues found`) y `audit_site.py audit`.
5. **Publicar nueva versión SemVer:** actualizar `VERSION`, `CHANGELOG.md`, `docs/versiones.md`, `docs/index.md`, `zensical.toml` y etiquetar con `git tag -a vX.Y.Z -m "..."`.
