---
hide:
  - navigation
---

# UD9. Arquitectura empresarial, System Design y BI en Go

| Propiedad | Valor |
| :--- | :--- |
| **Resultado de aprendizaje** | [RA9 · Aplicaciones web híbridas y escala (10 %)](../../guia/resultados-aprendizaje/ra9.md) |
| **Criterios de evaluación** | `CE9a` – `CE9h` |
| **Proyecto de clase** | `inmobiliaria-laravel-go` |
| **Boletín práctico** | [Boletín UD9](../../ejercicios/ud09.md) |

En la última unidad das el salto desde una aplicación que *simplemente funciona* en tu portátil hasta un sistema backend **mantenible, escalable, resiliente, observable y seguro**. Integras principios SOLID, Arquitectura Hexagonal con DDD táctico, los **20 conceptos fundamentales de System Design**, **workflows duraderos**, **Business Intelligence con SQL analítico**, CI/CD específico de Go y defensa frente al **OWASP Top 10**.

!!! note "Laravel for Go v0.4 (beta)"
    **`inmobiliaria-laravel-go`** compila en un único binario autocontenido con migraciones embebidas, *workflows* duraderos (`go.laravel.com/workflow`), *logging* estructurado con `log/slog`, trazas OpenTelemetry listas por variables de entorno y endpoint `/up` nativo para balanceadores de carga.

---

## 1. Principios SOLID y Arquitectura Hexagonal + DDD táctico

### 1.1 SOLID en Go idiomático

Go aplica SOLID sin jerarquías profundas de herencia:

| Principio | Aplicación idiomática en Go / `inmobiliaria-laravel-go` |
| :--- | :--- |
| **S · Responsabilidad única** | Handlers finos (`handlers/inmuebles`), reglas de dominio puras (`domain/catastro.go`), tareas asíncronas (`jobs/sincronizar_catastro.go`) |
| **O · Abierto / cerrado** | Composición mediante *middleware*, políticas (`auth.Ability[User]`) y drivers intercambiables (`sqlite.Driver`, `postgres.Driver`) |
| **L · Sustitución de Liskov** | Interfaces implícitas satisfechas sin `implements` (p. ej. `auth.Authenticatable`, `driver.Valuer`, `RepositorioCatalogo`) |
| **I · Segregación de interfaces** | Interfaces mínimas de 1–2 métodos definidas junto al consumidor (no mega-interfaces con 20 métodos) |
| **D · Inversión de dependencias** | El paquete `domain/` **no importa** `go.laravel.com` ni drivers SQL; son los adaptadores web/jobs quienes dependen del dominio |

### 1.2 Value Object inmutable en `domain/catastro.go`

En Arquitectura Hexagonal y DDD táctico, las invariantes críticas viven en el **núcleo de dominio puro**, reutilizables por la web, la API REST, los comandos CLI y los *jobs* sin duplicación. En `inmobiliaria-laravel-go/domain/catastro.go`:

```go
package domain

import (
	"errors"
	"strings"
)

// Errores del dominio puro (UD9: Arquitectura Hexagonal / DDD sin acoplamiento al framework).
var (
	ErrReferenciaCatastralInvalida = errors.New("la referencia catastral debe tener exactamente 20 caracteres alfanuméricos")
	ErrPrecioInvalido              = errors.New("el precio y la superficie deben ser mayores que cero")
)

// ReferenciaCatastral es un Value Object inmutable que garantiza el formato oficial español.
type ReferenciaCatastral struct {
	valor string
}

func ParseReferenciaCatastral(entrada string) (ReferenciaCatastral, error) {
	norm := strings.ToUpper(strings.TrimSpace(entrada))
	if len(norm) != 20 {
		return ReferenciaCatastral{}, ErrReferenciaCatastralInvalida
	}
	for i := range len(norm) {
		c := norm[i]
		esLetra := c >= 'A' && c <= 'Z'
		esDigito := c >= '0' && c <= '9'
		if !esLetra && !esDigito {
			return ReferenciaCatastral{}, ErrReferenciaCatastralInvalida
		}
	}
	return ReferenciaCatastral{valor: norm}, nil
}

func (r ReferenciaCatastral) String() string {
	return r.valor
}

// PrecioPorMetroCuadrado calcula el precio unitario redondeado al euro.
func PrecioPorMetroCuadrado(precioEuros int64, metros int) (int64, error) {
	if precioEuros <= 0 || metros <= 0 {
		return 0, ErrPrecioInvalido
	}
	return precioEuros / int64(metros), nil
}
```

Observa cómo el campo `valor` es **no exportado** (inmutable desde fuera del paquete): resulta imposible construir una `ReferenciaCatastral` inválida sin pasar por `ParseReferenciaCatastral`. Además, los tests unitarios de `domain` corren en microsegundos sin levantar base de datos ni HTTP.

Las decisiones arquitectónicas relevantes (por ejemplo, empezar con un monolito modular en lugar de microservicios) se documentan en **ADRs** (*Architecture Decision Records*) cortos dentro de `docs/adr/`.

---

## 2. Los 20 conceptos de System Design aplicados a Go

<iframe class="anatomy-embed" src="../../assets/ud09/arquitectura-escala-go.html" title="Arquitectura web escalable con Go y Laravel for Go" loading="lazy"></iframe>

Cuando un servicio crece desde un servidor de aula hasta tráfico real, aparecen veinte decisiones clásicas de diseño de sistemas. La siguiente tabla resume las veinte y cómo aterrizan en Go + Laravel for Go:

| # | Concepto | Qué resuelve | Cómo se aplica en Go / `inmobiliaria-laravel-go` |
| :-: | :--- | :--- | :--- |
| **1** | **DNS** | Traduce dominios (`api.ejemplo.daw`) a IPs y permite *failover* o enrutado geográfico | Registros `A`/`AAAA`/`CNAME` con TTL bajo antes de migraciones de servidor |
| **2** | **Balanceo de carga** | Reparte peticiones entre múltiples réplicas del binario evitando puntos únicos de fallo | Nginx/Traefik/ALB delante del binario; **`m.Proxies`** en `bootstrap/app.go` y sonda **`/up`** |
| **3** | **CDN** | Sirve activos estáticos compilados (`public/build/`) desde nodos cercanos al usuario | Cabeceras `Cache-Control` inmutables sobre los bundles versionados por Vite |
| **4** | **Caché** | Reduce latencia y carga en BD guardando lecturas frecuentes (*Cache-Aside*) | **`go.laravel.com/cache`** (`cache.Remember(r, clave, ttl, fn)`) con `CACHE_STORE=redis` o `failover` |
| **5** | **Rate Limiting** | Frena abusos, *scraping* y fuerza bruta devolviendo `429` | **`middleware.ThrottlePerMinute(60)`** (*token bucket*) respaldado por Redis o BD |
| **6** | **Escalado horizontal *stateless*** | Permite añadir o quitar réplicas sin perder sesiones ni trabajos | Binario único (`SERVER_HOST=0.0.0.0`), sesiones/caché/colas fuera de memoria y apagado limpio `SIGTERM` (`SERVER_SHUTDOWN_TIMEOUT`) |
| **7** | **SQL vs NoSQL** | Ajusta cada modelo de datos a su motor óptimo (persistencia políglota) | PostgreSQL para integridad relacional; Redis/Valkey para caché, colas y *locks*; MongoDB para eventos heterogéneos |
| **8** | **Indexación** | Evita escaneos completos de tabla (*full table scans*) en filtros y ordenaciones | `table.Index("ciudad_id", "operacion", "precio")` en migraciones, verificado con `EXPLAIN ANALYZE` / `EXPLAIN QUERY PLAN` |
| **9** | **Transacciones ACID** | Garantiza atomicidad, consistencia, aislamiento y durabilidad en mutaciones compuestas | **`db.Transaction`**, *savepoints* anidados y `db.TransactionWithAttempts` frente a *deadlocks* |
| **10** | **Replicación** | Aumenta disponibilidad y escala lecturas separando nodo primario y réplicas | Escrituras al primario y consultas de lectura/BI en réplicas de lectura (cuidando el retardo de replicación) |
| **11** | **Sharding** | Divide horizontalmente una tabla enorme entre múltiples nodos por una clave (*shard key*) | Recurso avanzado cuando un único PostgreSQL y la replicación ya no bastan (complica `JOIN` y transacciones cruzadas) |
| **12** | **Hashing consistente** | Minimiza la redistribución de claves cuando se añade o cae un nodo de caché/shard | Anillo hash virtual usado en clústeres Redis/memcache y balanceadores con afinidad |
| **13** | **Teorema CAP** | Ante una partición de red (`P`), obliga a priorizar consistencia (`C`) o disponibilidad (`A`) | Saldos y ofertas aceptadas → **CP** (PostgreSQL); catálogo cacheado y contadores de vistas → **AP** (caché/réplica) |
| **14** | **Consistencia eventual** | Acepta un desfase breve entre el dato fuente y sus copias derivadas para ganar velocidad | Índice de búsqueda, sincronización catastral en cola y vistas materializadas de BI |
| **15** | **Consenso distribuido** | Garantiza que un grupo de nodos acuerde el mismo estado/líder (Raft, Paxos) | Implementado en sistemas como etcd, Kubernetes o metadatos de clúster; evita inventarlo a mano |
| **16** | **Colas y workflows duraderos** | Desacopla trabajo lento y sobrevive a reinicios/despliegues en procesos de varios pasos | **`queue.Dispatch`** (`jobs.SincronizarCatastro`) y **`workflow.Run`** (`workflows/publicar_inmueble.go`) |
| **17** | **Idempotencia** | Reintentar una petición o tarea produce exactamente el mismo resultado sin duplicados | Claves `Idempotency-Key`, índices `UNIQUE`, jobs `Unique: true` y pasos memoizados en workflows |
| **18** | **Monolito modular vs Microservicios** | Equilibra simplicidad operativa frente a autonomía de despliegue entre equipos grandes | Empezar por **monolito modular** (`domain/`, `handlers/`, `jobs/`, `workflows/`) antes de trocear en servicios de red |
| **19** | **Circuit Breaker** | Evita fallos en cascada cuando una API externa (p. ej. Catastro) cae o responde lento | Estados `CLOSED` → `OPEN` → `HALF-OPEN` combinado con `httpclient.Timeout(...)` y *fallback* en cola |
| **20** | **Observabilidad** | Responde *por qué* falla o tarda el sistema uniendo logs, métricas y trazas | **`log/slog`** en JSON (`request_id`, `trace_id`, `span_id`), **OpenTelemetry** OTLP y healthcheck **`/up`** |

### 2.1 Caché *Cache-Aside* con `go.laravel.com/cache`

```go
total, err := cache.Remember(
	r,
	"inmuebles:activos:count",
	10*time.Minute,
	func(ctx context.Context) (int, error) {
		return db.Table("inmuebles").WhereEq("disponible", true).Count(ctx)
	},
)
```

En producción se activa `CACHE_STORE=redis` (o `CACHE_STORE=failover` con `CACHE_FAILOVER_STORES=redis,database`) para compartir valores y *locks* atómicos entre réplicas sin cambiar una sola línea de código.

### 2.2 Workflows duraderos (`go.laravel.com/workflow`)

A diferencia de un *job* puntual, un **workflow duradero** ejecuta procesos de varios pasos (incluso con esperas de horas o días mediante `run.Sleep(...)`), persiste el resultado de cada paso en las tablas `workflow_*` y reanuda exactamente donde se quedó tras un reinicio o despliegue.

En `workflows/publicar_inmueble.go`:

```go
package workflows

import (
	"context"
	"log/slog"

	"go.laravel.com/workflow"
)

// PublicarInmueble demuestra un workflow duradero (UD9): toda E/S vive dentro de run.Do/run.Step.
type PublicarInmueble struct {
	InmuebleID          int64  `json:"inmueble_id"`
	ReferenciaCatastral string `json:"referencia_catastral"`
}

func (w PublicarInmueble) Handle(run *workflow.Run) error {
	verificado, err := run.Step("validar_referencia", func(_ context.Context) (bool, error) {
		return len(w.ReferenciaCatastral) == 20, nil
	})
	if err != nil || !verificado {
		return err
	}

	return run.Do("publicar_en_portal", func(_ context.Context) error {
		slog.Info("inmueble_publicado_en_portales", "inmueble_id", w.InmuebleID)
		return nil
	})
}
```

Regla de oro: el método `Handle` se vuelve a reproducir en cada avance (*replay*), por lo que **toda operación de E/S o efecto secundario** (BD, HTTP, correo, reloj) debe vivir dentro de `run.Step` o `run.Do`. Además debe registrarse en `workflows.All` (`workflows/workflows.go`).

### 2.3 Observabilidad con `log/slog`, OpenTelemetry y `/up`

Laravel for Go configura automáticamente **`log/slog`** como logger global y añade `request_id` a cada línea:

```ini
LOG_CHANNEL=stderr
LOG_FORMAT=json
LOG_LEVEL=info
OTEL_SERVICE_NAME=dawmobiliaria-go
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
```

Con `OTEL_EXPORTER_OTLP_ENDPOINT` activo, las peticiones HTTP, consultas SQL, operaciones de caché, *jobs*, pasos de *workflow* y llamadas salientes de `httpclient` exportan *spans* a Jaeger, Grafana o Sentry **sin instrumentar nada manualmente**, y las líneas JSON de `slog` incluyen automáticamente `trace_id` y `span_id`. Además, Laravel redacta literales SQL y parámetros sensibles de las trazas para no filtrar datos de usuarios.

---

## 3. Business Intelligence (BI) con SQL analítico

Calcular medias, medianas o rankings trayendo miles de filas a memoria en Go desperdicia RAM y ancho de banda. El motor SQL (PostgreSQL / SQLite) está diseñado para ejecutar agregaciones vectorizadas mucho más rápido.

En `handlers/mercadobi/mercadobi.go`, el endpoint **`GET /api/bi/mercado`** combina una **CTE** (`WITH metricas AS (...)`), protección frente a división por cero (`NULLIF(i.metros_cuadrados, 0)`) y la función ventana **`RANK() OVER (...)`**:

```go
package mercadobi

import (
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type ResumenCiudadBI struct {
	Ciudad         string  `json:"ciudad" db:"ciudad"`
	Provincia      string  `json:"provincia" db:"provincia"`
	TotalInmuebles int64   `json:"total_inmuebles" db:"total_inmuebles"`
	PrecioMedio    float64 `json:"precio_medio" db:"precio_medio"`
	PrecioM2Medio  float64 `json:"precio_m2_medio" db:"precio_m2_medio"`
	RankingPrecio  int64   `json:"ranking_precio" db:"ranking_precio"`
}

// Resumen ejecuta una consulta analítica de Business Intelligence (UD9 · CE9g) con CTE y RANK() OVER.
func Resumen(r *web.Request) *web.Response {
	filas, err := db.Select[ResumenCiudadBI](r, `
		WITH metricas AS (
			SELECT
				c.nombre AS ciudad,
				p.nombre AS provincia,
				COUNT(i.id) AS total_inmuebles,
				ROUND(AVG(CAST(i.precio AS REAL)), 2) AS precio_medio,
				ROUND(AVG(CAST(i.precio AS REAL) / NULLIF(i.metros_cuadrados, 0)), 2) AS precio_m2_medio
			FROM inmuebles i
			INNER JOIN ciudades c ON c.id = i.ciudad_id
			INNER JOIN provincias p ON p.id = c.provincia_id
			WHERE i.disponible = true
			GROUP BY c.id, c.nombre, p.nombre
		)
		SELECT
			ciudad,
			provincia,
			total_inmuebles,
			precio_medio,
			precio_m2_medio,
			RANK() OVER (ORDER BY precio_m2_medio DESC) AS ranking_precio
		FROM metricas
		ORDER BY ranking_precio ASC, ciudad ASC
	`)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(filas)
}
```

Esta salida JSON se consume directamente desde una librería gráfica (Apache ECharts o Chart.js) o se exporta a CSV. Cuando el volumen analítico crece, el siguiente paso natural es materializar un *Read Model* (por ejemplo, `REFRESH MATERIALIZED VIEW CONCURRENTLY` en PostgreSQL refrescada mediante `commands/schedule.go`) o consultar almacenes columnares como DuckDB.

---

## 4. CI/CD con Go

El ecosistema oficial de Go ofrece un pipeline de integración continua rápido y sin herramientas frágiles:

```yaml
# .github/workflows/ci.yml
name: CI Go
on: [push, pull_request]
jobs:
  verify:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.27"
      - name: Formato
        run: test -z "$(gofmt -l .)"
      - name: Análisis estático
        run: go vet ./...
      - name: Pruebas con detector de carreras
        run: go test -race ./...
      - name: Auditoría de vulnerabilidades
        run: go run golang.org/x/vuln/cmd/govulncheck@latest ./...
      - name: Compilación de producción
        run: GOOS=linux GOARCH=amd64 go build -o app .
```

| Comprobación | Qué detecta |
| :--- | :--- |
| `gofmt -l .` | Desviaciones de formato estándar en todo el equipo |
| `go vet ./...` | Errores sutiles (formatos `Printf`, copias de `sync.Mutex`, código inalcanzable) |
| `go test -race ./...` | Fallos funcionales y condiciones de carrera (*data races*) en goroutines |
| `govulncheck ./...` | CVEs conocidas que realmente alcanzan el código compilado de tus dependencias |
| `GOOS=linux GOARCH=amd64 go build` | Verifica que el binario único compila para el servidor destino |

Recuerda desplegar junto al binario `app` los directorios `public/` (assets de Vite) y `storage/` (o usar almacenamiento de objetos tipo S3 en producción), con `APP_DEBUG=false` y `APP_ENV=production`.

---

## 5. Seguridad práctica: OWASP Top 10 en Go + Laravel for Go

| Riesgo OWASP | Defensa concreta en `inmobiliaria-laravel-go` |
| :--- | :--- |
| **Control de acceso roto** | `auth.Authorize(r, models.DeleteInmueble(&inmueble))` en cada *handler* de escritura + tests `403` |
| **Fallos criptográficos** | Argon2id/bcrypt en contraseñas, tokens Bearer con hash **SHA-256**, `json:"-"` en campos sensibles, TLS en `DATABASE_URL` |
| **Inyección (SQLi / XSS)** | Parámetros `?` en `database/sql`, `db.Select[T]` y `model.Query[T]`; auto-escape contextual de `html/template` y React |
| **Diseño inseguro** | Validación tipada `r.Validate[T]()`, *Value Objects* en `domain/`, `ThrottlePerMinute` y separación de tareas pesadas en cola |
| **Configuración incorrecta** | `APP_DEBUG=false` en producción, `APP_KEY` única por entorno, `HandleCORS` con orígenes explícitos (sin `*` + credenciales) |
| **Componentes vulnerables** | Auditoría continua con `govulncheck ./...` y dependencias mínimas (`go.mod` limpio) |
| **Fallos de identificación/autenticación** | Sesiones gestionadas por framework, CSRF automático en grupo `web`, throttling en login |
| **Integridad de software y datos** | Migraciones *forward-only* versionadas, compilación reproducible y `db.Transaction` |
| **Registro y monitorización insuficientes** | Logs JSON con `log/slog`, `request_id`, trazas OTLP con redacción automática de secretos y sonda `/up` |
| **SSRF y fallos de servicios externos** | `httpclient.Timeout(...)` estricto, validación de URLs permitidas y aislamiento de llamadas en *jobs*/Circuit Breaker |

---

## Práctica y evaluación

- Consulta los criterios `CE9a`–`CE9h` en [RA9. Aplicaciones web híbridas](../../guia/resultados-aprendizaje/ra9.md).
- Completa los retos de arquitectura, resiliencia, BI y CI/CD del [Boletín UD9](../../ejercicios/ud09.md).
