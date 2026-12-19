---
hide:
  - navigation
---

# UD2. Fundamentos de Go, punteros y servidor `net/http`

- **Resultado de aprendizaje asociado:** [RA2. Escribe sentencias ejecutables por un servidor web reconociendo y aplicando procedimientos de integración del código en lenguajes de marcas](../../guia/resultados-aprendizaje/ra2.md) *(10 % del módulo)*
- **Temas clave:** `go-1.27` · `variables` · `zero-values` · `punteros` · `retorno-multiple` · `if-switch` · `os.Getenv` · `net/http` · `ServeMux`
- **Práctica relacionada:** [Boletín de ejercicios UD2](../../ejercicios/ud02.md)

!!! info "Punto de partida: del modelo Java (1.º DAW) a Go 1.27"
    Todo programa Go arranca en la función `main()` del paquete `main`. A diferencia de Java, Go no obliga a envolver cada función en una clase, no usa punto y coma al final de línea y busca que el código se lea de arriba abajo con el mínimo de ceremonial posible.

---

## Estructura mínima e integración con HTML

En Go, el código que se ejecuta en el servidor **no se mezcla con etiquetas HTML dentro del mismo fichero fuente** como ocurre en JSP o PHP. La integración entre programación servidor y lenguajes de marcas funciona en dos pasos limpios:

1. El servidor HTTP (`net/http`) recibe la petición y prepara los datos en Go.
2. El motor de plantillas (`html/template`, que profundizaremos en [UD3](../ud03/index.md)) combina esos datos con archivos `.html` y devuelve **exclusivamente HTML** al navegador.

Observa el archivo de entrada real de `netflix-go` (`cmd/netflix/main.go`):

```go
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"netflix-go/internal/storage"
	"netflix-go/internal/web"
)

func main() {
	addr := os.Getenv("BIND_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	almacen := storage.NuevoAlmacenDemo()
	servidor := &http.Server{
		Addr:              addr,
		Handler:           web.NuevoServidor(almacen),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("Netflix Go escuchando", "url", "http://"+addr)
	if err := servidor.ListenAndServe(); err != nil {
		slog.Error("error fatal del servidor HTTP", "err", err)
		os.Exit(1)
	}
}
```

### Reglas sintácticas esenciales

- **Paquete y visibilidad por mayúscula inicial:** un identificador que empieza por **mayúscula** (`NuevoAlmacenDemo`, `CookieSesion`, `Pelicula`) es **público** (exportado a otros paquetes). Si empieza por **minúscula** (`almacen`, `vistaDatos`, `render`), es **privado** del paquete. No existen palabras clave `public` ni `private`.
- **Variables e importaciones sin usar = error de compilación:** el compilador rechaza cualquier `import` o variable local declarada y no utilizada, manteniendo el código limpio.
- **Llaves obligatorias en la misma línea:** la llave de apertura `{` debe ir siempre al final de la línea (`if err != nil {`), nunca en la línea siguiente.

---

## Variables, constantes y tipos básicos

Go es un lenguaje **fuertemente y estáticamente tipado**, pero con **inferencia de tipos** mediante el operador de declaración corta `:=` dentro de funciones:

```go
// Declaración corta con inferencia (solo dentro de funciones)
addr := "127.0.0.1:8080"   // string
anio := 2024               // int
activa := true             // bool
nota := 9.5                // float64

// Declaración explícita con var (válida a nivel de paquete y de función)
var intentos int = 3
var filtro *domain.Genero  // puntero sin inicializar -> nil

// Constantes con const (evaluadas en tiempo de compilación)
const CookieSesion = "DWES_SID"
```

### Tipos primitivos y conversiones explícitas

| Categoría | Tipos en Go | Equivalente habitual en Java | Notas |
| :--- | :--- | :--- | :--- |
| **Enteros con signo** | `int`, `int8`, `int16`, `int32`, `int64` | `int`, `byte`, `short`, `int`, `long` | `int` tiene 64 bits en sistemas de 64 bits |
| **Enteros sin signo** | `uint`, `uint8` (`byte`), `uint16`, `uint32`, `uint64` | Sin equivalente directo | `netflix-go` usa `uint64` para los IDs |
| **Coma flotante** | `float32`, `float64` | `float`, `double` | Por defecto `float64` |
| **Cadenas y runas** | `string` (UTF-8 inmutable), `rune` (`int32`) | `String`, `char` | Un `rune` representa un punto de código Unicode |
| **Booleanos** | `bool` (`true` / `false`) | `boolean` | No existen valores *truthy*/*falsy* (`if x` no compila si `x` es `int`) |

Go **prohíbe las conversiones numéricas implícitas**: si necesitas convertir un `int` a `uint64` o `float64`, debes escribirlo explícitamente (`uint64(id)`).

### Valores cero (*zero values*)

En Go **no existe memoria sin inicializar**. Toda variable declarada con `var` (o campo de `struct` omitido) recibe un valor cero seguro y predecible:

| Tipo | Valor cero |
| :--- | :--- |
| `int`, `uint64`, `float64` | `0` |
| `bool` | `false` |
| `string` | `""` (cadena vacía) |
| Puntero (`*T`), *slice* (`[]T`), `map[K]V`, interfaz | `nil` |

### Tipos definidos y constantes tipadas

En `internal/domain/catalogo.go`, `netflix-go` evita usar cadenas sueltas definiendo tipos propios (`Genero`, `Clasificacion`, `Rol`) con constantes tipadas:

```go
type Genero string

const (
	GeneroAccion     Genero = "accion"
	GeneroDrama      Genero = "drama"
	GeneroSciFi      Genero = "scifi"
	GeneroComedia    Genero = "comedia"
	GeneroThriller   Genero = "thriller"
	GeneroDocumental Genero = "documental"
)

type Rol string

const (
	RolAdmin      Rol = "Admin"
	RolSuscriptor Rol = "Suscriptor"
)
```

Aunque `Genero` tenga representación subyacente `string`, el compilador impide confundir por error un `Rol` con un `Genero`.

---

## Punteros (`*T` y `&x`) sin aritmética peligrosa

En Java todas las variables de tipo objeto son referencias implícitas, mientras que los primitivos se copian por valor. En Go **todo se pasa por valor por defecto** (se copia), y cuando necesitas compartir o modificar el valor original (o representar ausencia opcional con `nil`), utilizas **punteros explícitos**:

- `&x` obtiene la **dirección de memoria** de `x` (tipo `*T`).
- `*p` **desreferencia** el puntero `p` para leer o modificar el valor apuntado.
- **Seguridad frente a C/C++:** Go **no permite aritmética de punteros** (no existe `p++` ni `p + 4`), y el *garbage collector* impide punteros colgantes (*dangling pointers*).

<iframe class="anatomy-embed" src="../../assets/ud02/punteros-slices-go.html" title="Visualizador interactivo: Punteros, valores cero y slices en memoria de Go" loading="lazy"></iframe>

Observa cómo `netflix-go` usa un puntero opcional `*domain.Genero` en `internal/web/server.go` para distinguir «no hay filtro» (`nil`) de «filtrar por un género concreto» (`&g`):

```go
var filtroGenero *domain.Genero
if g, ok := domain.ParseGenero(r.URL.Query().Get("genero")); ok {
	filtroGenero = &g
}
items := s.almacen.Listar(filtroGenero, r.URL.Query().Get("q"))
```

Dentro de `Listar`, la comprobación `if filtroGenero != nil && item.Genero() != *filtroGenero` desreferencia de forma segura solo después de verificar que no es `nil`.

!!! warning "Evita desreferenciar un puntero `nil`"
    Si haces `*p` cuando `p == nil`, Go detiene la petición con un `panic: runtime error: invalid memory address or nil pointer dereference`. Comprueba siempre `if p != nil` antes de desreferenciar punteros recibidos como parámetro o devueltos por una función.

---

## Operadores, `if`, `switch` y retorno múltiple

### Operadores y ausencia de ternario

Go dispone de los operadores aritméticos (`+ - * / %`), relacionales (`== != < <= > >=`) y lógicos (`&& || !`) habituales. Dos diferencias importantes respecto a Java:

- **No existe el operador ternario** (`cond ? a : b`); se usa un `if`/`else` claro y explícito.
- **`++` y `--` son sentencias**, no expresiones (`x++` es válido, pero `y := x++` no compila).

### `if` con sentencia de inicialización corta

Muy habitual en Go para acotar el ámbito (*scope*) de la variable auxiliar (`err` u `ok`) al bloque condicional:

```go
if err := servidor.ListenAndServe(); err != nil {
	slog.Error("error fatal del servidor HTTP", "err", err)
	os.Exit(1)
}
// Aquí `err` ya no existe: no contamina el resto de la función.
```

### `switch` sin `break` obligatorio

En Go los casos de `switch` **no caen al siguiente (*no fallthrough*)** automáticamente y admiten múltiples valores separados por comas. Así valida el género `internal/domain/catalogo.go`:

```go
func ParseGenero(s string) (Genero, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "accion", "acción":
		return GeneroAccion, true
	case "drama":
		return GeneroDrama, true
	case "scifi", "sci-fi":
		return GeneroSciFi, true
	case "comedia":
		return GeneroComedia, true
	case "thriller":
		return GeneroThriller, true
	case "documental":
		return GeneroDocumental, true
	default:
		return "", false
	}
}
```

### Retorno múltiple `(valor, ok)` y `(valor, error)`

Una función Go puede devolver **varios valores a la vez**. Los dos idiomas fundamentales que verás en todo el curso son:

1. **Patrón *comma-ok*** — típico en consultas opcionales o *parseos*: `ParseGenero(s) (Genero, bool)`.
2. **Patrón `(valor, error)`** — sustituye a las excepciones `try/catch` de Java para errores esperables: `NuevaPelicula(...) (Pelicula, error)`.

```go
peli, err := domain.NuevaPelicula(1, "Interstellar", "Christopher Nolan",
	domain.GeneroSciFi, domain.ClasificacionMas12, 2014, 169, "Viaje espacial.")
if err != nil {
	// Gestionar el error explícitamente
	return err
}
```

---

## Ámbitos de variables y directivas de ejecución

### Ámbitos (*scopes*)

| Ámbito | Dónde se declara | Visibilidad | Ejemplo en `netflix-go` |
| :--- | :--- | :--- | :--- |
| **Paquete (exportado)** | Nivel superior, inicial en mayúscula | Accesible desde otros paquetes | `web.CookieSesion`, `domain.GeneroSciFi` |
| **Paquete (no exportado)** | Nivel superior, inicial en minúscula | Solo dentro del mismo paquete | `templatesFS` en `internal/web` |
| **Función** | Dentro de `func` | Solo dentro de esa función | `almacen` y `servidor` en `main()` |
| **Bloque** | Dentro de `if`, `switch`, `for` | Solo dentro de `{ ... }` | `err` en `if err := r.ParseForm(); err != nil` |

!!! tip "Sombreado de variables (*shadowing*)"
    Ten cuidado al usar `:=` dentro de un bloque `if` si ya existía una variable con el mismo nombre fuera: Go creará una variable local nueva que oculta a la exterior dentro del bloque. Usa `=` para reasignar una variable ya existente.

### Configuración por entorno y directivas del servidor

En lugar de archivos `.ini` globales, un programa Go ajusta su comportamiento mediante:

1. **Variables de entorno** (`os.Getenv("BIND_ADDR")`): permiten cambiar dirección IP y puerto entre desarrollo (`127.0.0.1:8080`) y contenedor Docker (`0.0.0.0:8080`) sin recompilar.
2. **Campos de configuración de `http.Server`:** en `cmd/netflix/main.go`, `ReadHeaderTimeout: 5 * time.Second` protege frente a clientes lentos (*Slowloris*) e `IdleTimeout: 60 * time.Second` acota el tiempo de espera en conexiones *keep-alive*.
3. **Directivas de compilación y ejecución** (variables como `CGO_ENABLED=0`, `GOOS=linux`, `GOARCH=amd64`, o comentarios `//go:embed` que veremos en UD3).

---

## Servidor HTTP base con `net/http` y `http.ServeMux`

Desde Go 1.22 (plenamente maduro en Go 1.27), el enrutador estándar **`http.ServeMux`** soporta **método HTTP** y **comodín exacto de raíz `{$}`** sin necesidad de librerías externas.

Así registra las rutas `internal/web/server.go`:

```go
func (s *Server) registrarRutas() {
	s.mux.HandleFunc("GET /{$}", s.handleCatalogo)
	s.mux.HandleFunc("GET /login", s.handleLoginForm)
	s.mux.HandleFunc("POST /login", s.handleLoginSubmit)
	s.mux.HandleFunc("POST /logout", s.handleLogout)
	s.mux.HandleFunc("POST /peliculas", s.handleCrearPelicula)
}
```

### Detalles clave del enrutado moderno

- **`"GET /{$}"` frente a `"GET /"`:** en `http.ServeMux`, el patrón `"/"` coincide con **cualquier ruta no capturada** (como un *catch-all*). Añadir `{$}` obliga a que coincida **únicamente con la raíz exacta `/`** y devuelva `404 Not Found` para rutas inexistentes como `/no-existe`.
- **Método explícito (`GET`, `POST`):** si un cliente envía `GET /peliculas` cuando solo existe `"POST /peliculas"`, `http.ServeMux` responde automáticamente con **`405 Method Not Allowed`** y la cabecera `Allow: POST`.
- **Firma de todo manejador (*handler*):** `func(w http.ResponseWriter, r *http.Request)`.
    - `w http.ResponseWriter` construye la respuesta (cabeceras, código de estado HTTP y cuerpo).
    - `r *http.Request` contiene los datos de la petición (método, URL, *query params*, cabeceras, cookies, cuerpo).

### Orden correcto al escribir la respuesta HTTP

```go
w.Header().Set("Content-Type", "text/html; charset=utf-8")
w.WriteHeader(http.StatusOK) // Siempre ANTES de escribir el cuerpo
_, _ = w.Write([]byte("<h1>Hola desde Go 1.27</h1>"))
```

Una vez ejecutado `w.WriteHeader(...)` o la primera llamada a `w.Write(...)`, las cabeceras HTTP ya se han enviado por red y cualquier modificación posterior en `w.Header()` no tendrá efecto.

---

## Comprobación de la respuesta en navegador y terminal

Con el servidor en marcha (`go run ./cmd/netflix`), inspecciona las cabeceras y el cuerpo devueltos usando `curl`:

```bash
curl -i http://127.0.0.1:8080/
```

Comprueba:

1. Código de estado `HTTP/1.1 200 OK`.
2. Cabecera `Content-Type: text/html; charset=utf-8`.
3. Cuerpo HTML puro generado en el servidor (ningún fragmento de código Go se filtra al cliente).
4. Que una ruta inexistente (`curl -i http://127.0.0.1:8080/ruta-falsa`) devuelve **`404 Not Found`** gracias a `"GET /{$}"`.
5. Que `curl -i http://127.0.0.1:8080/peliculas` (`GET`) devuelve **`405 Method Not Allowed`**.

---

## Resumen de la unidad

- Has comprendido la sintaxis base de **Go 1.27**: paquetes, visibilidad por mayúscula, `:=`, tipos estrictos, **valores cero** y constantes tipadas.
- Sabes usar **punteros** (`*T` / `&x`) de forma segura para valores opcionales sin aritmética de punteros, `if` con inicialización, `switch` sin `break` y **retorno múltiple** `(valor, ok)` / `(valor, error)`.
- Dominas la configuración por `os.Getenv("BIND_ADDR")`, los ámbitos de variable y el servidor HTTP nativo con **`http.ServeMux`** (`"GET /{$}"`, `"POST /login"`).

[:lucide-arrow-right: Siguiente paso: realizar el Boletín UD2](../../ejercicios/ud02.md) · [Continuar con UD3](../ud03/index.md)
