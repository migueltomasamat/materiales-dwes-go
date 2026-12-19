# Dudas y análisis docente — `materiales-dwes-go` (`v0.1.0-alpha.1`)

> **Documento interno docente (NO publicado en `docs/`).** Resume las decisiones pedagógicas y los puntos específicos de impartir **DWES (2.º DAW)** con **Go 1.27** y **Laravel for Go `v0.4.0` (beta)**, comparándolo con la edición PHP 8.6 + Laravel 13 y la edición piloto en Rust 1.100.

## Ventajas clave de Go frente a Rust para alumnado de nivel medio-bajo en 2.º DAW

| Factor de aula | Rust + Laravel Rust | Go + Laravel Go | Impacto práctico en 2.º DAW |
| :--- | :--- | :--- | :--- |
| **Curva inicial** | *Borrow checker*, *move*, `&T`/`&mut T`, *lifetimes* | **Recolector de basura (GC)** + sintaxis minimalista (~25 palabras clave) | Cero bloqueos de compilación por gestión de memoria en UD2–UD4. |
| **Velocidad de compilación y disco** | `target/` de 2–4 GB; 1.ª compilación de minutos | **Compilación en <1–2 s**, sin carpeta `target/` gigante | Ideal en PCs modestos de instituto y exámenes de 1–2 sesiones. |
| **Requisitos nativos en Windows** | `aws-lc-sys` requiere **`cmake` + compilador C** | **100 % Go puro** (incluido `sqlite.Driver` y `modernc.org/sqlite`, **sin CGO ni `cmake`**) | Cero fricción instalando en Windows/macOS/Linux. |
| **Servidor sin framework (UD2–UD5)** | Parser HTTP manual sobre `TcpListener` + `minijinja` | **`net/http` + `html/template` integrados en la biblioteca estándar** | Routing por método (`"POST /login"`), cookies, formularios y auto-escape XSS de serie sin crates externos. |
| **Concurrencia** | Dos mundos (síncrono en UD2–UD5 → `async/await` + Tokio en UD6) | **Un único modelo síncrono sobre *goroutines*** desde UD2 hasta UD9 | Desaparece el problema de «colorear funciones» (`async fn`/`.await`) y `Send`/`Pin`. |

---

## Puntos específicos de Go para revisar con el docente

### 1. POO sin herencia de clases (`struct embedding` + interfaces implícitas · UD4 / RA5)
- **Situación:** al igual que Rust, Go no tiene `class` ni `extends`.
- **Solución adoptada en `netflix-go` (`internal/domain/catalogo.go`):**
  - **Encapsulación:** visibilidad por paquete (`Mayúscula` exportado, `minúscula` privado) y carpeta `internal/`.
  - **Reutilización sin herencia:** **composición mediante *struct embedding*** (`MetadatosContenido` embebido dentro de `Pelicula` y `Serie`).
  - **Polimorfismo:** **interfaces implícitas** (`ContenidoAudiovisual`, `RepositorioCatalogo`): cualquier tipo que implemente los métodos satisface la interfaz sin escribir `implements`.
  - **Duda a vigilar en clase:** el alumnado que viene de Java a veces confunde el *struct embedding* con la herencia real (en Go los métodos del struct embebido no ven campos del struct exterior — no hay *override* dinámico como `this` en Java; el polimorfismo real viene siempre de las **interfaces**).

### 2. Manejo explícito de errores (`if err != nil`) y punteros `nil` (UD2–UD4)
- **Situación:** Go no tiene `try/catch` ni `Option<T>`. Los fallos se devuelven como último valor (`(Pelicula, error)`), y los punteros `*T` o mapas no inicializados pueden ser `nil` (*nil pointer dereference panic*).
- **Solución adoptada:** prohibir descartar errores con `_` en rutas HTTP desde UD3, usar errores centinela (`errors.New` + `fmt.Errorf("%w")` + `errors.Is`) y enseñar los *zero values* útiles de Go (`make(map[...])` antes de escribir).

### 3. Concurrencia con *goroutines*, `sync.RWMutex` y `context.Context` (UD5–UD6)
- **Situación:** en `net/http`, cada petición HTTP ya se ejecuta en su propia *goroutine*, así que un `map` compartido sin `sync.RWMutex` produce un *fatal crash* en tiempo de ejecución. Además, Laravel for Go pasa `ctx context.Context` (o `r *web.Request`) como primer parámetro en prácticamente todas las llamadas (`model.Create(r, &inmueble)`, `db.Select[T](r, ...)`).
- **Solución adoptada:** en UD5 (`netflix-go`) trabajamos `sync.RWMutex` + el detector de carreras integrado **`go test -race ./...`**, y al abrir UD6 dedicamos un bloque visual breve (`goroutines-context-go.html`) a explicar **`context.Context`** (cancelación, timeouts y alcance de transacciones en Laravel for Go).

### 4. UD6: 1–2 sesiones de `database/sql` antes de Laravel for Go
- **Solución adoptada (coherente con el criterio acordado en Rust):**
  - **Arranque (1–2 sesiones):** `proyectos-go/netflix-go/internal/storage/sqlite.go` implementa `RepositorioCatalogo` con la biblioteca estándar **`database/sql`** + `modernc.org/sqlite` (SQLite puro Go, cero CGO): sentencias preparadas `?`, prueba de SQLi `' OR '1'='1`, transacción `db.Begin()` y columna `BLOB`.
  - **Resto de UD6:** salto a **`inmobiliaria-laravel-go`** (**Laravel for Go `v0.4.0`**) con `sqlite.Driver` / `postgres.Driver`, migraciones *forward-only*, `model.Query[T]()` y columnas JSON (sin montar MongoDB en UD6).

### 5. Registro explícito y estado beta de Laravel for Go (`v0.4.0`)
- **Particularidades reales frente a Laravel PHP 13 (verificadas en `go.laravel.com v0.4.0`):**
  1. **Sin autodescubrimiento mágico:** cada migración debe añadirse a `migrations.All`, cada job a `jobs.All`, cada workflow a `workflows.All` y cada listener a `listeners.All` (si se olvida, no falla al compilar pero no se ejecuta; usar `laravel make:...` lo registra automáticamente).
  2. **Migraciones *forward-only* y sin *lazy loading*:** igual que en Laravel Rust, no hay `down()`/`rollback` y las relaciones se cargan siempre explícitamente con `.With("ciudad", "perfil")`.
  3. **Validación tipada con tags `json`:** tanto `r.Validate[T]()` como `r.Query[T]()` leen los nombres de campo mediante tags **`json:"..."`** (no `query:"..."`).
  4. **Go 1.27:** `go.laravel.com v0.4.0` aprovecha **métodos genéricos** de Go 1.27 (como `run.Step[T](...)` en workflows).
  5. **Congelación anual:** actualizar `go.laravel.com` a la estable vigente antes de iniciar el curso (p. ej. 2027/28) y congelar `go.mod`/`go.sum` durante todo el año académico.

### 6. Entorno de aula y exámenes
- **Ventaja:** Go permite `go mod vendor` para entregar esqueletos de examen 100 % *offline* con compilación en menos de 1 segundo y paquetes independientes (`go test -run TestEj1 ./...`).
- **Política progresiva:** `gofmt` en UD2–UD4; `go vet ./...` + `go test -race ./...` obligatorios desde UD5 y UD7–UD9.
