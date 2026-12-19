---
hide:
  - navigation
---

# UD8. Servicios web y APIs REST en Laravel for Go

| Propiedad | Valor |
| :--- | :--- |
| **Resultado de aprendizaje** | [RA7 · Servicios web y protocolos (15 %)](../../guia/resultados-aprendizaje/ra7.md) |
| **Criterios de evaluación** | `CE7a` – `CE7h` |
| **Proyecto de clase** | `inmobiliaria-laravel-go` |
| **Boletín práctico** | [Boletín UD8](../../ejercicios/ud08.md) |

Una aplicación empresarial rara vez vive aislada en un navegador HTML: comparte su lógica de negocio con aplicaciones móviles, frontends desacoplados, portales de terceros o procesos internos. En esta unidad expones y consumes servicios web en **`inmobiliaria-laravel-go`** con **Laravel for Go (`v0.4.0` beta)** aplicando diseño RESTful, autenticación *stateless* con *Bearer token* SHA-256, *rate limiting*, cliente HTTP con *timeout*, CORS, pruebas automatizadas con `laraveltest` y documentación profesional.

!!! note "Laravel for Go v0.4 (beta)"
    Las rutas declaradas en `routes/api.go` se sirven bajo `/api` **sin sesión ni cookies** (grupo *stateless*). Los errores de validación, autorización o ausencia de registro devueltos mediante `web.Fail(err)` se serializan como JSON cuando el cliente envía `Accept: application/json`, y `encoding/json/v2` respeta estrictamente las etiquetas `json:"..."` y `json:"-"`.

---

## 1. Servicios web y comparativa de arquitecturas (REST, GraphQL y SOAP)

Un servicio web expone reglas de negocio y datos a través de HTTP/HTTPS con un formato interoperable (habitualmente JSON). Centralizar esa lógica en una API ofrece tres ventajas directas: **una única fuente de verdad** para validaciones y permisos, **independencia de cliente** (web, móvil, CLI, B2B) y **despliegue desacoplado** del esquema físico de la base de datos.

| Característica | **REST** | **GraphQL** | **SOAP** |
| :--- | :--- | :--- | :--- |
| **Formato principal** | JSON (ocasionalmente XML) | JSON sobre `POST` | XML con contrato WSDL |
| **Enrutado y verbos** | Recursos en URL + `GET/POST/PUT/PATCH/DELETE` | Un único endpoint `/graphql` (*queries*/*mutations*) | Operaciones RPC sobre `POST` |
| **Caché HTTP** | Nativa (ETag, `Cache-Control`, CDN en `GET`) | Compleja (requiere caché en cliente/aplicación) | No aprovecha caché HTTP |
| **Acoplamiento de payload** | Fijo por endpoint (posible *over-fetching*) | El cliente pide exactamente los campos necesarios | Estricto por esquema XSD |
| **Ámbito habitual** | APIs públicas, CRUD empresarial, microservicios | Pantallas móviles con datos muy agregados | Banca, administraciones, ERP heredados |

En **`inmobiliaria-laravel-go`** elegimos **RESTful JSON** por su simplicidad, su aprovechamiento directo de los códigos HTTP y su compatibilidad universal con cualquier cliente (`curl`, Bruno, Postman, `fetch`, apps móviles).

---

## 2. Diseño de rutas en `routes/api.go`

En `inmobiliaria-laravel-go/routes/api.go`, todas las rutas reciben automáticamente el prefijo `/api` y se organizan en grupos por responsabilidad y protección:

```go
package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/inmuebles"
	"app/handlers/mercadobi"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(middleware.ThrottlePerMinute(60)).Group(func(route *routing.Router) {
		route.Get("/inmuebles", inmuebles.Index)
		route.Get("/inmuebles/{inmueble}", inmuebles.Show)
		route.Get("/bi/mercado", mercadobi.Resumen)

		route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
			route.Post("/inmuebles", inmuebles.Store)
			route.Delete("/inmuebles/{inmueble}", inmuebles.Destroy)
		})
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"laravel":  laravel.Version,
		"proyecto": "DAWmobiliaria Go",
	})
}
```

| Método | Ruta completa | Autenticación | Propósito | Código de éxito |
| :--- | :--- | :---: | :--- | :---: |
| `GET` | `/api/version` | Pública | Versión del framework y del servicio | `200 OK` |
| `GET` | `/api/inmuebles` | Pública | Listado filtrado con `ciudad` y `perfil` precargados | `200 OK` |
| `GET` | `/api/inmuebles/{inmueble}` | Pública | Detalle de un inmueble | `200 OK` |
| `GET` | `/api/bi/mercado` | Pública | Analítica BI por ciudad (UD9) | `200 OK` |
| `POST` | `/api/inmuebles` | Bearer token | Alta validada + política + encola `SincronizarCatastro` | `201 Created` |
| `DELETE` | `/api/inmuebles/{inmueble}` | Bearer token | Borrado autorizado por propietario o admin | `204 No Content` |

---

## 3. Respuestas JSON tipadas, ocultación de secretos y códigos HTTP

El paquete `web` ofrece constructores claros para cada respuesta de API:

- **`web.JSON(lista)`**: devuelve `200 OK` con `Content-Type: application/json`.
- **`web.JSON(inmueble).WithStatus(http.StatusCreated)`**: devuelve `201 Created` tras un `POST` exitoso.
- **`web.NoContent()`**: devuelve `204 No Content` sin cuerpo tras un `DELETE`.
- **`web.Abort(http.StatusNotFound)`** / **`web.Abort(http.StatusUnprocessableEntity)`**: corta la ejecución devolviendo el código HTTP indicado.
- **`web.Fail(err)`**: mapea errores conocidos de Laravel for Go (`*db.NotFoundError` → `404`, errores de validación → `422`, denegaciones de `auth.Authorize` → `403`, invitados → `401`).

### 3.1 Protección de secretos con `json:"-"`

En Go nunca necesitas recordar un `unset()` manual antes de serializar un usuario: basta etiquetar los campos sensibles con **`json:"-"`** en `models/user.go`:

```go
Password        string     `json:"-"`
RememberToken   *string    `json:"-"`
APIToken        *string    `json:"-"`
```

Además, las relaciones no precargadas usan `omitzero` (`json:"ofertas,omitzero"`), evitando enviar arrays o punteros `null` innecesarios cuando no se pidió `.With("ofertas")`.

### 3.2 Semántica de códigos HTTP

| Código | Significado | Cuándo devolverlo |
| :---: | :--- | :--- |
| `200` | OK | Lectura correcta (`GET`) |
| `201` | Created | Recurso creado (`POST`) |
| `204` | No Content | Borrado correcto sin cuerpo (`DELETE`) |
| `401` | Unauthorized | Falta token Bearer o es inválido |
| `403` | Forbidden | Token válido, pero la política (`auth.Authorize`) deniega la acción |
| `404` | Not Found | ID no numérico o registro inexistente |
| `422` | Unprocessable Entity | Datos inválidos (`r.Validate` o regla de dominio `domain.ParseReferenciaCatastral`) |
| `429` | Too Many Requests | Límite de peticiones superado (`ThrottlePerMinute`) |
| `500` | Internal Server Error | Fallo inesperado (sin exponer trazas ni secretos si `APP_DEBUG=false`) |

---

## 4. Rate Limiting con `middleware.ThrottlePerMinute`

La API pública y autenticada está protegida mediante **`middleware.ThrottlePerMinute(60)`**, que implementa un algoritmo ***token bucket*** (permite ráfagas hasta 60 peticiones y repone capacidad de forma gradual).

Opciones útiles del paquete `middleware`:

- `middleware.ThrottlePerSecond(n)`, `ThrottlePerMinute(n)`, `ThrottlePerHour(n)`, `ThrottlePerDay(n)` o `ThrottlePer(n, duracion)`.
- `.WithBucket("uploads")` para aislar el contador de una ruta concreta del resto del grupo.
- `.WithLimits(rate.PerDay(100))` para combinar ráfaga corta y cuota diaria.
- `.Globally()` para compartir un único cupo entre todos los clientes.

!!! tip "Orden entre `auth.Via` y `ThrottlePerMinute`"
    Si colocas `middleware.ThrottlePerMinute(60)` **después** de `auth.Via(apitokens.User)`, Laravel for Go contabiliza el límite por **ID de usuario** (compartido entre sus dispositivos). Si se coloca antes, contabiliza por **IP** (como en clientes anónimos). En producción usa `CACHE_STORE=database` o `CACHE_STORE=redis` para que el cupo sea compartido entre varias réplicas del binario.

---

## 5. Autenticación *stateless* con Bearer token (SHA-256)

A diferencia de las sesiones web con cookie y CSRF, una API *stateless* autentica **cada petición de forma independiente** mediante la cabecera `Authorization: Bearer <token>`.

En `handlers/apitokens/apitokens.go`:

```go
package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// HashToken devuelve el digest SHA-256 hexadecimal del token plano para almacenarlo en BD.
func HashToken(tokenPlano string) string {
	sum := sha256.Sum256([]byte(tokenPlano))
	return hex.EncodeToString(sum[:])
}

// User implementa un request guard stateless leyendo `Authorization: Bearer <token>`.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().
		WhereEq("api_token", HashToken(token)).
		First(r)

	return auth.Found(&user, err)
}
```

Por qué este diseño es seguro:

1. **Nunca se guarda el token en claro** en la tabla `users`: solo su digest **SHA-256** de 64 caracteres hexadecimales. Aunque alguien filtrase una copia de la base de datos, no podría reutilizar los tokens directamente.
2. **Por qué SHA-256 y no Argon2id aquí:** las contraseñas humanas tienen baja entropía y requieren *hash* lento (Argon2id/bcrypt); un token aleatorio largo (≥ 32 bytes) tiene alta entropía y se busca indexado por igualdad exacta en cada petición API.
3. **`auth.Found(&user, err)`**: distingue limpiamente un usuario encontrado de un `sql.ErrNoRows` (devuelve `nil, nil` para que el middleware responda `401 Unauthorized` en lugar de `404`).
4. **Uso en rutas:** `route.Middleware(auth.Via(apitokens.User))` conecta el guard *stateless* con las mismas políticas `auth.Authorize` que usa la parte web.

---

## 6. Consumo de servicios web (servidor y cliente) y CORS

### 6.1 Desde servidor con `go.laravel.com/httpclient`

En **`jobs/sincronizar_catastro.go`**, el backend consulta un servicio externo fijando explícitamente un *timeout* de 5 segundos y pasando el `ctx` del *job*:

```go
url := fmt.Sprintf("https://catastro.ejemplo.daw/api/v1/parcelas/%s", j.ReferenciaCatastral)
res, err := httpclient.Timeout(5*time.Second).Get(ctx, url)
if err != nil {
	return err
}
```

Métodos más frecuentes del cliente HTTP:

- `httpclient.Get(ctx, url)` / `Post` / `Put` / `Patch` / `Delete` (devuelve `*httpclient.Response` incluso en `4xx`/`5xx`; usa `res.EnsureSuccessful()` si quieres convertir códigos no `2xx` en error).
- `httpclient.Token(token).GetJSON[MiStruct](ctx, url)` para enviar Bearer token y decodificar la respuesta JSON en un solo paso.
- `httpclient.JSON(payload).Post(ctx, url)` para enviar cuerpos JSON tipados.
- **`res.Successful()`**, **`res.Failed()`**, **`res.JSON[T]()`**, **`res.Text()`** para inspeccionar el resultado.

### 6.2 Desde cliente navegador con `fetch` y configuración CORS

Cuando una aplicación frontend alojada en otro origen (por ejemplo `https://app.ejemplo.daw` o `http://localhost:5173`) consume `/api/inmuebles` con `fetch`:

```js
async function listarInmuebles(operacion = "venta") {
  const res = await fetch(`https://api.ejemplo.daw/api/inmuebles?operacion=${encodeURIComponent(operacion)}`, {
    headers: { Accept: "application/json" },
  });
  if (!res.ok) {
    throw new Error(`HTTP ${res.status}`);
  }
  return res.json();
}
```

El navegador aplica la política de mismo origen (*Same-Origin Policy*). Laravel for Go incluye el middleware global **`middleware.HandleCORS`**, que por defecto responde CORS solo bajo `api/*`. En producción conviene restringir explícitamente los orígenes permitidos en `bootstrap/app.go`:

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Replace(middleware.HandleCORS{
		Paths:            []string{"api/*"},
		AllowedOrigins:   []string{"https://app.ejemplo.daw"},
		AllowCredentials: true,
		MaxAge:           time.Hour,
	})
},
```

---

## 7. Verificación automatizada con `laraveltest`, `queuetest` y `httpclienttest`

El paquete `tests/tests.go` construye la misma aplicación que `main.go` usando una base de datos SQLite en memoria (`sqlite::memory:`), caché/sesiones/workflows en memoria y `laraveltest.RefreshDatabase` para aislar cada prueba:

```go
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DATABASE_URL":         "sqlite::memory:",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
```

En `tests/feature/inmuebles_api_test.go` probamos todo el contrato sin tocar Internet ni arrancar procesos externos:

- **Consultas filtradas y *eager loading*:**
  ```go
  client.GetJSON("/api/inmuebles?operacion=venta&precio_max=250000").
      AssertOK().
      AssertJSONCount("", 1).
      AssertJSONPath("0.titulo", "Ático luminoso centro Alicante").
      AssertJSONPath("0.ciudad.nombre", "Alicante").
      AssertJSONPath("0.perfil.certificado_energetico", "A")
  ```
- **Autenticación `401`, validación `422`, alta `201` y cola con `queuetest.New`:**
  ```go
  queued := queuetest.New(client)

  client.PostJSON("/api/inmuebles", map[string]any{"titulo": "Sin token"}).
      AssertUnauthorized()

  client.WithToken(tokenPlano).PostJSON("/api/inmuebles", map[string]any{
      "ciudad_id":            ciudad.ID,
      "referencia_catastral": "INVALIDA",
      // ...
  }).AssertUnprocessable()

  client.WithToken(tokenPlano).PostJSON("/api/inmuebles", map[string]any{
      "ciudad_id":            ciudad.ID,
      "referencia_catastral": "9872023vh5797s0001wx",
      // ...
  }).AssertCreated().
      AssertJSONPath("referencia_catastral", "9872023VH5797S0001WX")

  queued.AssertPushed(func(job queuetest.Job[jobs.SincronizarCatastro]) bool {
      return job.Job.ReferenciaCatastral == "9872023VH5797S0001WX"
  })
  ```
- **Autorización `403` vs `204`:**
  ```go
  client.WithToken(tokenIntruso).DeleteJSON(ruta).AssertForbidden()
  client.WithToken(tokenAdmin).DeleteJSON(ruta).AssertNoContent()
  ```
- **Simulación de API externa con `httpclienttest.New`:**
  ```go
  httpFake := httpclienttest.New(client)
  httpFake.Respond("catastro.ejemplo.daw/api/v1/parcelas/*", httpclienttest.JSON(map[string]any{
      "verificado": true,
      "superficie": 105,
  }))

  client.Attempt(jobs.SincronizarCatastro{
      InmuebleID:          1,
      ReferenciaCatastral: "9872023VH5797S0001WX",
  }).AssertSucceeded()
  ```

---

## 8. Documentación: GoDoc, OpenAPI 3.1 y Bruno/Postman

Una API reutilizable necesita documentación técnica en tres planos complementarios:

1. **GoDoc (documentación de código):** cada función y tipo exportado comienza con un comentario con su propio nombre. Puedes inspeccionar los paquetes del proyecto con `go doc ./handlers/inmuebles` o levantar un visor local con `go doc -http=:6060`.
2. **OpenAPI 3.1:** archivo `openapi.yaml` versionado en el repositorio que describe rutas, esquemas JSON, esquema de seguridad `bearerAuth` y respuestas (`200`, `201`, `204`, `401`, `403`, `404`, `422`, `429`). Permite generar clientes tipados o renderizar documentación interactiva (Swagger UI / Redoc / Scalar).
3. **Colección Bruno / Postman:** ficheros reproducibles en Git con variables `{{base_url}}` y `{{token}}` que cubren tanto el camino feliz como los errores esperados, listos para que cualquier equipo verifique la API en segundos.

---

## Práctica y evaluación

- Repasa los criterios `CE7a`–`CE7h` en [RA7. Servicios web](../../guia/resultados-aprendizaje/ra7.md).
- Completa los retos prácticos del [Boletín UD8](../../ejercicios/ud08.md).
