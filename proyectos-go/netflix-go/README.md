# `netflix-go` — Proyecto de aula UD2–UD5 y arranque de UD6 (sin framework web)

Aplicación web de catálogo audiovisual en **Go 1.27** construida sobre la biblioteca estándar (`net/http`, `html/template`, `log/slog`, `sync`, `database/sql`), con Argon2id (`golang.org/x/crypto/argon2`) y SQLite puro Go (`modernc.org/sqlite`).

## Ejecución y pruebas

```bash
go vet ./...
go test -race -v ./...
go run ./cmd/netflix
# http://127.0.0.1:8080
```
