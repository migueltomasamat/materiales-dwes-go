# Laravel for Go CLI, SQLite y Docker

← [Volver a Manuales adicionales](index.md)

## 1. Crear y ejecutar un proyecto Laravel for Go

```bash
laravel --version            # Laravel CLI 0.5.2+
laravel new mi-proyecto --go
cd mi-proyecto
laravel dev                  # Arranca servidor Go + cola + Vite
```

## 2. SQLite puro Go para pruebas sin servidor externo

En `bootstrap/app.go`, registra ambos drivers:

```go
Drivers: []db.Driver{postgres.Driver, sqlite.Driver},
```

Y en `tests/tests.go`, fija `"DATABASE_URL": "sqlite::memory:"` junto a `laraveltest.RefreshDatabase`. Así `go test -race ./...` ejecuta todas las migraciones en memoria y revierte cada test automáticamente en milisegundos.

## 3. Contenedor PostgreSQL 18 + Redis para prácticas de producción (UD6–UD9)

```yaml
services:
  postgres:
    image: postgres:18-alpine
    environment:
      POSTGRES_DB: dawmobiliaria
      POSTGRES_USER: daw
      POSTGRES_PASSWORD: daw_secret_password
    ports:
      - "5432:5432"
  redis:
    image: redis:8-alpine
    ports:
      - "6379:6379"
```

```bash
docker compose up -d
# En .env:
# DATABASE_URL=postgres://daw:daw_secret_password@127.0.0.1:5432/dawmobiliaria
laravel migrate
```
