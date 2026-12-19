---
hide:
  - navigation
---

# UD4. Structs, composición, interfaces implícitas y MVC

- **Resultado de aprendizaje asociado:** [RA5. Desarrolla aplicaciones web identificando y aplicando mecanismos para separar el código de presentación de la lógica de negocio](../../guia/resultados-aprendizaje/ra5.md) *(10 % del módulo)*
- **Temas clave:** `structs` · `composicion` · `embedding` · `interfaces-implicitas` · `errores-centinela` · `paquetes-internal` · `mvc`
- **Práctica relacionada:** [Boletín de ejercicios UD4](../../ejercicios/ud04.md)

!!! info "POO idiomática en Go: composición sobre herencia"
    Go no tiene `class`, `extends`, `implements` ni excepciones `try/catch`, pero ofrece **encapsulación, polimorfismo y desacoplamiento** de primer nivel mediante **`struct` + métodos**, **composición (*struct embedding*)**, **interfaces implícitas** y **errores como valores**.

---

## Mapa de transición: Java (1.º DAW) → Go 1.27

Si vienes de Java, esta tabla resume cómo se traduce cada concepto orientado a objetos en `netflix-go`:

| Concepto en Java | Equivalente idiomático en Go 1.27 | Ejemplo real en `netflix-go` |
| :--- | :--- | :--- |
| `class Pelicula { ... }` | `type Pelicula struct { ... }` + métodos con receptor | `domain.Pelicula` |
| `public` / `private` | Mayúscula inicial (`Titulo`) / minúscula (`almacen`) | `web.CookieSesion` vs. `vistaDatos` |
| Constructor `new Pelicula(...)` | Función fábrica `NuevaPelicula(...) (Pelicula, error)` | `domain.NuevaPelicula` |
| Herencia `class Pelicula extends Metadatos` | **Composición por *struct embedding*** | `MetadatosContenido` embebido en `Pelicula` y `Serie` |
| `class Pelicula implements Contenido` | **Interfaz implícita** (basta tener los métodos) | `domain.ContenidoAudiovisual` y `storage.RepositorioCatalogo` |
| `try { ... } catch (NotFoundException e)` | **Errores centinela** `errors.New`, `fmt.Errorf("%w")` y `errors.Is` | `domain.ErrNoEncontrado`, `domain.ErrValidacion` |
| Paquetes con visibilidad de módulo | Convención de carpeta **`internal/`** (enforced por el compilador) | `internal/domain`, `internal/storage`, `internal/web` |
| `this.campo` | Receptor corto explícito (`p.Director`, `a.mu`) | `func (p Pelicula) Resumen() string` |

<iframe class="anatomy-embed" src="../../assets/ud04/interfaces-composicion-go.html" title="Visualizador interactivo: Composición por embedding e interfaces implícitas en Go" loading="lazy"></iframe>

---

## Structs, métodos y receptores (valor vs. puntero)

Un `struct` agrupa campos tipados. Para dotarlo de comportamiento se declaran funciones con un **receptor** delante del nombre:

- **Receptor por valor** (`func (p Pelicula) Resumen() string`): recibe una copia; ideal para tipos pequeños o métodos de **solo lectura**.
- **Receptor por puntero** (`func (a *AlmacenMemoria) AgregarPelicula(...)`): evita copiar *structs* grandes (y es **obligatorio** cuando el método modifica campos o contiene un `sync.RWMutex`).

### Constructores con validación de invariantes

Go no tiene constructores especiales. La convención es escribir una función `Nueva...` o `Nuevo...` que garantice que ningún objeto nace en estado inválido (`internal/domain/catalogo.go`):

```go
func NuevaPelicula(
	id uint64,
	titulo, director string,
	genero Genero,
	clasificacion Clasificacion,
	anio, duracionMin int,
	sinopsis string,
) (Pelicula, error) {
	titulo = strings.TrimSpace(titulo)
	director = strings.TrimSpace(director)
	if titulo == "" {
		return Pelicula{}, fmt.Errorf("%w: el título es obligatorio", ErrValidacion)
	}
	if director == "" {
		return Pelicula{}, fmt.Errorf("%w: el director es obligatorio", ErrValidacion)
	}
	if anio < 1895 || anio > 2100 {
		return Pelicula{}, fmt.Errorf("%w: el año %d fuera de rango", ErrValidacion, anio)
	}
	if duracionMin <= 0 {
		return Pelicula{}, fmt.Errorf("%w: la duración debe ser mayor que cero", ErrValidacion)
	}

	return Pelicula{
		MetadatosContenido: MetadatosContenido{
			ItemID:        id,
			Nombre:        titulo,
			Gen:           genero,
			Clasificacion: clasificacion,
			Anio:          anio,
			Sinopsis:      strings.TrimSpace(sinopsis),
		},
		Director:    director,
		DuracionMin: duracionMin,
	}, nil
}
```

---

## Composición mediante *struct embedding*

En lugar de jerarquías rígidas de herencia (`extends`), Go promueve los campos y métodos de un `struct` embebido sin nombre de campo:

```go
// MetadatosContenido se embebe por composición en Pelicula y Serie.
type MetadatosContenido struct {
	ItemID        uint64        `json:"id"`
	Nombre        string        `json:"titulo"`
	Gen           Genero        `json:"genero"`
	Clasificacion Clasificacion `json:"clasificacion"`
	Anio          int           `json:"anio"`
	Sinopsis      string        `json:"sinopsis"`
}

func (m MetadatosContenido) ID() uint64     { return m.ItemID }
func (m MetadatosContenido) Titulo() string { return m.Nombre }
func (m MetadatosContenido) Genero() Genero { return m.Gen }

type Pelicula struct {
	MetadatosContenido // campo embebido (promociona campos y métodos)
	Director           string `json:"director"`
	DuracionMin        int    `json:"duracion_min"`
}

type Serie struct {
	MetadatosContenido
	Temporadas       int `json:"temporadas"`
	EpisodiosTotales int `json:"episodios_totales"`
	DuracionMediaEp  int `json:"duracion_media_ep"`
}
```

Gracias al *embedding*, tanto `Pelicula` como `Serie` **disponen automáticamente** de `ID()`, `Titulo()`, `Genero()`, `Anio`, `Sinopsis`… sin duplicar una sola línea ni acoplarse a una superclase rígida.

!!! note "Composición ≠ herencia"
    Un `Pelicula` **no es** un subtipo de `MetadatosContenido` (no puedes pasar `Pelicula` a una función que espera `MetadatosContenido`). Para tratar `Pelicula` y `Serie` de manera uniforme se utilizan **interfaces**.

---

## Interfaces implícitas y polimorfismo

En Go **no existe `implements`**. Cualquier tipo que defina todos los métodos de una interfaz la satisface **automáticamente**.

### Polimorfismo en el dominio: `ContenidoAudiovisual`

```go
type ContenidoAudiovisual interface {
	ID() uint64
	Titulo() string
	Genero() Genero
	TipoEtiqueta() string
	DuracionTotalMinutos() int
	Resumen() string
}
```

`Pelicula` y `Serie` heredan `ID()`, `Titulo()` y `Genero()` del `MetadatosContenido` embebido, y cada una define sus tres métodos propios:

```go
// En Pelicula:
func (p Pelicula) TipoEtiqueta() string      { return "Película" }
func (p Pelicula) DuracionTotalMinutos() int { return p.DuracionMin }
func (p Pelicula) Resumen() string {
	return fmt.Sprintf("[%s] %s (%d) · %s · %d min · Dir. %s",
		p.TipoEtiqueta(), p.Nombre, p.Anio, p.Gen, p.DuracionMin, p.Director)
}

// En Serie:
func (s Serie) TipoEtiqueta() string      { return "Serie" }
func (s Serie) DuracionTotalMinutos() int { return s.EpisodiosTotales * s.DuracionMediaEp }
func (s Serie) Resumen() string {
	return fmt.Sprintf("[%s] %s (%d) · %s · %d temp. (%d min totales)",
		s.TipoEtiqueta(), s.Nombre, s.Anio, s.Gen, s.Temporadas, s.DuracionTotalMinutos())
}
```

Por eso `AlmacenMemoria` puede guardar películas y series en un único *slice* heterogéneo `[]domain.ContenidoAudiovisual{p1, p2, s3, p4}`, y `handleCatalogo` invoca `item.Resumen()` sin preguntar jamás el tipo concreto.

### Desacoplamiento del repositorio: `RepositorioCatalogo`

En `internal/storage/memoria.go`, la interfaz `RepositorioCatalogo` define el contrato mínimo que necesita el catálogo:

```go
type RepositorioCatalogo interface {
	Listar(filtroGenero *domain.Genero, busqueda string) []domain.ContenidoAudiovisual
	BuscarPorID(id uint64) (domain.ContenidoAudiovisual, error)
	AgregarPelicula(
		titulo, director string,
		genero domain.Genero,
		clasificacion domain.Clasificacion,
		anio, duracionMin int,
		sinopsis string,
	) (domain.Pelicula, error)
}
```

Tanto `*storage.AlmacenMemoria` (UD2–UD5) como `*storage.RepositorioSqlite` (UD6) satisfacen exactamente esa interfaz. Esto permite intercambiar el motor de datos sin tocar la lógica de negocio ni las plantillas (patrón **Repositorio** / **inversión de dependencias**).

!!! tip "Interfaces pequeñas y orientadas al consumidor"
    En Go se prefieren interfaces cortas (1–5 métodos). Si una dependencia solo necesita leer el catálogo, declara una interfaz con `Listar` y `BuscarPorID` en lugar de una interfaz gigante.

---

## Manejo de errores de dominio: centinelas, `%w` y `errors.Is`

En vez de crear jerarquías de excepciones con `try/catch`, `internal/domain/catalogo.go` declara **errores centinela** con `errors.New`:

```go
var (
	ErrValidacion            = errors.New("error de validación")
	ErrNoEncontrado          = errors.New("elemento no encontrado")
	ErrCredencialesInvalidas = errors.New("credenciales incorrectas")
	ErrUsuarioDuplicado      = errors.New("el correo ya está registrado")
)
```

Cuando una función detecta el error, **envuelve** el centinela con contexto adicional mediante `fmt.Errorf("%w: ...", Err...)`:

```go
return nil, fmt.Errorf("%w: id %d", domain.ErrNoEncontrado, id)
```

Quien recibe el error comprueba su causa **sin depender del texto del mensaje** usando `errors.Is`, como hace `TestValidaInvariantesPelicula`:

```go
_, err := almacen.AgregarPelicula("", "Director", domain.GeneroDrama, domain.ClasificacionTP, 2025, 100, "")
if !errors.Is(err, domain.ErrValidacion) {
    t.Fatalf("esperado ErrValidacion, obtenido %v", err)
}
```

Así, un controlador HTTP puede traducir errores de dominio en códigos HTTP coherentes:

| Error centinela | Código HTTP sugerido |
| :--- | :---: |
| `domain.ErrValidacion` | `422 Unprocessable Entity` |
| `domain.ErrNoEncontrado` | `404 Not Found` |
| `domain.ErrCredencialesInvalidas` | `401 Unauthorized` |
| `domain.ErrUsuarioDuplicado` | `409 Conflict` |

---

## Separación MVC y el directorio especial `internal/`

En Go, **cualquier paquete situado dentro de una carpeta `internal/`** solo puede importarse por código que pertenezca al mismo árbol de módulo. El compilador impide que un módulo externo acceda accidentalmente a los detalles internos de tu aplicación.

Esta es la arquitectura real de `netflix-go`:

```text
netflix-go/
├── go.mod
├── cmd/netflix/
│   └── main.go                  # Arranque, os.Getenv("BIND_ADDR"), http.Server
└── internal/
    ├── domain/
    │   └── catalogo.go          # Modelo: structs, composición, interfaces y errores
    ├── auth/
    │   └── auth.go              # Servicio de criptografía (Argon2id + tokens)
    ├── storage/
    │   ├── memoria.go           # Repositorio en memoria + sesiones (sync.RWMutex)
    │   └── sqlite.go            # Repositorio SQLite (UD6)
    └── web/
        ├── server.go            # Controladores HTTP + enrutado ServeMux + vistaDatos
        ├── server_test.go       # Pruebas automatizadas (package web_test)
        └── templates/           # Vistas html/template embebidas con //go:embed
            ├── base.html
            ├── catalogo.html
            ├── login.html
            └── mensaje.html
```

```mermaid
flowchart LR
    C[Navegador] -->|HTTP request| W[internal/web/server.go<br/>Controlador]
    W -->|Llama contrato| S[internal/storage<br/>Repositorio]
    S -->|Construye y valida| D[internal/domain<br/>Modelo]
    W -->|Pasa vistaDatos| T[templates/*.html<br/>Vista]
    T -->|HTML escapado| C
```

### Ventajas de esta separación

- **Mantenibilidad:** cambiar un color o etiqueta en `templates/catalogo.html` nunca obliga a tocar la lógica de negocio.
- **Testabilidad:** puedes probar `domain` y `storage` en milisegundos sin levantar ningún puerto TCP, y probar `web` con `httptest`.
- **Evolución ordenada:** en UD6 sustituirás `AlmacenMemoria` por `RepositorioSqlite` (o PostgreSQL / ORM) manteniendo intacto `domain`.
- **Configuración limpia:** `main.go` lee variables de entorno (`os.Getenv("BIND_ADDR")`) en lugar de incrustar puertos, rutas absolutas o credenciales dentro de los paquetes internos.

### Generación dinámica de formularios y *View Models*

El `struct` privado `vistaDatos` de `internal/web/server.go` actúa como *View Model* (o DTO de vista): solo entrega a la plantilla lo estrictamente necesario para pintar el HTML, nunca el almacén ni objetos con secretos:

```go
type vistaDatos struct {
	Titulo    string
	Usuario   *domain.Usuario
	Flash     string
	Error     string
	Mensaje   string
	Resumenes []string
}
```

Para generar `<select>` dinámicos (por ejemplo, desplegables de géneros o clasificaciones en el formulario de alta de película), se pasa un *slice* de opciones desde el controlador y la plantilla lo recorre con `{{range .Generos}}`, evitando listas HTML duplicadas a mano.

---

## Resumen de la unidad

- Has sustituido `class`/`extends`/`implements`/`try-catch` de Java por **`struct` + métodos**, **composición por *embedding*** (`MetadatosContenido`), **interfaces implícitas** (`ContenidoAudiovisual`, `RepositorioCatalogo`) y **errores centinela** con `%w` y `errors.Is`.
- Conoces cómo el compilador protege la encapsulación de capas mediante **`internal/`**.
- Aplicas una arquitectura **MVC limpia** en `netflix-go` separando `internal/domain`, `internal/storage`, `internal/web` y `templates/*.html`, lista para crecer hacia `database/sql` y *frameworks* en UD6–UD9.

[:lucide-arrow-right: Siguiente paso: realizar el Boletín UD4](../../ejercicios/ud04.md) · [Continuar con UD5](../ud05/index.md)
