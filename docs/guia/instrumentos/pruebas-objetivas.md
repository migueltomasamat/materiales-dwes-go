---
hide:
  - navigation
---

# Pruebas objetivas

## Descripción

Exámenes individuales de evaluación destinados a comprobar de forma objetiva la adquisición de los conocimientos teóricos y prácticos correspondientes a los criterios de evaluación del módulo.

## Diseño adaptado a Go en el aula

Para evaluar cada competencia con justicia y agilidad en pruebas prácticas de 1–2 sesiones:

1. **Repositorio esqueleto *offline* (`go mod vendor`):** el alumnado parte siempre de un proyecto Go que **ya compila** (`go.mod` y `go.sum` bloqueados, con carpeta `vendor/` preparada para ejecutar `go test -mod=vendor ./...` sin conexión en 1–2 segundos).
2. **Paquetes y pruebas independientes:** cada ejercicio se verifica de forma aislada (`go test -run TestEjercicio1 ./...`), evitando que un error de compilación en un paquete bloquee la corrección de otros.
3. **Verificación progresiva:** en UD2–UD4 se evalúa corrección, formato (`gofmt`) y manejo explícito de errores (`if err != nil` desde UD3); a partir de UD5 y UD7–UD9 se exige además `go vet ./...` y `go test -race ./...` limpios.
4. **Entorno de aula:** las pruebas prácticas se realizan con **JetBrains GoLand** (IDE principal del módulo, con Delve integrado) o, en equipos alternativos, VS Code con `golang.go`.

---

[:lucide-arrow-left: Volver a la guía didáctica](../index.md#instrumentos-de-evaluacion)
