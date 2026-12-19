---
hide:
  - navigation
---

# Pruebas objetivas

## Descripción

Exámenes individuales de evaluación destinados a comprobar de forma objetiva la adquisición de los conocimientos teóricos y prácticos correspondientes a los criterios de evaluación del módulo.

## Diseño adaptado a Go en el aula

Para evaluar cada competencia con justicia y agilidad en pruebas prácticas de 1–2 sesiones:

1. **Repositorio esqueleto precompilado:** el alumnado parte siempre de un proyecto Go que **ya compila** (`go.mod` y `go.sum` bloqueados, con caché local o carpeta `vendor/` preparada para trabajar sin conexión).
2. **Paquetes y pruebas independientes:** cada ejercicio se verifica de forma aislada (`go test -run TestEjercicio1 ./...`), evitando que un error de compilación en un paquete bloquee la corrección de otros.
3. **Verificación progresiva:** en UD2–UD4 se evalúa corrección y formato (`gofmt`); a partir de UD5 y UD7–UD9 se exige además `go vet ./...` y `go test -race ./...` limpios.

---

[:lucide-arrow-left: Volver a la guía didáctica](../index.md#instrumentos-de-evaluacion)
