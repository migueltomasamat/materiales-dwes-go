# Repositorios de clase (Go)

En esta edición en Go el módulo se articula alrededor de **dos proyectos reales y compilables** incluidos en la carpeta `proyectos-go/` del propio repositorio [`materiales-dwes-go`](https://github.com/migueltomasamat/materiales-dwes-go).

| Proyecto | Unidades | Stack técnico | Pruebas automatizadas | Código fuente |
| :--- | :---: | :--- | :--- | :--- |
| **`netflix-go`** | UD2–UD5 + arranque UD6 | Go 1.27, `net/http`, `html/template`, `log/slog`, `sync.RWMutex`, Argon2id y `database/sql` + `modernc.org/sqlite` (puro Go, sin CGO) | `go test -race ./...` (**5/5 OK**) | [`proyectos-go/netflix-go/`](https://github.com/migueltomasamat/materiales-dwes-go/tree/main/proyectos-go/netflix-go) |
| **`inmobiliaria-laravel-go`** (DAWmobiliaria) | UD6–UD9 | **Laravel for Go `v0.4.0` (beta)** (`go.laravel.com`), `sqlite.Driver` / `postgres.Driver`, `model.Query[T]()`, `r.Validate[T]()`, `auth.Via`, `auth.Ability`, `jobs`, `workflows` | `go test -race ./...` (**8/8 OK**, SQLite en memoria) | [`proyectos-go/inmobiliaria-laravel-go/`](https://github.com/migueltomasamat/materiales-dwes-go/tree/main/proyectos-go/inmobiliaria-laravel-go) |

## Arranque rápido en local

### Proyecto 1 · `netflix-go` (UD2–UD5 y arranque de UD6)

```bash
cd proyectos-go/netflix-go
go vet ./...
go test -race -v ./...
go run ./cmd/netflix
# Abrir http://127.0.0.1:8080
```

### Proyecto 2 · `inmobiliaria-laravel-go` (UD6–UD9)

```bash
cd proyectos-go/inmobiliaria-laravel-go
go vet ./...
go test -race -v ./...   # Usa sqlite::memory: automáticamente (tests/tests.go)
```
