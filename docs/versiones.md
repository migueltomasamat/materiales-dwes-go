---
hide:
  - navigation
---

# Control de versiones (`materiales-dwes-go`)

Los apuntes de **Desarrollo Web en Entorno Servidor (Edición Go · 2.º DAW)** siguen [Versionado Semántico (SemVer)](https://semver.org/lang/es/).

- **Versión actual:** **`v0.1.0-alpha.3`** *(19 de diciembre de 2026)* — **Go 1.27** y **Laravel for Go `v0.4.0` (beta)**.
- **Otras ediciones del módulo:** [PHP 8.6 + Laravel 13 (`v1.0.0`)](https://migueltomasamat.github.io/materiales-dwes/) · [Rust 1.100 + Laravel for Rust](https://migueltomasamat.github.io/materiales-dwes-rust/).

## Historial de publicaciones

### `v0.1.0-alpha.3` — 19 de diciembre de 2026

- **Contenidos mínimos en la guía didáctica:** definidos los contenidos mínimos exigibles para los 9 RAs (`UD1`–`UD9`), condiciones transversales mínimas de calidad/seguridad y frontera con los niveles Notable y Excelente en `docs/guia/index.md`.

### `v0.1.0-alpha.2` — 19 de diciembre de 2026

- **Validación estricta en `netflix-go` (`6/6` tests con `-race`):** eliminados los descartes de error `_` en `handleCrearPelicula` (`anio`, `duracion` y `genero` devuelven `422 Unprocessable Entity`), añadido `TestCrearPeliculaRechazaEnterosYGeneroInvalidos` y actualizado el boletín de UD3.
- **JetBrains GoLand como IDE principal de aula:** actualizados UD1, el manual de instalación y las pruebas objetivas (incluyendo exámenes *offline* con `go mod vendor`), manteniendo VS Code como alternativa ligera.

### `v0.1.0-alpha.1` — 19 de diciembre de 2026

- **Proyectos compilables y verificados (`go vet` + `go test -race`):**
  - `proyectos-go/netflix-go/` (UD2–UD5 + arranque de UD6): servidor HTTP en biblioteca estándar (`net/http` + `html/template`), composición e interfaces implícitas, Argon2id, `sync.RWMutex`, `log/slog` y persistencia inicial SQLite con `database/sql` (`5/5` tests en verde).
  - `proyectos-go/inmobiliaria-laravel-go/` (UD6–UD9): portal **DAWmobiliaria** sobre **Laravel for Go `v0.4.0`**, con `sqlite.Driver` (tests) / `postgres.Driver`, migraciones *forward-only*, `model.Query[T]()`, `r.Validate[T]()`, `auth.Via` Bearer, políticas `auth.Ability`, `queue.Dispatch`, `workflow.Run`, consulta BI analítica y `laraveltest` (`8/8` tests en verde).
- **Contenidos completos:** Guía del módulo, 9 rúbricas `RA1`–`RA9` de 5 niveles, unidades didácticas **UD1–UD9**, **9 boletines de ejercicios**, 15 figuras interactivas HTML (7 específicas de Go), centro de **Recursos** con 5 manuales Go y exportación a PDF.
