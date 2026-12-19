# Dudas y análisis docente — `materiales-dwes-go` (`v0.1.0-alpha.2`)

> **Documento interno docente (NO publicado en `docs/`).** Registra las **6 decisiones pedagógicas cerradas** con el docente para impartir **DWES (2.º DAW)** con **Go 1.27** y **Laravel for Go `v0.4.0` (beta)**, comparándolo con la edición PHP 8.6 + Laravel 13 y la edición piloto en Rust 1.100.

## Resumen de decisiones cerradas (19 de diciembre de 2026)

| # | Tema | Decisión cerrada | Estado |
| :-: | :--- | :--- | :---: |
| **1** | POO sin herencia (`UD4 / RA5`) | **Opción A:** mantener *struct embedding* (`MetadatosContenido`) + interfaces implícitas (`ContenidoAudiovisual`, `RepositorioCatalogo`), dejando claro que es composición y no `extends`. | Aplicado |
| **2** | Errores explícitos y `nil` (`UD2–UD4`) | **2.1 Opción A:** prohibir descartar errores con `_` desde UD3 y mantener `netflix-go` 100 % limpio (`server.go` valida `genero`, `anio` y `duracion` con `422` + `TestCrearPeliculaRechazaEnterosYGeneroInvalidos`). **2.2 Opción 1:** errores centinela (`errors.New` + `fmt.Errorf("%w")` + `errors.Is`). | Aplicado |
| **3** | Concurrencia (`UD5–UD6`) | **Opción A:** `sync.RWMutex` + `go test -race ./...` en UD5 y bloque breve de `context.Context` en UD6 (`goroutines-context-go.html`), sin canales avanzados (`chan`/`select`). | Aplicado |
| **4** | Persistencia inicial y NoSQL (`UD6`) | **Opción A:** 1–2 sesiones de `database/sql` puro + `modernc.org/sqlite` (sin CGO) en `netflix-go` (`?`, anti-SQLi, transacción ACID, `BLOB`), salto a `inmobiliaria-laravel-go` y NoSQL como comparativa conceptual + columnas JSON (`db.JSON[T]`). | Aplicado |
| **5** | Laravel for Go `v0.4.0` y UD7 | **5.1 Opción A:** Inertia v3 + React como protagonista en UD7 (con mención a `web.View`). **5.2 Opción 1:** apuesta directa por Laravel for Go sin framework plan B, actualizando a la estable antes del curso y congelando `go.mod`/`go.sum`. | Aplicado |
| **6** | Entorno de aula, exámenes e IDE | Exámenes *offline* con `go mod vendor` + paquetes independientes; política progresiva (`gofmt` + `if err != nil` en UD2–UD4; `go vet` + `-race` en UD5/UD7–UD9); **JetBrains GoLand** como IDE principal de aula para mostrar alternativa a VS Code (manteniendo VS Code como opción ligera). | Aplicado |

---

## Ventajas clave de Go frente a Rust para alumnado de nivel medio-bajo en 2.º DAW

| Factor de aula | Rust + Laravel Rust | Go + Laravel Go | Impacto práctico en 2.º DAW |
| :--- | :--- | :--- | :--- |
| **Curva inicial** | *Borrow checker*, *move*, `&T`/`&mut T`, *lifetimes* | **Recolector de basura (GC)** + sintaxis minimalista (~25 palabras clave) | Cero bloqueos de compilación por gestión de memoria en UD2–UD4. |
| **Velocidad de compilación y disco** | `target/` de 2–4 GB; 1.ª compilación de minutos | **Compilación en <1–2 s**, sin carpeta `target/` gigante | Ideal en PCs modestos de instituto y exámenes de 1–2 sesiones. |
| **Requisitos nativos en Windows** | `aws-lc-sys` requiere **`cmake` + compilador C** | **100 % Go puro** (incluido `sqlite.Driver` y `modernc.org/sqlite`, **sin CGO ni `cmake`**) | Cero fricción instalando en Windows/macOS/Linux. |
| **Servidor sin framework (UD2–UD5)** | Parser HTTP manual sobre `TcpListener` + `minijinja` | **`net/http` + `html/template` integrados en la biblioteca estándar** | Routing por método (`"POST /login"`), cookies, formularios y auto-escape XSS de serie sin librerías externas. |
| **Concurrencia** | Dos mundos (síncrono en UD2–UD5 → `async/await` + Tokio en UD6) | **Un único modelo síncrono sobre *goroutines*** desde UD2 hasta UD9 | Desaparece el problema de «colorear funciones» (`async fn`/`.await`) y `Send`/`Pin`. |

---

## Detalle técnico de los 6 acuerdos

### 1. POO sin herencia de clases (`struct embedding` + interfaces implícitas · UD4 / RA5) — *Opción A*
- `netflix-go` (`internal/domain/catalogo.go`) usa visibilidad por mayúscula + `internal/`, **composición por *struct embedding*** (`MetadatosContenido` dentro de `Pelicula` y `Serie`, coherente con `model.Model` en Laravel for Go) e **interfaces implícitas** (`ContenidoAudiovisual`, `RepositorioCatalogo`).
- Recordar en clase que el *embedding* es delegación sintáctica y no herencia dinámica (`extends`).

### 2. Manejo explícito de errores (`if err != nil`) y punteros `nil` (UD2–UD4) — *2.1 Opción A · 2.2 Opción 1*
- Prohibido descartar errores con `_` en rutas HTTP desde UD3. `proyectos-go/netflix-go/internal/web/server.go` valida explícitamente `genero`, `anio` y `duracion` devolviendo `422 Unprocessable Entity`, verificado por `TestCrearPeliculaRechazaEnterosYGeneroInvalidos`.
- Errores de dominio modelados con **errores centinela** (`errors.New` + `fmt.Errorf("%w")` + `errors.Is`).

### 3. Concurrencia con *goroutines*, `sync.RWMutex` y `context.Context` (UD5–UD6) — *Opción A*
- UD2–UD4 secuencial; UD5 incorpora `sync.RWMutex` + `go test -race ./...`; UD6 abre con el bloque visual `goroutines-context-go.html` sobre `context.Context`. Sin canales `chan`/`select`.

### 4. UD6: 1–2 sesiones de `database/sql` antes de Laravel for Go — *Opción A*
- Arranque práctico con `database/sql` estándar + `modernc.org/sqlite` (100 % Go puro) en `netflix-go/internal/storage/sqlite.go`.
- Salto inmediato a `inmobiliaria-laravel-go` (`go.laravel.com v0.4.0`) y NoSQL tratado como comparativa conceptual + columnas JSON (`db.JSON[T]`).

### 5. Particularidades y gestión beta de Laravel for Go (`v0.4.0`) — *5.1 Opción A · 5.2 Opción 1*
- Registro explícito en `migrations.All`, `jobs.All`, `workflows.All` y `listeners.All` (preferir `laravel make:...`).
- Migraciones *forward-only*, `.With(...)` sin *lazy loading*, etiquetas `json:"..."` en `r.Validate[T]()` y `r.Query[T]()`, y métodos genéricos de Go 1.27 (`run.Step`).
- Protagonismo de **Inertia v3 + React** en UD7 y apuesta directa por Laravel for Go congelando `go.mod`/`go.sum` por curso académico.

### 6. Entorno de aula, exámenes e IDE — *Cerrado con GoLand como IDE principal*
- Exámenes *offline* mediante `go mod vendor` (`go test -mod=vendor ./...`) y paquetes independientes.
- Política progresiva: `gofmt` + `if err != nil` (UD2–UD4) y `go vet ./...` + `go test -race ./...` (UD5 y UD7–UD9).
- **JetBrains GoLand** (licencia educativa gratuita) establecido como **IDE principal de aula** para que el alumnado domine una alternativa profesional a VS Code (manteniendo VS Code + `golang.go` como alternativa ligera).
