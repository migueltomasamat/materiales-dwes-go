---
hide:
  - navigation
---

# RA9. Desarrolla aplicaciones web híbridas seleccionando y utilizando tecnologías, frameworks servidor y repositorios heterogéneos de información.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA9` |
| **Peso en el módulo** | **10 %** |
| **Unidad didáctica asociada** | [UD9. Arquitectura empresarial, System Design y BI](../../temario/ud09/index.md) |
| **Boletín de prácticas** | [Boletín UD9](../../ejercicios/ud09.md) |
| **Número de criterios** | 8 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE9a** | Se han reconocido las ventajas que proporciona la reutilización de código y el aprovechamiento de información ya existente. | 5 % | 0,50 % |
| **CE9b** | Se han identificado tecnologías y frameworks aplicables en la creación de aplicaciones web híbridas. | 5 % | 0,50 % |
| **CE9c** | Se ha creado una aplicación web que recupere y procese repositorios de información ya existentes. | 20 % | 2,00 % |
| **CE9d** | Se han creado repositorios específicos a partir de información existente en almacenes de información. | 15 % | 1,50 % |
| **CE9e** | Se han utilizado librerías de código y frameworks para incorporar funcionalidades específicas a una aplicación web. | 15 % | 1,50 % |
| **CE9f** | Se han programado servicios y aplicaciones web utilizando como base información y código generados por terceros. | 20 % | 2,00 % |
| **CE9g** | Se han analizado y utilizado librerías de código relacionadas con Big Data e inteligencia de negocios, para incorporar análisis e inteligencia de datos proveniente de repositorios. | 15 % | 1,50 % |
| **CE9h** | Se han probado, depurado y documentado las aplicaciones generadas. | 5 % | 0,50 % |
| **Total** | **8 criterios de evaluación** | **100 %** | **10,00 %** |

---

## Rúbrica de evaluación (UD9 · Arquitectura empresarial, los 20 conceptos de System Design, BI SQL y calidad en `inmobiliaria-laravel-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD9](../../temario/ud09/index.md), el [Boletín UD9](../../ejercicios/ud09.md) y la evolución a grado de producción de **`inmobiliaria-laravel-go`** sobre **Go 1.27** y **Laravel for Go `v0.4.0` (beta)**.

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE9a** *(5 %)*<br>SOLID, Arquitectura Hexagonal y DDD | Duplica lógica de negocio entre *handlers* web/API/jobs y acopla todo al framework sin justificar decisiones de diseño. | Reconoce **SOLID** y reutilización de forma teórica, pero mantiene reglas críticas dispersas y acopladas a `model` o `web`. | Aplica principios **SOLID** y encapsula reglas puras reutilizables en **`domain/catastro.go`** (`ReferenciaCatastral`, `ParseReferenciaCatastral`, `PrecioPorMetroCuadrado`) sin importar paquetes del framework. | Diseña fronteras limpias de **Arquitectura Hexagonal + DDD táctico** (*Value Objects* inmutables, errores de dominio puros, puertos mediante interfaces implícitas) reutilizando el mismo núcleo desde API, *jobs* y *workflows*. | Documenta decisiones arquitectónicas (**ADR**) comparando **monolito modular vs. microservicios**, demostrando reutilización total del dominio y pruebas unitarias independientes (`TestDominioReferenciaCatastralYPrecioM2`). |
| **CE9b** *(5 %)*<br>Los 20 conceptos de System Design | Desconoce qué piezas arquitectónicas intervienen al llevar una aplicación web Go a producción y escala. | Enumera alguna pieza aislada (caché, cola, balanceador) sin comprender cómo se articulan en una arquitectura real. | Identifica y relaciona los **20 conceptos clave de System Design**: **DNS**, **balanceo de carga**, **CDN**, **caché**, **Rate Limiting (`ThrottlePerMinute`)**, **escalado horizontal *stateless***, **SQL vs. NoSQL**, **índices (`EXPLAIN ANALYZE`)**, **ACID**, **replicación**, ***sharding***, ***hashing* consistente**, **CAP**, **consistencia eventual**, **consenso**, **colas + workflows duraderos**, **idempotencia**, **monolito modular vs. microservicios**, **Circuit Breaker** y **observabilidad**. | Justifica cuándo aplicar cada concepto en **`inmobiliaria-laravel-go`** (p. ej. réplicas de lectura `DB_READ_HOSTS`/`DB_STICKY`, PostgreSQL vs. Redis/NoSQL, elección CP vs. AP en CAP, consistencia fuerte vs. eventual y escalado *stateless* con binario Go). | Diseña arquitecturas proporcionadas al problema real (evitando sobreingeniería prematura), articulando los 20 conceptos de System Design en diagramas claros con compromisos medibles de latencia, coste, disponibilidad y mantenimiento. |
| **CE9c** *(20 %)*<br>Recuperación y procesamiento de repositorios existentes | No consigue recuperar ni procesar información procedente de almacenes existentes o APIs externas. | Consulta fuentes externas de forma síncrona y frágil, bloqueando peticiones HTTP ante *timeouts* o fallos remotos. | Recupera y procesa datos desde repositorios existentes (BD operacional de inmuebles + servicio externo catastral con `httpclient.Timeout`) integrándolos en la aplicación. | Procesa información heterogénea de forma asíncrona y desacoplada mediante **colas (`jobs.All`, `jobs.SincronizarCatastro`)** y **workflows duraderos (`workflows.All`, `workflow.Run` con `run.Step` y `run.Do` en `workflows/publicar_inmueble.go`)**. | Construye flujos de ingesta y enriquecimiento tolerantes a fallos (*timeouts* estrictos, **Circuit Breaker**, reintentos idempotentes, pasos reanudables en `workflow.Run` y trazabilidad completa con `log/slog` y OpenTelemetry). |
| **CE9d** *(15 %)*<br>Repositorios derivados, índices y caché | No crea índices, estrategias de caché ni modelos de lectura; ejecuta todas las consultas pesadas sobre tablas OLTP sin analizarlas. | Crea algún índice o caché puntual sin política de invalidación ni verificación del plan de ejecución. | Crea repositorios derivados y optimizaciones de lectura: **índices compuestos** (como `ciudad_id, operacion, precio`), **caché** (`CACHE_STORE`/Redis) y consultas agregadas separadas. | Verifica el impacto real de índices y consultas con **`EXPLAIN ANALYZE`**, diseña estrategias *Cache-Aside* con invalidación coherente y separa **OLTP** de modelos de lectura analíticos o vistas materializadas. | Propone una estrategia políglota completa (PostgreSQL optimizado con replicación/*sharding* conceptual, *hashing* consistente, caché Redis y vistas analíticas refrescadas), demostrando mejoras cuantificadas de latencia. |
| **CE9e** *(15 %)*<br>Librerías, resiliencia y observabilidad en Go | No incorpora utilidades de protección, resiliencia, transacciones ni observabilidad en la aplicación. | Configura alguna pieza (p. ej. `ThrottlePerMinute` o logs) de forma parcial sin integrarla en el flujo completo. | Incorpora **`middleware.ThrottlePerMinute(60)`**, transacciones **ACID**, colas **`jobs.All`**, **workflows duraderos (`workflow.Run`)**, logs estructurados **`log/slog`** y healthcheck **`/up`**. | Integra **OpenTelemetry** (`OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`), claves de **idempotencia** (`Idempotency-Key`), patrón **Circuit Breaker** y análisis de seguridad de dependencias con **`govulncheck`**. | Aprovecha de forma idiomática y sobria Go 1.27 y Laravel for Go `v0.4.0` sin dependencias superfluas, entregando un backend observable, resiliente y preparado para despliegues con *zero-downtime*. |
| **CE9f** *(20 %)*<br>Servicios basados en terceros y tolerancia a fallos | No protege servicios dependientes de terceros ni controla duplicados, reintentos o fallos en cascada. | Integra una API o librería externa de forma acoplada, sin *fallback*, sin `Rate Limiting` ni idempotencia. | Programa servicios que combinan fuentes y librerías de terceros (Catastro, Redis, librerías gráficas) con validación, control de errores y `ThrottlePerMinute(60)`. | Implementa servicios resilientes en **`inmobiliaria-laravel-go`**: **Circuit Breaker** (`CLOSED` → `OPEN` → `HALF-OPEN`), **idempotencia** en operaciones críticas, **workflows duraderos** (`run.Step` / `run.Do` en `PublicarInmueble`) y transacciones ACID ante concurrencia. | Entrega servicios críticos verificados frente a fallos simulados (`httpclienttest.New`), reintentos duplicados y condiciones de carrera (`go test -race ./...`), garantizando cero duplicados y degradación elegante. |
| **CE9g** *(15 %)*<br>Inteligencia de Negocio (BI) con SQL analítico | No realiza análisis agregado de datos ni expone indicadores de negocio sobre los repositorios. | Calcula medias o conteos simples en memoria en Go iterando todos los registros sin aprovechar SQL analítico. | Implementa consultas analíticas SQL con **`db.Select[ResumenCiudadBI]`** usando **CTE (`WITH metricas AS (...)`)** y ***window function*** **`RANK() OVER (ORDER BY precio_m2_medio DESC)`** en **`/api/bi/mercado`** (`handlers/mercadobi/mercadobi.go`). | Visualiza los indicadores de mercado (precio medio, precio/m² y ranking por ciudad/provincia) mediante librería gráfica (**Chart.js / Apache ECharts**) y exportación CSV/JSON, verificado con `TestEndpointBIMercadoCalculaRankingPorCiudad`. | Diseña una capa analítica extensible (separación OLTP/OLAP, métricas estadísticas robustas, panel interactivo en frontend React/Inertia y criterios claros de evolución hacia motores analíticos dedicados). |
| **CE9h** *(5 %)*<br>CI/CD con Go, observabilidad y OWASP Top 10 | No dispone de pruebas automatizadas, ni observabilidad, ni revisión de seguridad ni pipeline de CI. | Añade algún test aislado o logs sin formato estructurado, sin análisis estático ni auditoría de vulnerabilidades. | Incorpora logs JSON con **`log/slog`**, healthcheck **`/up`**, trazas **OpenTelemetry** configurables y verificación básica con **`gofmt`**, **`go vet`** y **`go test -race ./...`**. | Automatiza un pipeline **CI/CD en GitHub Actions** ejecutando **`gofmt`**, **`go vet`**, **`go test -race ./...`** y **`govulncheck`**, junto a revisión documentada frente a **OWASP Top 10** (inyección, XSS, auth/authz, secretos, `APP_DEBUG`). | Consolida una cultura completa de ingeniería en producción: observabilidad integral (`slog` + OpenTelemetry + `/up`), suite verde con `-race`, auditoría OWASP Top 10 cerrada, ADRs y despliegue continuo seguro en contenedor. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
