# Registro de cambios (`materiales-dwes-go`)

Este proyecto sigue [Versionado Semántico 2.0.0](https://semver.org/lang/es/).

## [0.1.0-alpha.1] - 2026-12-19

### Añadido

- **Repositorio independiente en Go (`materiales-dwes-go`)** desacoplado de las ediciones en PHP (`materiales-dwes` v1.0.0) y Rust (`materiales-dwes-rust`).
- **Dos proyectos Go 1.27 reales y verificados (`go vet ./... && go test -race ./...`):**
  - `proyectos-go/netflix-go/` *(UD2–UD5 + arranque de UD6 · **5/5 tests OK**)*: catálogo audiovisual sin framework web usando `net/http` (`http.ServeMux`), plantillas `html/template` embebidas (`//go:embed`, auto-escape XSS), composición mediante *struct embedding* e interfaces implícitas, `sync.RWMutex`, Argon2id, `log/slog` y `RepositorioSqlite` sobre `database/sql` + `modernc.org/sqlite` (sin CGO) con sentencias preparadas `?`, prueba anti-SQLi y columna `BLOB`.
  - `proyectos-go/inmobiliaria-laravel-go/` *(UD6–UD9 · **8/8 tests OK**)*: portal inmobiliario **DAWmobiliaria** sobre **Laravel for Go `v0.4.0` (beta)** (`sqlite.Driver` en memoria en tests + `postgres.Driver` en producción), con migraciones *forward-only*, modelos `model.Model`, `model.Query[T]()` con `.With(...)` sin N+1, validación `r.Validate[T]()`, guard *stateless* `auth.Via(apitokens.User)`, políticas `auth.Ability[User]`, `middleware.ThrottlePerMinute(60)`, cola `jobs.SincronizarCatastro`, dominio DDD puro (`domain/catastro.go`), workflow duradero `workflows.PublicarInmueble` (`run.Step`/`run.Do`), consulta analítica BI con CTE + `RANK() OVER` (`/api/bi/mercado`) y suite `laraveltest`.
- **Temario completo (UD1–UD9), 9 boletines y 9 rúbricas `RA1`–`RA9`** (66 criterios × 5 niveles) adaptadas íntegramente a Go 1.27 y Laravel for Go `v0.4.0`.
- **15 figuras interactivas HTML autocontenidas** (8 agnósticas en UD1 + **7 nuevas específicas de Go**: ecosistema Go, punteros/slices/maps, composición e interfaces implícitas, goroutines/`context.Context`, modelos/migraciones en Laravel Go, ciclo HTTP Laravel Go y arquitectura a escala en Go).
- **Documento interno de revisión docente (`DUDAS_IMPLEMENTACION_GO.md`)** mantenido en la raíz del repositorio sin publicar en el sitio web del alumnado.
