# `inmobiliaria-laravel-go` (DAWmobiliaria) — Proyecto de aula UD6–UD9

Portal inmobiliario **DAWmobiliaria** implementado sobre **Laravel for Go `v0.4.0` (beta)** (`go.laravel.com v0.4.0`, Go 1.27).

## Pruebas automatizadas (sin configuración externa)

`tests/tests.go` activa `DATABASE_URL=sqlite::memory:` junto a `laraveltest.RefreshDatabase`, permitiendo ejecutar toda la suite sin levantar PostgreSQL ni instalar compilador C:

```bash
go vet ./...
go test -race -v ./...
```
