---
hide:
  - navigation
---

# UD6. Acceso a datos: `database/sql` y Laravel for Go

| Propiedad | Valor |
| :--- | :--- |
| **Resultado de aprendizaje** | [RA6 · Acceso a almacenes de datos (10 %)](../../guia/resultados-aprendizaje/ra6.md) |
| **Criterios de evaluación** | `CE6a` – `CE6g` |
| **Proyectos de clase** | `netflix-go` (arranque SQLite) → `inmobiliaria-laravel-go` |
| **Boletín práctico** | [Boletín UD6](../../ejercicios/ud06.md) |

En esta unidad das el salto desde la persistencia en memoria de `netflix-go` hasta el acceso profesional a bases de datos relacionales y documentales en Go. El recorrido tiene tres etapas:

1. **Arranque práctico (1–2 sesiones) con `database/sql` + `modernc.org/sqlite`** sobre `netflix-go`, para interiorizar cómo funciona el acceso SQL estándar de Go (sentencias preparadas `?`, protección frente a inyección SQL, transacciones ACID y columnas binarias `BLOB`).
2. **Concurrencia segura en servidor con `context.Context` y goroutines**, indispensable antes de pasar a un framework moderno que propaga el estado de cada petición y transacción a través del contexto.
3. **Transición a Laravel for Go (`v0.4.0` beta)** en `inmobiliaria-laravel-go`, combinando drivers puros en Go, migraciones *forward-only*, modelos genéricos `model.Model`, precarga obligatoria sin *N+1*, consultas parametrizadas `db.Select[T]`, transacciones, columnas `db.JSON[T]` y comparativa con almacenes NoSQL.

!!! note "Laravel for Go v0.4 (beta)"
    En **`inmobiliaria-laravel-go`** utilizamos `go.laravel.com v0.4.0` (beta) sobre Go 1.27. Conviene tener presentes tres decisiones clave de diseño desde el primer día:

    - **Migraciones *forward-only*:** no existe método `down` ni comando de *rollback*. Cualquier cambio o reversión sobre una tabla ya desplegada se realiza añadiendo una nueva migración hacia delante.
    - **Sin *lazy loading*:** acceder a un campo de relación de un modelo nunca lanza una consulta oculta a la base de datos. Todas las relaciones se cargan de forma explícita con `.With(...)`.
    - **Drivers puros en Go (sin compilador C / CGO):** SQLite (`modernc.org/sqlite`), PostgreSQL (`pgx/v5`) y Redis (`go-redis/v9`) compilan sin dependencias nativas en C, facilitando el trabajo multiplataforma en Windows, macOS y Linux.

---

## 1. Arranque práctico: `database/sql` y SQLite en `netflix-go`

Antes de delegar la persistencia en un ORM o query builder, debes dominar la biblioteca estándar **`database/sql`**, ya que **todo** el ecosistema Go (incluido Laravel for Go) se apoya sobre ella.

### 1.1 Apertura de conexión y driver puro en Go

En `netflix-go/internal/storage/sqlite.go` registramos el driver **`modernc.org/sqlite`** mediante una importación en blanco (`_`) y abrimos la conexión con `sql.Open("sqlite", dsn)`. El `dsn` puede ser una ruta de fichero o `:memory:` para pruebas ultrarrápidas:

```go
package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"

	"netflix-go/internal/domain"
)

type RepositorioSqlite struct {
	db *sql.DB
}

func NuevoRepositorioSqlite(dsn string) (*RepositorioSqlite, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS peliculas (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			titulo TEXT NOT NULL,
			director TEXT NOT NULL,
			genero TEXT NOT NULL,
			clasificacion TEXT NOT NULL,
			anio INTEGER NOT NULL,
			duracion_min INTEGER NOT NULL,
			sinopsis TEXT NOT NULL,
			caratula BLOB
		);
	`)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &RepositorioSqlite{db: db}, nil
}
```

Puntos clave:

- `*sql.DB` **no es una única conexión**, sino un **pool concurrente** seguro para múltiples goroutines. Solo debes crearlo una vez y cerrarlo al apagar el servidor (`Close()`).
- Si falla `CREATE TABLE`, se cierra `db` antes de devolver el error para evitar fugas de recursos.
- La interfaz `RepositorioCatalogo` permite intercambiar el almacenamiento en memoria por `RepositorioSqlite` sin tocar los *handlers* HTTP.

### 1.2 Sentencias preparadas (`?`) y protección frente a SQL Injection

Concatenar entrada del usuario en una cadena SQL abre la puerta a ataques de **inyección SQL**. En Go se usan marcadores posicionales `?` (en PostgreSQL puro, `$1`, `$2`, aunque Laravel for Go traduce `?` automáticamente) para que el motor compile la sentencia y trate los valores estrictamente como datos:

```go
func (r *RepositorioSqlite) Listar(filtroGenero *domain.Genero, busqueda string) []domain.ContenidoAudiovisual {
	var genParam any
	if filtroGenero != nil {
		genParam = string(*filtroGenero)
	}
	var qParam any
	if trimmed := strings.TrimSpace(busqueda); trimmed != "" {
		qParam = "%" + strings.ToLower(trimmed) + "%"
	}

	rows, err := r.db.Query(`
		SELECT id, titulo, director, genero, clasificacion, anio, duracion_min, sinopsis
		FROM peliculas
		WHERE (? IS NULL OR genero = ?)
		  AND (? IS NULL OR LOWER(titulo) LIKE ?)
		ORDER BY id ASC
	`, genParam, genParam, qParam, qParam)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var resultado []domain.ContenidoAudiovisual
	for rows.Next() {
		var p domain.Pelicula
		var genStr, clasStr string
		if err := rows.Scan(&p.ItemID, &p.Nombre, &p.Director, &genStr, &clasStr, &p.Anio, &p.DuracionMin, &p.Sinopsis); err != nil {
			continue
		}
		if g, ok := domain.ParseGenero(genStr); ok {
			p.Gen = g
		}
		p.Clasificacion = domain.Clasificacion(clasStr)
		resultado = append(resultado, p)
	}
	return resultado
}
```

Observa dos buenas prácticas obligatorias:

- **`defer rows.Close()`**: si no cierras el cursor, la conexión queda retenida fuera del pool y el servidor termina bloqueándose bajo carga.
- **`errors.Is(err, sql.ErrNoRows)`**: en `BuscarPorID`, cuando `db.QueryRow(...).Scan(...)` no encuentra ninguna fila, devuelve `sql.ErrNoRows`, que se traduce a un error de dominio (`domain.ErrNoEncontrado`) para que la capa web responda con `404`.

Para inserciones (`INSERT`), `r.db.Exec(...)` devuelve `sql.Result` con `LastInsertId()`:

```go
res, err := r.db.Exec(`
	INSERT INTO peliculas (titulo, director, genero, clasificacion, anio, duracion_min, sinopsis)
	VALUES (?, ?, ?, ?, ?, ?, ?)
`, peli.Nombre, peli.Director, string(peli.Gen), string(peli.Clasificacion), peli.Anio, peli.DuracionMin, peli.Sinopsis)
if err != nil {
	return domain.Pelicula{}, err
}
id, err := res.LastInsertId()
```

### 1.3 Transacciones ACID y almacenamiento binario (`BLOB`)

Una transacción garantiza atomicidad (*todo o nada*). El patrón idiomático en `database/sql` abre la transacción con `db.Begin()` y programa **`defer func() { _ = tx.Rollback() }()`** justo después: si la función sale por un error antes de llegar a `tx.Commit()`, los cambios se deshacen automáticamente; si `Commit()` ya se ejecutó, `Rollback()` no tiene efecto.

Así guarda y lee `RepositorioSqlite` la carátula binaria en la columna `caratula BLOB`:

```go
// GuardarCaratula almacena bytes binarios en la columna BLOB mediante una transacción ACID.
func (r *RepositorioSqlite) GuardarCaratula(id uint64, bytes []byte) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec("UPDATE peliculas SET caratula = ? WHERE id = ?", bytes, id)
	if err != nil {
		return err
	}
	afectadas, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if afectadas == 0 {
		return fmt.Errorf("%w: id %d", domain.ErrNoEncontrado, id)
	}
	return tx.Commit()
}

func (r *RepositorioSqlite) LeerCaratula(id uint64) ([]byte, error) {
	var datos []byte
	err := r.db.QueryRow("SELECT caratula FROM peliculas WHERE id = ?", id).Scan(&datos)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: id %d", domain.ErrNoEncontrado, id)
	}
	return datos, err
}
```

### 1.4 Prueba automática anti-SQLi y verificación del `BLOB`

En `netflix-go/internal/web/server_test.go`, `TestRepositorioSqliteSentenciasPreparadasYBlob` demuestra en un único test en memoria que la cadena maliciosa `' OR '1'='1` queda neutralizada (0 filas) y que los bytes del `BLOB` se recuperan intactos:

```go
func TestRepositorioSqliteSentenciasPreparadasYBlob(t *testing.T) {
	repo, err := storage.NuevoRepositorioSqlite(":memory:")
	if err != nil {
		t.Fatalf("error abriendo SQLite en memoria: %v", err)
	}
	defer func() { _ = repo.Close() }()

	peli, err := repo.AgregarPelicula("Arrival", "Denis Villeneuve", domain.GeneroSciFi, domain.ClasificacionMas12, 2016, 116, "Contacto extraterrestre.")
	if err != nil {
		t.Fatalf("error insertando en SQLite: %v", err)
	}

	scifi := domain.GeneroSciFi
	if got := len(repo.Listar(&scifi, "")); got != 1 {
		t.Fatalf("esperada 1 película SciFi, obtenidas %d", got)
	}
	if found, err := repo.BuscarPorID(peli.ID()); err != nil || found.Titulo() != "Arrival" {
		t.Fatalf("BuscarPorID falló: %v", err)
	}

	// Intento de SQL Injection neutralizado gracias a parámetros preparados `?`
	if sqli := repo.Listar(nil, "' OR '1'='1"); len(sqli) != 0 {
		t.Fatalf("SQLi debería devolver 0 filas, devolvió %d", len(sqli))
	}

	// Almacenamiento y lectura de BLOB dentro de transacción
	png := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A}
	if err := repo.GuardarCaratula(peli.ID(), png); err != nil {
		t.Fatalf("error guardando BLOB: %v", err)
	}
	leido, err := repo.LeerCaratula(peli.ID())
	if err != nil || !bytes.Equal(leido, png) {
		t.Fatalf("BLOB recuperado no coincide: %v, err=%v", leido, err)
	}
}
```

---

## 2. `context.Context` y goroutines en servidores Go

En Go cada petición HTTP entra en su propia **goroutine** gestionada por `net/http`. Como consecuencia, el trabajo de base de datos, caché o llamadas externas necesita un mecanismo uniforme para propagar cancelaciones, *timeouts*, trazas y transacciones sin recurrir a variables globales. Ese mecanismo es **`context.Context`**.

<iframe class="anatomy-embed" src="../../assets/ud06/goroutines-context-go.html" title="Goroutines, context.Context y concurrencia en Go" loading="lazy"></iframe>

Reglas esenciales antes de usar Laravel for Go:

1. **Pasa siempre `r` (o el `ctx` recibido):** en Laravel for Go, `*web.Request` implementa `context.Context`. Si una función crea un `context.Background()` nuevo en mitad de un handler, pierde la aplicación, la transacción activa, el `request_id` de los logs y el *span* de OpenTelemetry.
2. **Cancelación cooperativa:** cuando el cliente cierra la pestaña o vence un *timeout*, Go cancela `ctx.Done()`. Las consultas SQL y llamadas HTTP que reciben ese `ctx` abortan de inmediato para liberar conexiones.
3. **No compartas una transacción con goroutines sueltas:** si lanzas una goroutine que intenta consultar usando el `ctx` de un `db.Transaction` que ya terminó, obtendrás `db.ErrTransactionEnded`. Si realmente necesitas ejecutar trabajo asíncrono independiente de la transacción, usa `db.Outside(ctx)` (o mejor aún, despacha un *job* en cola, que espera automáticamente al `COMMIT`).
4. **Cuidado con SQLite en escrituras concurrentes:** SQLite permite un único escritor simultáneo. En producción con múltiples peticiones concurrentes de escritura se usa PostgreSQL (o MariaDB/MySQL).

---

## 3. Laravel for Go (`v0.4.0` beta) en `inmobiliaria-laravel-go`

Al dar el salto al proyecto **`inmobiliaria-laravel-go`**, conservas el tipado estático y la seguridad de Go, pero recuperas la productividad de un framework integral: configuración centralizada, migraciones, modelos genéricos, query builder, validación, colas y tests integrados.

### 3.1 Drivers puros en Go y configuración

En `inmobiliaria-laravel-go/go.mod` verás que la aplicación declara `go 1.27` y una única dependencia directa (`require go.laravel.com v0.4.0`), arrastrando drivers puros en Go como `github.com/jackc/pgx/v5`, `modernc.org/sqlite` y `github.com/redis/go-redis/v9`:

```go
module app

go 1.27

require go.laravel.com v0.4.0
```

Los drivers se compilan de forma selectiva listándolos en `bootstrap/app.go`:

```go
Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
Migrations: migrations.All,
Schema:     schema.Dumps,
Seeders:    seeders.All,
```

| Paquete | Driver | Motor compatible | Esquema `DATABASE_URL` |
| :--- | :--- | :--- | :--- |
| `go.laravel.com/db/postgres` | `postgres.Driver` | PostgreSQL | `postgres://usuario:clave@127.0.0.1/inmobiliaria` |
| `go.laravel.com/db/mysql` | `mysql.Driver` | MySQL y MariaDB | `mysql://...` o `mariadb://...` |
| `go.laravel.com/db/sqlite` | `sqlite.Driver` | SQLite (sin CGO) | `sqlite:storage/database.sqlite` o `sqlite::memory:` |

En desarrollo local basta SQLite (`DATABASE_URL=sqlite:storage/database.sqlite`), y Laravel activa automáticamente las restricciones de claves foráneas (`PRAGMA foreign_keys = ON`). En producción basta cambiar `DATABASE_URL` a PostgreSQL sin reescribir consultas del query builder.

### 3.2 Migraciones *forward-only* y *schema builder*

<iframe class="anatomy-embed" src="../../assets/ud06/laravel-go-modelos-migraciones.html" title="Migraciones forward-only y modelos genéricos en Laravel for Go" loading="lazy"></iframe>

Las migraciones viven en `database/migrations/` y se **compilan dentro del binario** final. Deben registrarse en `database/migrations/migrations.go`:

```go
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000004_create_inmobiliaria_tables", Run: createInmobiliariaTables},
}
```

El esquema de `inmobiliaria-laravel-go` (`0001_01_01_000004_create_inmobiliaria_tables.go`) muestra cómo `schema.Alter` y `schema.Create` generan DDL portable con claves foráneas, restricciones `Unique()` e índices compuestos:

```go
package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInmobiliariaTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("role").Default("agente")
		table.String("api_token").Length(64).Nullable().Unique()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "provincias", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Unique()
		table.String("codigo_ine").Length(2).Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "ciudades", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("provincia_id").References("provincias").CascadeOnDelete()
		table.String("nombre")
		table.String("codigo_postal").Length(5)
		table.Timestamps()

		table.Index("provincia_id", "nombre")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "inmuebles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("ciudad_id").References("ciudades").CascadeOnDelete()
		table.String("referencia_catastral").Length(20).Unique()
		table.String("titulo")
		table.Text("descripcion").Nullable()
		table.String("tipo").Default("piso")
		table.String("operacion").Default("venta")
		table.BigInteger("precio")
		table.Integer("metros_cuadrados")
		table.Integer("habitaciones").Default(2)
		table.Boolean("disponible").Default(true)
		table.Timestamps()

		table.Index("ciudad_id", "operacion", "precio")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "perfiles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("inmueble_id").Unique().References("inmuebles").CascadeOnDelete()
		table.String("certificado_energetico").Length(2).Default("C")
		table.String("orientacion").Default("sur")
		table.Boolean("garaje").Default(false)
		table.Boolean("ascensor").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "ofertas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("inmueble_id").References("inmuebles").CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("importe")
		table.String("estado").Default("pendiente")
		table.Text("comentario").Nullable()
		table.Timestamps()

		table.Index("inmueble_id", "estado")
	})
}
```

Comandos habituales de migración:

```shell
laravel make:migration add_nota_interna_to_inmuebles_table
laravel migrate
laravel migrate:status
laravel migrate:fresh --seed
```

!!! warning "Inmutabilidad en producción"
    Una vez que una migración ha corrido en un entorno compartido o producción, **no la edites ni la renombres**. Si necesitas eliminar una columna añadida por error, crea una nueva migración que invoque `table.DropColumn(...)`.

### 3.3 Modelos genéricos `model.Model` y consultas tipadas

Un modelo incrusta `model.Model`, declara sus etiquetas `json` y `db` (por ejemplo, `db:",default"` para campos que rellena la BD y `json:"-"` para secretos) y sobrescribe `TableName()` cuando el plural español no coincide con la regla inglesa:

```go
type Inmueble struct {
	model.Model

	ID                  int64     `json:"id"`
	UserID              int64     `json:"user_id"`
	CiudadID            int64     `json:"ciudad_id"`
	ReferenciaCatastral string    `json:"referencia_catastral"`
	Titulo              string    `json:"titulo"`
	Descripcion         *string   `json:"descripcion"`
	Tipo                string    `json:"tipo" db:",default"`
	Operacion           string    `json:"operacion" db:",default"`
	Precio              int64     `json:"precio"`
	MetrosCuadrados     int       `json:"metros_cuadrados"`
	Habitaciones        int       `json:"habitaciones" db:",default"`
	Disponible          bool      `json:"disponible" db:",default"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Ciudad  *Ciudad  `json:"ciudad,omitzero" model:"belongs_to"`
	Perfil  *Perfil  `json:"perfil,omitzero" model:"has_one"`
	Ofertas []Oferta `json:"ofertas,omitzero" model:"has_many"`
}

func (Inmueble) TableName() string { return "inmuebles" }
```

Los campos que admiten `NULL` en SQL (`descripcion`, `email_verified_at`, `api_token`) deben declararse como **punteros** (`*string`, `*time.Time`). Si la columna devuelve `NULL` sobre un tipo valor, Laravel for Go devuelve un error explícito al escanear la fila.

#### Eager loading obligatorio con `.With(...)` (adiós al problema *N+1*)

En `handlers/inmuebles/inmuebles.go`, el listado construye la consulta con genéricos (`model.Query[models.Inmueble]()`) y precarga explícitamente ciudad y perfil energético:

```go
q := model.Query[models.Inmueble]().
	WhereEq("disponible", true).
	With("ciudad", "perfil").
	OrderBy("precio")

if filtro.Operacion != "" {
	q = q.WhereEq("operacion", filtro.Operacion)
}
if filtro.PrecioMax > 0 {
	q = q.WhereLe("precio", filtro.PrecioMax)
}
if filtro.Q != "" {
	q = q.WhereContains("titulo", filtro.Q)
}

lista, err := q.Get(r)
```

- Si olvidas `.With("ciudad", "perfil")`, los campos `Ciudad` y `Perfil` permanecen en `nil` (no hay *lazy loading* silencioso).
- Si escribes mal el nombre de una relación (p. ej. `.With("cuidad")`), el framework entra en pánico inmediatamente listando las relaciones válidas del modelo.
- Para operaciones CRUD directas existen `model.Find[T](ctx, id)`, `model.Create(ctx, &m)`, `model.Save(ctx, &m)` y `model.Delete(ctx, &m)`.

### 3.4 SQL parametrizado con `db.Select[T]` y gestión de errores

Cuando una consulta compleja (agregaciones, *CTEs*, funciones ventana) se expresa mejor en SQL directo, `go.laravel.com/db` ofrece `db.Select[T]`, `db.SelectOne[T]` y `db.Exec`, siempre con marcadores `?` parametrizados y mapeo automático por nombre en `snake_case` o etiqueta `db:"..."`:

```go
type ResumenCiudad struct {
	Ciudad string `json:"ciudad" db:"ciudad"`
	Total  int64  `json:"total" db:"total"`
}

resumen, err := db.Select[ResumenCiudad](r, `
	SELECT c.nombre AS ciudad, COUNT(i.id) AS total
	FROM inmuebles i
	INNER JOIN ciudades c ON c.id = i.ciudad_id
	WHERE i.disponible = true AND i.precio <= ?
	GROUP BY c.id, c.nombre
	ORDER BY total DESC
`, 300000)
```

Para distinguir errores de integridad de forma portable entre PostgreSQL, MySQL, MariaDB y SQLite:

- `db.IsUniqueViolation(err)` detecta duplicados en índices `UNIQUE` (por ejemplo, una referencia catastral repetida).
- `db.FailureOf(err)` clasifica el fallo en constantes tipadas: `db.UniqueViolation`, `db.ForeignKeyViolation`, `db.CheckViolation`, `db.Deadlock`, `db.LockTimeout`, `db.LostConnection` o `db.InvalidValue`.

### 3.5 Transacciones con `db.Transaction`

En lugar de gestionar manualmente `Begin`/`Commit`/`Rollback`, `db.Transaction` ejecuta un cierre con un `ctx` transaccional: si devuelve `nil`, confirma (`COMMIT`); si devuelve error o entra en pánico, deshace (`ROLLBACK`). Si necesitas devolver un valor tipado usa `db.TransactionValue`:

```go
err := db.Transaction(r, func(ctx context.Context) error {
	if err := model.Create(ctx, &inmueble); err != nil {
		return err
	}
	perfil.InmuebleID = inmueble.ID
	return model.Create(ctx, &perfil)
})
```

Características adicionales de `db.Transaction`:

- Las llamadas anidadas con un `ctx` que ya está en transacción crean automáticamente un **savepoint**.
- `db.TransactionWithAttempts(ctx, 3, fn)` reintenta ante *deadlocks* o *lock wait timeouts*.
- `db.AfterCommit(ctx, fn)` y `queue.Dispatch(ctx, job)` retrasan los efectos secundarios (envío de correo, publicación en colas) hasta que la transacción más externa haya confirmado.

### 3.6 Columnas JSON tipadas (`db.JSON[T]`)

Para metadatos estructurados cuya forma varía sin justificar tablas extra (por ejemplo, preferencias de alertas o extras de un inmueble), Laravel for Go incluye el wrapper genérico **`db.JSON[T]`** (el valor interno se lee y escribe en el campo `.V`, y al serializar a JSON HTTP se aplana automáticamente):

```go
import "go.laravel.com/db"

type Preferencias struct {
	Tema          string `json:"theme"`
	Notificaciones bool  `json:"notifications"`
}

type PerfilAgente struct {
	ID           int64                 `json:"id"`
	Etiquetas    db.JSON[[]string]     `json:"etiquetas"`
	Preferencias *db.JSON[Preferencias] `json:"preferencias"`
}

prefs := db.NewJSON(Preferencias{Tema: "dark", Notificaciones: true})
_, err := db.Exec(ctx, "update usuarios set preferencias = ? where id = ?", prefs, 42)
```

Para tipos propios que no sean JSON (como un color hexadecimal o un código catastral), basta implementar las interfaces estándar de Go **`driver.Valuer`** (`Value()`) y **`sql.Scanner`** (`Scan(src any)`), aceptando tanto `string` como `[]byte` en `Scan`.

---

## 4. SQL vs NoSQL: comparativa y persistencia políglota

Una aplicación empresarial rara vez se apoya en un único almacén para todo. El criterio profesional consiste en elegir el motor según el patrón de lectura/escritura y la necesidad de integridad transaccional:

| Motor | Modelo | Transacciones ACID | Fortaleza principal | Uso típico en nuestro stack |
| :--- | :--- | :--- | :--- | :--- |
| **SQLite** (`modernc.org/sqlite`) | Relacional embebido | Sí (1 escritor) | Cero configuración, fichero único, sin CGO | Desarrollo local, tests en memoria y apps ligeras |
| **PostgreSQL** (`pgx/v5`) | Relacional + `JSONB` | Sí (MVCC completo) | Concurrencia alta, índices avanzados, CTE/BI | Base de datos principal OLTP y analítica ligera |
| **MySQL / MariaDB** | Relacional cliente-servidor | Sí (InnoDB) | Gran difusión en hostings y sistemas heredados | Compatibilidad empresarial e interoperabilidad |
| **MongoDB** | Documental (BSON) | Parcial / multidocumento | Esquema flexible, documentos anidados heterogéneos | Auditoría de eventos, catálogos con atributos cambiantes |
| **Redis / Valkey** (`go-redis/v9`) | Clave-valor en memoria | No relacional | Latencia submilisegundo, TTL nativo, estructuras rápidas | Caché, *rate limiting*, sesiones distribuidas, colas y *locks* |

Regla práctica de diseño: **usa PostgreSQL para los datos con invariantes e integridad referencial** (usuarios, inmuebles, ofertas, facturas) y añade **Redis** (o MongoDB cuando los documentos son realmente dispares) para acelerar lecturas efímeras, coordinar *locks* o absorber eventos de alto volumen.

---

## Práctica y evaluación

- Repasa los criterios `CE6a`–`CE6g` y la rúbrica en [RA6. Acceso a almacenes de datos](../../guia/resultados-aprendizaje/ra6.md).
- Completa el **Reto 0** (`netflix-go` + `RepositorioSqlite`) y los retos en `inmobiliaria-laravel-go` del [Boletín UD6](../../ejercicios/ud06.md).
