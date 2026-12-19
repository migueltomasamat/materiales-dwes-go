# Registro de cambios (`materiales-dwes-go`)

Este proyecto sigue [Versionado Semántico 2.0.0](https://semver.org/lang/es/).

## [0.1.0-alpha.3] - 2026-12-19

### Añadido

- **Contenidos mínimos exigibles (`docs/guia/index.md`):** tabla por unidad y RA (`UD1`–`UD9` / `RA1`–`RA9`), condiciones transversales mínimas de calidad y seguridad, y delimitación respecto a los contenidos de ampliación (niveles Notable y Excelente).

## [0.1.0-alpha.2] - 2026-12-19

### Cambiado

- **Validación estricta sin `_` en `netflix-go` (`internal/web/server.go`):** sustituidos `anio, _ := strconv.Atoi(...)` y `duracion, _ := strconv.Atoi(...)` por comprobaciones explícitas `if err != nil` y validación de `genero` respondiendo `422 Unprocessable Entity`, acompañado de `TestCrearPeliculaRechazaEnterosYGeneroInvalidos` (**6/6 tests OK con `-race`**) y ajuste del ejercicio 7 del boletín UD3.
- **IDE principal de aula — JetBrains GoLand:** actualizados `UD1`, el manual de instalación (`instalacion-go-goland-vscode.md`) y `pruebas-objetivas.md` para establecer **GoLand** (licencia educativa gratuita) como IDE principal del módulo —ofreciendo al alumnado una alternativa profesional a VS Code— y detallar los exámenes *offline* con `go mod vendor`.
- **Revisión docente cerrada:** registradas las 6 decisiones pedagógicas cerradas en `DUDAS_IMPLEMENTACION_GO.md` (raíz privada del repositorio, sin publicar en `docs/`).

## [0.1.0-alpha.1] - 2026-12-19

### Añadido

- **Repositorio independiente en Go (`materiales-dwes-go`)** desacoplado de las ediciones en PHP (`materiales-dwes` v1.0.0) y Rust (`materiales-dwes-rust`).
- **Dos proyectos Go 1.27 reales y verificados (`go vet ./... && go test -race ./...`):**
  - `proyectos-go/netflix-go/` *(UD2–UD5 + arranque de UD6 · **5/5 tests OK**)*: catálogo audiovisual sin framework web usando `net/http` (`http.ServeMux`), plantillas `html/template` embebidas (`//go:embed`, auto-escape XSS), composición mediante *struct embedding* e interfaces implícitas, `sync.RWMutex`, Argon2id, `log/slog` y `RepositorioSqlite` sobre `database/sql` + `modernc.org/sqlite` (sin CGO) con sentencias preparadas `?`, prueba anti-SQLi y columna `BLOB`.
  - `proyectos-go/inmobiliaria-laravel-go/` *(UD6–UD9 · **8/8 tests OK**)*: portal inmobiliario **DAWmobiliaria** sobre **Laravel for Go `v0.4.0` (beta)** (`sqlite.Driver` en memoria en tests + `postgres.Driver` en producción), con migraciones *forward-only*, modelos `model.Model`, `model.Query[T]()` con `.With(...)` sin N+1, validación `r.Validate[T]()`, guard *stateless* `auth.Via(apitokens.User)`, políticas `auth.Ability[User]`, `middleware.ThrottlePerMinute(60)`, cola `jobs.SincronizarCatastro`, dominio DDD puro (`domain/catastro.go`), workflow duradero `workflows.PublicarInmueble` (`run.Step`/`run.Do`), consulta analítica BI con CTE + `RANK() OVER` (`/api/bi/mercado`) y suite `laraveltest`.
- **Temario completo (UD1–UD9), 9 boletines y 9 rúbricas `RA1`–`RA9`** (66 criterios × 5 niveles) adaptadas íntegramente a Go 1.27 y Laravel for Go `v0.4.0`.
- **15 figuras interactivas HTML autocontenidas** (8 agnósticas en UD1 + **7 nuevas específicas de Go**: ecosistema Go, punteros/slices/maps, composición e interfaces implícitas, goroutines/`context.Context`, modelos/migraciones en Laravel Go, ciclo HTTP Laravel Go y arquitectura a escala en Go).
- **Documento interno de revisión docente (`DUDAS_IMPLEMENTACION_GO.md`)** mantenido en la raíz del repositorio sin publicar en el sitio web del alumnado.
