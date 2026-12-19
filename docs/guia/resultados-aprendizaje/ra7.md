---
hide:
  - navigation
---

# RA7. Desarrolla servicios web reutilizables y accesibles mediante protocolos web, verificando su funcionamiento.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA7` |
| **Peso en el módulo** | **15 %** |
| **Unidad didáctica asociada** | [UD8. Servicios web y APIs REST en Laravel Go](../../temario/ud08/index.md) |
| **Boletín de prácticas** | [Boletín UD8](../../ejercicios/ud08.md) |
| **Número de criterios** | 8 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE7a** | Se han reconocido las características propias y el ámbito de aplicación de los servicios web. | 5 % | 0,75 % |
| **CE7b** | Se han reconocido las ventajas de utilizar servicios web para proporcionar acceso a funcionalidades incorporadas a la lógica de negocio de una aplicación. | 5 % | 0,75 % |
| **CE7c** | Se han identificado las tecnologías y los protocolos implicados en el consumo de servicios web. | 10 % | 1,50 % |
| **CE7d** | Se han utilizado los estándares y arquitecturas más difundidos e implicados en el desarrollo de servicios web. | 25 % | 3,75 % |
| **CE7e** | Se ha programado un servicio web. | 15 % | 2,25 % |
| **CE7f** | Se ha verificado el funcionamiento del servicio web. | 20 % | 3,00 % |
| **CE7g** | Se ha consumido el servicio web. | 15 % | 2,25 % |
| **CE7h** | Se ha documentado un servicio web. | 5 % | 0,75 % |
| **Total** | **8 criterios de evaluación** | **100 %** | **15,00 %** |

---

## Rúbrica de evaluación (UD8 · APIs REST, Bearer SHA-256, `httpclient` y `laraveltest` en `inmobiliaria-laravel-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD8](../../temario/ud08/index.md), el [Boletín UD8](../../ejercicios/ud08.md) y la API RESTful de **`inmobiliaria-laravel-go`** en **Laravel for Go `v0.4.0` (beta)**.

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE7a** *(5 %)*<br>Características y ámbito de los servicios web | No comprende qué es una API web ni en qué se diferencia de una aplicación tradicional que solo devuelve HTML. | Describe de forma vaga que una API intercambia JSON, pero confunde naturaleza *stateless* con sesiones de navegador o desconoce sus ámbitos de uso. | Reconoce y explica las propiedades clave de los servicios web (**interoperabilidad**, naturaleza ***stateless***, desacople cliente/servidor, JSON/XML) y su uso en apps móviles, SPAs e integraciones. | Contrasta con precisión APIs públicas externas (p. ej. servicio catastral) frente a APIs privadas de negocio, identificando requisitos de autenticación, contrato y control de tasa. | Evalúa de forma crítica el papel de las APIs en arquitecturas modernas (multiplataforma, B2B, microservicios), anticipando evolución de contratos, versionado y compatibilidad hacia atrás. |
| **CE7b** *(5 %)*<br>Ventajas de exponer la lógica de negocio | No identifica por qué conviene exponer la lógica de negocio mediante servicios web en lugar de acceder directamente a la BD. | Menciona la reutilización de forma genérica sin vincularla con validación centralizada, autorización ni independencia de clientes. | Explica las ventajas de centralizar reglas de negocio, validación, políticas (`auth.Authorize`) y despacho asíncrono (`queue.Dispatch`) detrás de una API reutilizable. | Argumenta cómo una única API en **Laravel for Go `v0.4.0`** sirve simultáneamente al frontend React/Inertia, a clientes móviles y a integraciones externas manteniendo una única fuente de verdad. | Propone contratos de servicio reutilizables y desacoplados (Value Objects en `domain/`, respuestas homogéneas, permisos consistentes y abstracción total del esquema físico de BD). |
| **CE7c** *(10 %)*<br>Tecnologías y protocolos de consumo | Desconoce cómo se estructuran las peticiones/respuestas HTTP (`Accept`, `Content-Type`, `Authorization`) o cómo probar una API. | Realiza alguna petición `GET` simple, pero omite cabeceras `Authorization: Bearer`, desconoce **CORS** o confunde códigos HTTP. | Identifica y usa HTTP/HTTPS, JSON, verbos estándar, cabeceras (`Accept`, `Content-Type`, `Authorization: Bearer`) y clientes como **Bruno**, **Postman** o `curl`. | Configura variables/entornos en Bruno/Postman, comprende **CORS** en peticiones *cross-origin* desde el navegador y diferencia correctamente `401` vs. `403` vs. `422` vs. `429`. | Domina el ecosistema completo de consumo (HTTP/TLS, negociación de contenido, política CORS por lista blanca de orígenes, *timeouts*, reintentos y manejo robusto de errores de red). |
| **CE7d** *(25 %)*<br>Estándares y arquitecturas (REST, GraphQL, SOAP) | No distingue **REST**, **GraphQL** ni **SOAP** o diseña URLs con verbos arbitrarios y respuestas `200 OK` para errores. | Aplica REST de forma parcial, devolviendo códigos HTTP incoherentes o exponiendo campos secretos (`Password`, `APIToken`) en el JSON. | Compara correctamente **REST**, **GraphQL** y **SOAP**, y aplica principios **RESTful** en **`routes/api.go`** (`GET /inmuebles`, `GET /inmuebles/{inmueble}`, `POST /inmuebles`, `DELETE /inmuebles/{inmueble}`) con códigos `200/201/204/401/403/404/422`. | Genera respuestas limpias con **`web.JSON(...)`**, `WithStatus(http.StatusCreated)`, `web.NoContent()`, `web.Abort(...)`, `web.Fail(err)` y oculta secretos con **`json:"-"`** (`Password`, `RememberToken`, `APIToken`). | Diseña contratos RESTful impecables: filtrado tipado (`r.Query[FiltroInmuebles]()`), limitación de tasa (**`middleware.ThrottlePerMinute(60)`**), guard *stateless* Bearer, precarga `.With(...)` sin *N+1* y cero filtración de trazas o secretos. |
| **CE7e** *(15 %)*<br>Programación del servicio web | No logra implementar endpoints funcionales en `routes/api.go` o las rutas fallan con errores `500`. | Programa endpoints básicos de lectura, pero falla al integrar validación, *rate limiting* o autenticación *stateless*. | Programa el servicio REST de **`inmobiliaria-laravel-go`** (`version`, `inmuebles.Index`, `Show`, `Store`, `Destroy`, `mercadobi.Resumen`) protegido por **`middleware.ThrottlePerMinute(60)`**. | Implementa el guard *stateless* **`auth.Via(apitokens.User)`** (hash **SHA-256** almacenado en `api_token` mediante `apitokens.HashToken` y `r.BearerToken()`), validación `r.Validate[CrearInmueble]()` y autorización `models.DeleteInmueble`. | Entrega una API segura y modular en **Laravel for Go `v0.4.0`**: *handlers* finos, verificación del Value Object `domain.ParseReferenciaCatastral`, despacho en cola `jobs.SincronizarCatastro` y respuestas JSON consistentes con `json:"-"`. |
| **CE7f** *(20 %)*<br>Verificación del servicio web | No verifica los endpoints ni comprueba casos de error; asume que funciona sin evidencias. | Realiza pruebas manuales aisladas del camino feliz sin probar autenticación, permisos, validación ni APIs externas simuladas. | Verifica los endpoints con una colección en **Bruno/Postman** comprobando éxito y error (`200`, `201`, `204`, `401`, `403`, `404`, `422`) y ejecuta `go test`. | Automatiza pruebas de integración con **`laraveltest`** (**`tests.New(t)`**, `WithToken`, `AssertOK`, `AssertCreated`, `AssertUnauthorized`, `AssertForbidden`, `AssertUnprocessable`, `AssertNoContent`, `AssertJSONPath`, `AssertJSONCount`). | Combina colecciones reproducibles de Bruno/Postman con una suite **`laraveltest`** determinista que incluye **`queuetest.New`** (`AssertPushed`) y **`httpclienttest.New`** (`Respond`, `AssertSucceeded`) sin depender de Internet. |
| **CE7g** *(15 %)*<br>Consumo del servicio web | No consigue consumir ni la API propia ni un servicio externo desde Go o JavaScript. | Realiza una petición `GET` básica, pero falla al enviar cabeceras `Bearer`, gestionar *timeouts* o tratar errores HTTP. | Consume servicios externos desde servidor con **`go.laravel.com/httpclient`** (`httpclient.Timeout(5*time.Second).Get(ctx, url)`) y desde cliente con **`fetch` + `async/await`**. | Gestiona el consumo completo con **`Authorization: Bearer`**, errores de red y respuestas `401`/`422`/`5xx`, y resuelve correctamente **CORS** en llamadas `fetch` desde el navegador. | Construye integraciones desacopladas y resilientes (p. ej. `jobs.SincronizarCatastro` con `httpclient.Timeout` y pruebas con `httpclienttest.New`, más cliente `fetch` tipado con gestión explícita de estados y errores). |
| **CE7h** *(5 %)*<br>Documentación del servicio web | No documenta el código Go ni los endpoints de la API, impidiendo su consumo sin leer el código fuente. | Incluye comentarios mínimos o una lista informal de rutas sin parámetros, cabeceras ni códigos de respuesta. | Documenta tipos y *handlers* con comentarios **GoDoc** (`go doc`) y exporta una colección documentada de **Bruno/Postman** o especificación **OpenAPI**. | Mantiene sincronizada una especificación **OpenAPI** junto a **GoDoc**, detallando autenticación `Bearer`, esquemas de petición/respuesta, `ThrottlePerMinute` y códigos de error. | Entrega documentación lista para integración por terceros: GoDoc riguroso, OpenAPI/Bruno/Postman con ejemplos reales de éxito y error, y guía breve de obtención de token y ejecución de pruebas. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
