# Guía de `go mod`, `gofmt`, `go vet` y `-race`

← [Volver a Manuales adicionales](index.md)

## 1. Comandos diarios imprescindibles

| Comando | Para qué sirve |
| :--- | :--- |
| `go test ./...` | Compila y ejecuta todas las pruebas del módulo en menos de 1–2 segundos. |
| `go test -race -v ./...` | Ejecuta las pruebas activando el **detector de condiciones de carrera** (*data races*). |
| `go vet ./...` | Analizador estático oficial que detecta errores de formato, *locks* copiados o código sospechoso. |
| `gofmt -w .` | Formatea todo el código fuente según el estilo oficial único de Go. |
| `go mod tidy` | Sincroniza `go.mod` y `go.sum` añadiendo dependencias usadas y eliminando las sobrantes. |
| `go doc <paquete>` | Muestra la documentación generada desde los comentarios sobre cada tipo y función exportada. |

## 2. Trabajo sin conexión en exámenes (`go mod vendor`)

Para preparar un esqueleto de examen o práctica que compile 100 % sin acceso a internet:

```bash
go mod vendor
go test -mod=vendor ./...
```

## 3. Política progresiva de verificación en el módulo

- **UD2–UD4:** `gofmt` y compilación limpia con `go test ./...`.
- **UD5 y UD7–UD9:** se exige además `go vet ./...` y `go test -race ./...` sin avisos ni carreras de datos.
