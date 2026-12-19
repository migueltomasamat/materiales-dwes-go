# Guía rápida de Goroutines y `context.Context`

← [Volver a Manuales adicionales](index.md)

## 1. Concurrencia transparente en Go (`net/http`)

En Go no existe sintaxis `async`/`await`: escribes código síncrono fácil de leer y el *runtime* multiplexa miles de ***goroutines*** ligeras (~2 KB de pila inicial) sobre los núcleos de la CPU. El servidor estándar `net/http` lanza automáticamente una goroutine por cada petición HTTP entrante.

## 2. Proteger datos compartidos (`sync.RWMutex` + `-race`)

Como varias goroutines atienden peticiones a la vez, cualquier `map` o *slice* compartido en memoria debe protegerse con `sync.RWMutex` (`RLock`/`RUnlock` para leer, `Lock`/`Unlock` para escribir):

- Libera siempre el candado antes de operaciones lentas (como Argon2id o llamadas HTTP).
- Ejecuta **`go test -race ./...`** para que el compilador detecte cualquier carrera de datos real durante las pruebas.

## 3. Para qué sirve `context.Context` en Laravel for Go (UD6–UD9)

Verás `ctx context.Context` (o `r *web.Request`, que implementa `context.Context`) como primer parámetro en casi todas las funciones de Laravel for Go (`model.Create(r, &inmueble)`, `db.Select[T](r, ...)`):

1. **Cancelación y timeouts:** si el navegador cierra la pestaña o se agota un timeout, el contexto cancela la consulta SQL pendiente.
2. **Alcance de la aplicación y transacciones:** transporta la conexión de base de datos activa, la transacción en curso (`db.Transaction`), los *fakes* de los tests y los atributos de trazabilidad.
