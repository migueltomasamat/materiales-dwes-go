# DWES · Desarrollo Web en Entorno Servidor (Edición Go · `v0.1.0-alpha.3`)

Apuntes públicos, boletines de ejercicios, rúbricas de evaluación (`RA1`–`RA9`) y proyectos reales en **Go 1.27** y **Laravel for Go `v0.4.0` (beta)** para **2.º DAW**, construidos con **Zensical** y desplegados en **GitHub Pages**.

- **Web de apuntes:** <https://migueltomasamat.github.io/materiales-dwes-go/>
- **Notas internas docentes (no publicadas en web):** [`DUDAS_IMPLEMENTACION_GO.md`](./DUDAS_IMPLEMENTACION_GO.md)
- **Mantenimiento curso a curso:** [`MANTENIMIENTO_CURSOS.md`](./MANTENIMIENTO_CURSOS.md)
- **Otras ediciones:** [`materiales-dwes` (PHP 8.6 + Laravel 13)](https://migueltomasamat.github.io/materiales-dwes/) · [`materiales-dwes-rust` (Rust 1.100 + Laravel Rust)](https://migueltomasamat.github.io/materiales-dwes-rust/)

## Proyectos compilables incluidos (`proyectos-go/`)

1. **[`proyectos-go/netflix-go/`](./proyectos-go/netflix-go/)** *(UD2–UD5 + arranque de UD6)* — Catálogo audiovisual en **Go 1.27 sin framework web** (`net/http`, `html/template`, `log/slog`, `sync.RWMutex`, Argon2id y `database/sql` + `modernc.org/sqlite` — **6/6 tests OK con `-race`**).
2. **[`proyectos-go/inmobiliaria-laravel-go/`](./proyectos-go/inmobiliaria-laravel-go/)** *(UD6–UD9)* — Portal inmobiliario **DAWmobiliaria** sobre **Laravel for Go `v0.4.0` (beta)** (`sqlite.Driver` en memoria en tests + `postgres.Driver` en producción, `model.Query[T]()`, `r.Validate[T]()`, `auth.Via`, `auth.Ability`, `jobs`, `workflows`, consulta BI y `laraveltest` — **8/8 tests OK con `-race`**).

## Desarrollo local

```bash
# Verificar ambos proyectos Go con detector de carreras
(cd proyectos-go/netflix-go && go vet ./... && go test -race ./...)
(cd proyectos-go/inmobiliaria-laravel-go && go vet ./... && go test -race ./...)

# Servir los apuntes en local con Zensical
uvx zensical serve
```
