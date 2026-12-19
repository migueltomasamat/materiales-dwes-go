# Flujo de trabajo con Git y GitHub para proyectos Go

← [Volver a Manuales adicionales](index.md)

## 1. `.gitignore` obligatorio en cualquier repositorio Go / Laravel for Go

Nunca subas binarios compilados, `node_modules/`, bases de datos locales SQLite ni secretos (`.env`):

```gitignore
*.exe
*.test
*.out
bin/
node_modules/
public/build/
.env
*.sqlite
*.sqlite-wal
*.sqlite-shm
```

!!! important "¿Se sube `go.sum` a Git?"
    **Sí, siempre.** `go.mod` y `go.sum` garantizan sumas criptográficas exactas y compilaciones reproducibles entre tu equipo, el aula y CI/CD.

## 2. Verificación previa al `commit`

```bash
git switch -c feat/filtro-inmuebles
gofmt -w .
go vet ./...
go test -race ./...
git add .
git commit -m "feat(inmuebles): añade filtro por precio máximo y tests"
git push -u origin feat/filtro-inmuebles
```
