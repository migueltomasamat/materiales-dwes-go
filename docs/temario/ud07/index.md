---
hide:
  - navigation
---

# UD7. Desarrollo full-stack con Laravel for Go

| Propiedad | Valor |
| :--- | :--- |
| **Resultado de aprendizaje** | [RA8 · Frameworks web en servidor (8 %)](../../guia/resultados-aprendizaje/ra8.md) |
| **Criterios de evaluación** | `CE8a` – `CE8g` |
| **Proyecto de clase** | `inmobiliaria-laravel-go` |
| **Boletín práctico** | [Boletín UD7](../../ejercicios/ud07.md) |

Tras dominar la capa de persistencia en la UD6, ahora construyes la aplicación web completa con **Laravel for Go (`v0.4.0` beta)**: arranque de la aplicación, enrutado y *middleware*, validación tipada, renderizado híbrido con **Inertia v3 + React** (y vistas HTML de servidor), relaciones completas entre modelos, autenticación de sesión, políticas de autorización, *factories*, correo electrónico, colas asíncronas y tareas programadas.

!!! note "Laravel for Go v0.4 (beta)"
    En **`inmobiliaria-laravel-go`** todas las piezas se declaran explícitamente en `bootstrap/app.go` (sin magia oculta de descubrimiento dinámico), las relaciones se cargan siempre con `.With(...)` y las políticas de autorización se comprueban en tiempo de compilación mediante funciones tipadas (`auth.Ability[User]`).

---

## 1. Arquitectura y ciclo de vida de una petición HTTP

El servidor HTTP estándar de Go arranca desde un `main.go` mínimo que delega en `bootstrap.Options()`:

```go
package main

import (
	laravel "go.laravel.com"

	"app/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
```

<iframe class="anatomy-embed" src="../../assets/ud07/ciclo-laravel-go.html" title="Ciclo de vida de una petición HTTP en Laravel for Go" loading="lazy"></iframe>

Cada petición atraviesa estas fases en orden:

1. **Kernel HTTP:** recibe `*http.Request`, lo envuelve en `*web.Request`, asigna un `request_id`, resuelve `X-Forwarded-*` solo para proxies de confianza e inyecta la aplicación en el `context.Context`. Si la ruta coincide con `Health` (`/up`), responde `200 OK` antes de ejecutar middleware.
2. **Middleware global:** aplica cabeceras de seguridad, valida hosts, responde CORS (`HandleCORS`) y recorta espacios en cadenas de entrada.
3. **Router:** resuelve `routes/web.go` o `routes/api.go`; si no coincide la ruta, comprueba ficheros estáticos en `public/` y, en último término, ejecuta `route.Fallback`.
4. **Grupo de middleware:**
   - El grupo **`web`** descifra cookies, abre la sesión, verifica CSRF y ejecuta lo que añadamos en `bootstrap/app.go` (`auth.Session[models.User]{}` e `inertia.Middleware`).
   - El grupo **`api`** arranca limpio (sin sesión ni cookies), ideal para servicios *stateless*.
5. **Handler:** ejecuta la lógica de negocio y devuelve `*web.Response`. Si devuelve `web.Fail(err)` o entra en pánico, el kernel lo traduce a una respuesta HTTP segura sin tumbar el servidor.

### 1.1 Configuración central en `bootstrap/app.go`

En `inmobiliaria-laravel-go/bootstrap/app.go` se cablean rutas, middleware, vistas, drivers, migraciones, *seeders*, comandos, planificación, *listeners*, *jobs*, *workflows* y servicios:

```go
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,

		Services: laravel.BuildServices(services.New),
	}
}
```

El estado de la aplicación **nunca vive en variables globales**: viaja en el `context.Context` de cada petición, comando o *job*. Gracias a ello los tests pueden levantar múltiples instancias aisladas en paralelo.

---

## 2. Enrutado (`routes/web.go` y `routes/api.go`) y middleware

Las rutas web se definen en `routes/web.go`:

```go
package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
```

Las rutas de API viven en `routes/api.go` bajo el prefijo automático `/api` y aceptan grupos anidados con middleware específico (`ThrottlePerMinute`, `auth.Via`):

```go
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
```

Los parámetros de ruta como `{inmueble}` se leen de forma segura con `r.PathInt("inmueble")` o directamente mediante `model.FromRoute[models.Inmueble](r)`.

---

## 3. Validación tipada y parámetros de consulta

Nunca confíes en los datos enviados desde el navegador. Laravel for Go combina `encoding/json/v2`, transformaciones declarativas (`transform:"uppercase"`) y reglas de validación comprobadas en tiempo de compilación.

En `handlers/inmuebles/inmuebles.go`:

```go
type FiltroInmuebles struct {
	Operacion string `json:"operacion"`
	PrecioMax int64  `json:"precio_max"`
	Q         string `json:"q"`
}

type CrearInmueble struct {
	CiudadID            int64   `json:"ciudad_id"`
	ReferenciaCatastral string  `json:"referencia_catastral" transform:"uppercase"`
	Titulo              string  `json:"titulo"`
	Descripcion         *string `json:"descripcion"`
	Tipo                string  `json:"tipo"`
	Operacion           string  `json:"operacion"`
	Precio              int64   `json:"precio"`
	MetrosCuadrados     int     `json:"metros_cuadrados"`
	Habitaciones        int     `json:"habitaciones"`
}

func (f *CrearInmueble) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CiudadID, rule.Required, model.Exists[models.Ciudad]("id")),
		rule.Field(&f.ReferenciaCatastral, rule.Required, rule.Min(20), rule.Max(20), model.Unique[models.Inmueble]("referencia_catastral")),
		rule.Field(&f.Titulo, rule.Required, rule.Min(5), rule.Max(160)),
		rule.Field(&f.Tipo, rule.Required, rule.In("piso", "chalet", "atico", "local")),
		rule.Field(&f.Operacion, rule.Required, rule.In("venta", "alquiler")),
		rule.Field(&f.Precio, rule.Min(100)),
		rule.Field(&f.MetrosCuadrados, rule.Min(15)),
		rule.Field(&f.Habitaciones, rule.Min(0), rule.Max(20)),
	)
}
```

Dentro de los *handlers*:

- **`filtro, err := r.Query[FiltroInmuebles]()`**: vincula automáticamente `?operacion=venta&precio_max=250000&q=atico` al struct tipado.
- **`form, err := r.Validate[CrearInmueble]()`**: ejecuta primero la autorización (si el struct define un método `Authorize(r *web.Request) error`), aplica transformaciones como `uppercase`, valida todas las reglas (incluidas `model.Exists` y `model.Unique` contra la BD usando `r` como contexto) y, si algo falla, `web.Fail(err)` responde **`422 Unprocessable Entity`** en peticiones JSON o redirige con los errores en sesión en formularios Inertia/web.

---

## 4. Interfaz dinámica: Inertia v3 + React y vistas HTML de servidor

Laravel for Go ofrece dos enfoques complementarios para construir la capa de presentación sin duplicar una API aparte cuando no la necesitas:

### 4.1 Inertia v3 + React (interfaz principal de `inmobiliaria-laravel-go`)

En la primera carga de página, el servidor entrega la vista raíz `resources/views/app.html` con los *assets* compilados por Vite. En las navegaciones siguientes, Inertia intercambia únicamente JSON con el nombre del componente y sus *props*:

```html
<!DOCTYPE html>
<html lang="es">
    <head>
        <meta charset="utf-8">
        {{viteReactRefresh}}
        {{vite "resources/js/app.tsx" (print "resources/js/pages/" .Component ".tsx")}}
        {{.Head}}
    </head>
    <body>
        {{.Body}}
    </body>
</html>
```

El handler `handlers/welcome/welcome.go` renderiza `resources/js/pages/Welcome.tsx` pasando sus *props*:

```go
func Show(r *web.Request) *web.Response {
	return inertia.Render("Welcome", inertia.Props{"laravelVersion": laravel.Version})
}
```

Puntos clave de Inertia en `go.laravel.com/inertia`:

- **Datos compartidos (`Share`):** la función `share(r *web.Request)` en `bootstrap/app.go` envía automáticamente `name` y `status` (mensajes *flash* de sesión) a todas las páginas React.
- **Tipado estricto con `inertia.RenderPage`:** puedes definir un struct con etiquetas `json` y método `Component() string` para comprobar las *props* al compilar.
- **Solo rutas `web`:** llamar a `inertia.Render` dentro de `routes/api.go` (sin `inertia.Middleware`) produce un error de servidor.
- **Pruebas directas:** `client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)`.

### 4.2 Referencia a vistas HTML en servidor (`web.View`)

Para páginas puras en servidor (ideal con `htmx`), la vista raíz de Inertia o el cuerpo de los correos electrónicos, Laravel for Go utiliza **`html/template`** (con auto-escape contextual anti-XSS):

```go
return web.View("inmuebles.listado", datos)
```

- La notación con puntos (`inmuebles.listado`) resuelve `resources/views/inmuebles/listado.html`.
- `view.Exists(r, nombre)` permite comprobar si existe una plantilla antes de renderizarla.
- `view.Render(ctx, nombre, data)` devuelve el HTML como `[]byte` (útil al generar informes desde un *job* o guardar en almacenamiento).

| Enfoque | Tecnología | Cuándo elegirlo |
| :--- | :--- | :--- |
| **Inertia v3 + React** | `inertia.Render` + Vite + TSX | Aplicaciones interactivas con estado de interfaz rico sin mantener un router frontend ni API separada |
| **Vistas HTML servidor** | `web.View` (`html/template`) | Páginas ligeras, *landing pages*, emails HTML o interactividad progresiva con `htmx` |
| **API JSON desacoplada** | `web.JSON` en `routes/api.go` | Clientes externos, apps móviles, integraciones B2B (UD8) |

---

## 5. Relaciones entre modelos (1:1, 1:N, N:1 y N:M)

Las relaciones se declaran como campos del struct con la etiqueta `model:"..."`. No son columnas reales de la tabla: solo se pueblan cuando la consulta llama a `.With(...)`.

| Cardinalidad | Etiqueta en Go | Tipo del campo | Ejemplo en `inmobiliaria-laravel-go` |
| :--- | :--- | :--- | :--- |
| **1:1** | `model:"has_one"` | `*Perfil` | `Inmueble.Perfil` (`perfiles.inmueble_id` único) |
| **1:N** | `model:"has_many"` | `[]Oferta` | `Inmueble.Ofertas`, `User.Inmuebles`, `Provincia.Ciudades` |
| **N:1** (inversa) | `model:"belongs_to"` | `*Ciudad` | `Inmueble.Ciudad`, `Inmueble.User`, `Perfil.Inmueble` |
| **N:M** | `model:"belongs_to_many"` | `[]Etiqueta` | Tabla intermedia en orden alfabético con índice único compuesto |

Extracto real de `models/inmueble.go`:

```go
type Inmueble struct {
	model.Model
	// ...
	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Ciudad  *Ciudad  `json:"ciudad,omitzero" model:"belongs_to"`
	Perfil  *Perfil  `json:"perfil,omitzero" model:"has_one"`
	Ofertas []Oferta `json:"ofertas,omitzero" model:"has_many"`
}
```

Para una relación **N:M** (por ejemplo, `Inmueble` y `Etiqueta`), se crea la tabla pivote en una migración con clave única compuesta y se etiqueta ambos modelos con `belongs_to_many`:

```go
// database/migrations/...
schema.Create(ctx, "etiqueta_inmueble", func(table *schema.Blueprint) {
	table.ForeignID("etiqueta_id").Constrained().CascadeOnDelete()
	table.ForeignID("inmueble_id").Constrained().CascadeOnDelete()
	table.Unique("etiqueta_id", "inmueble_id")
})

// En models.Inmueble (si el nombre no sigue el orden alfabético o columnas estándar, se especifica):
Etiquetas []Etiqueta `json:"etiquetas,omitzero" model:"belongs_to_many,table=etiqueta_inmueble,parent_column=inmueble_id,related_column=etiqueta_id"`
```

También existe `model:"has_one,of_many=latest"` (o `of_many=max:importe`) cuando un inmueble tiene muchas ofertas y solo deseas precargar la más alta o más reciente.

---

## 6. Autenticación por sesión y políticas de autorización

### 6.1 Autenticación de sesión (`auth.Session[models.User]`)

Para el tráfico web con navegador, `bootstrap/app.go` añade `auth.Session[models.User]{}` al grupo `web`. El modelo `models.User` satisface la interfaz `auth.Authenticatable`:

```go
var _ auth.Authenticatable = User{}

func (u User) EsAdmin() bool {
	return u.Role == "admin"
}

func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }
func (u User) AuthPassword() string   { return u.Password }
func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
```

Fíjate en la línea `var _ auth.Authenticatable = User{}`: si alguna vez borras o cambias la firma de un método obligatorio, el compilador avisa al instante. Además, `Password`, `RememberToken` y `APIToken` llevan `json:"-"` para impedir su fuga accidental hacia Inertia o JSON.

En cualquier *handler*, `models.CurrentUser(r)` devuelve el puntero al usuario autenticado o `nil` si es un invitado.

### 6.2 Políticas tipadas (`auth.Ability[User]` y `auth.Authorize`)

En Laravel for Go no hay *strings* mágicos de permisos: cada regla es una función que devuelve `auth.Ability[User]`, de modo que el compilador comprueba tipos y argumentos. En `models/inmueble.go`:

```go
func CreateInmueble() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.EsAdmin() || user.Role == "agente")
	}
}

func UpdateInmueble(inmueble *Inmueble) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.EsAdmin() || user.ID == inmueble.UserID)
	}
}

func DeleteInmueble(inmueble *Inmueble) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.EsAdmin() || user.ID == inmueble.UserID)
	}
}
```

Invocación en el *handler* (`handlers/inmuebles/inmuebles.go`):

```go
if err := auth.Authorize(r, models.DeleteInmueble(&inmueble)); err != nil {
	return web.Fail(err)
}
```

Comportamiento:

- Si el visitante no está autenticado, `auth.Ability` se deniega automáticamente (`403` o `401` si la ruta exige autenticación). Para permitir invitados se usa `auth.GuestAbility[User]`.
- `auth.Allow(false)` produce un error **`403 Forbidden`**. Si quieres un mensaje personalizado usa `auth.Deny("No eres el propietario.")`; si quieres ocultar que el registro existe usa `auth.DenyAsNotFound()` (`404`).
- `auth.Can(r, ability)` devuelve un booleano para decidir qué botones mostrar en la interfaz (aunque el *endpoint* **siempre** debe volver a comprobar `auth.Authorize`).

---

## 7. Factories y seeders reproducibles

Para poblar la base de datos en desarrollo y crear escenarios limpios en pruebas, `database/factories/` emplea **`factory.New`**:

```go
// database/factories/user.go
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            "agente",
	}
})

func Admin(_ *factory.Faker, user *models.User) {
	user.Role = "admin"
}
```

En `database/factories/inmobiliaria.go` se definen `factories.Provincia`, `factories.Ciudad` y `factories.Inmueble` (generando referencias catastrales válidas de 20 caracteres con `fake.Unique().Number(100000, 999999)`). En los tests se usan con `client.Create(factories.User)` o modificadores de estado `client.Create(factories.User.State(factories.Admin))`.

Los *seeders* (`database/seeders/seeders.go`) se registran en `seeders.All` y se ejecutan con `laravel migrate:fresh --seed`.

---

## 8. Correo electrónico (`go.laravel.com/mail`)

El paquete `mail` representa cada correo como un *mailable* con el método `Build() mail.Message`. La plantilla HTML se escribe en `resources/views/mails/...` y el framework genera automáticamente una versión en texto plano:

```go
package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

type OfertaRecibida struct {
	Inmueble models.Inmueble
	Importe  int64
}

func (m OfertaRecibida) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Nueva oferta de %d € en %s", m.Importe, m.Inmueble.Titulo),
		View:    "mails.oferta-recibida",
		Data:    m,
	}
}
```

Configurando `MAIL_MAILER=log` en desarrollo (valor por defecto), el correo se registra en el log sin enviar tráfico externo. En producción admite `resend`, `ses` o `failover` (reintentando entre proveedores si uno cae). Para no bloquear la respuesta HTTP al usuario, en vez de `.Send(r, ...)` se usa `.Queue(r, ...)`.

---

## 9. Colas asíncronas (`jobs.All` + `queue.Dispatch`)

Las tareas lentas o dependientes de servicios externos (como consultar el Catastro) **no deben bloquear el handler HTTP**. En `jobs/sincronizar_catastro.go`:

```go
type SincronizarCatastro struct {
	InmuebleID          int64  `json:"inmueble_id"`
	ReferenciaCatastral string `json:"referencia_catastral"`
}

func (j SincronizarCatastro) Handle(ctx context.Context) error {
	url := fmt.Sprintf("https://catastro.ejemplo.daw/api/v1/parcelas/%s", j.ReferenciaCatastral)
	res, err := httpclient.Timeout(5*time.Second).Get(ctx, url)
	if err != nil {
		return err
	}
	slog.Info("sincronizacion_catastral_completada",
		"inmueble_id", j.InmuebleID,
		"referencia", j.ReferenciaCatastral,
		"status", res.Status,
	)
	return nil
}
```

Pasos para que funcione:

1. Registrar el tipo en `jobs.All` (`jobs/jobs.go`), que se pasa a `bootstrap/app.go`.
2. Despacharlo desde el handler (`handlers/inmuebles/inmuebles.go`):
   ```go
   _, err := queue.Dispatch(r, jobs.SincronizarCatastro{
       InmuebleID:          inmueble.ID,
       ReferenciaCatastral: inmueble.ReferenciaCatastral,
   })
   ```
   Si `queue.Dispatch` se ejecuta dentro de `db.Transaction`, el framework espera automáticamente al `COMMIT` antes de encolarlo.
3. Procesar la cola con `laravel queue:work` (driver `database`, `redis` o `sqs`; en tests se usa `sync` y `queuetest.New`).
4. Opcionalmente añadir `JobOptions() queue.Options` con `Tries`, `Backoff`, `Timeout` y `Unique: true` para reintentos seguros.

---

## 10. Tareas programadas (`commands/schedule.go`)

En lugar de mantener múltiples entradas cron sueltas en el servidor, las tareas periódicas se versionan en Git dentro de `commands/schedule.go`:

```go
package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
}
```

También se pueden planificar funciones (`s.Call("nombre", fn).DailyAt("03:00")`) o *jobs* en cola (`s.Job(jobs.ResumenDiario{}).Daily()`). En producción basta una única línea de cron ejecutando el binario compilado cada minuto (`* * * * * cd /app && ./app schedule:run >> /dev/null 2>&1`), y en local se prueba con `laravel schedule:work` o se inspecciona con `laravel schedule:list`. Cuando dos procesos puedan coincidir, encadena `.WithoutOverlapping()` con un almacén de caché compartido (`database` o `redis`).

---

## Práctica y evaluación

- Revisa los criterios `CE8a`–`CE8g` en [RA8. Frameworks web](../../guia/resultados-aprendizaje/ra8.md).
- Desarrolla las prácticas guiadas del [Boletín UD7](../../ejercicios/ud07.md).
