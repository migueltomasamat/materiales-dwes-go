---
hide:
  - navigation
---

# UD3. Slices, maps, formularios, JSON y `html/template`

- **Resultado de aprendizaje asociado:** [RA3. Escribe bloques de sentencias embebidos en lenguajes de marcas, seleccionando y utilizando las estructuras de programación](../../guia/resultados-aprendizaje/ra3.md) *(20 % del módulo)*
- **Temas clave:** `slices` · `maps` · `for-range` · `closures` · `time.Time` · `formularios` · `prg-303` · `encoding-json` · `html-template` · `go-embed` · `xss` · `godoc`
- **Práctica relacionada:** [Boletín de ejercicios UD3](../../ejercicios/ud03.md)

!!! info "Colecciones, interacción web y salida segura"
    En esta unidad damos vida al catálogo dinámico de `netflix-go`: colecciones (`[]T` y `map[K]V`), funciones y *closures*, fechas con `time.Time`, formularios `GET`/`POST` con el patrón **PRG (`303 See Other`)**, serialización **JSON** sin filtrar secretos y plantillas **`html/template`** incrustadas en el binario con protección automática frente a **XSS**.

---

## Decisiones y bucles (`for` / `range`)

Go unifica todos los bucles en una única palabra clave: **`for`**. No existen `while` ni `do-while`.

```go
// 1. Clásico estilo C/Java
for i := 0; i < len(items); i++ {
    fmt.Println(items[i].Titulo())
}

// 2. Equivalente a `while`
for intentos < 3 {
    intentos++
}

// 3. Bucle infinito controlado con `break` / `continue`
for {
    if listo {
        break
    }
}

// 4. Recorrido idiomático con `range` sobre slices o maps
for i, item := range items {
    fmt.Printf("%d: %s\n", i, item.Resumen())
}
```

Si no necesitas el índice en `range`, se omite con el identificador en blanco `_` (`for _, item := range items`). En `internal/storage/memoria.go`, `Listar` combina `for _, item := range a.items` con cláusulas de guarda (`continue`) para evitar anidamiento innecesario:

```go
resultado := make([]domain.ContenidoAudiovisual, 0, len(a.items))
for _, item := range a.items {
    if filtroGenero != nil && item.Genero() != *filtroGenero {
        continue
    }
    if q != "" && !strings.Contains(strings.ToLower(item.Titulo()), q) {
        continue
    }
    resultado = append(resultado, item)
}
```

!!! tip "Decisiones limpias con *guard clauses*"
    Validar pronto y salir con `return` o `continue` reduce la indentación y hace que el camino principal del manejador HTTP se lea de forma lineal.

---

## *Slices* (`[]T`), `make` y `append`

Mientras un *array* en Go tiene tamaño fijo (`[4]int`), en código real se trabaja casi siempre con ***slices*** (`[]T`): vistas dinámicas sobre un array subyacente con **longitud** (`len`) y **capacidad** (`cap`).

| Operación | Código Go | Efecto |
| :--- | :--- | :--- |
| Declaración vacía (`nil`) | `var favs []uint64` | `len == 0`, `cap == 0`, seguro para `append` |
| Reserva inicial con `make` | `res := make([]string, 0, len(items))` | `len == 0`, `cap == len(items)`: evita realocaciones |
| Añadir elementos | `res = append(res, item.Resumen())` | Reasigna siempre el *slice* devuelto |
| Subslice (vista compartida) | `primeros := items[:2]` | Comparte memoria con el array base |
| Clonar sin aliasing | `copia := slices.Clone(items)` | Crea una copia independiente |

Así transforma `netflix-go` el resultado del almacenamiento en `internal/web/server.go`:

```go
resumenes := make([]string, 0, len(items))
for _, item := range items {
    resumenes = append(resumenes, item.Resumen())
}
```

### Comparación frente a Java

- Un `[]domain.ContenidoAudiovisual` cumple el papel de `List<ContenidoAudiovisual>` / `ArrayList<>`.
- `append` **puede crear un nuevo array subyacente** cuando se supera `cap(s)`, por lo que debes asignar siempre el resultado: `s = append(s, elem)`.

---

## Mapas (`map[K]V`)

Un mapa asocia claves únicas de tipo comparable `K` con valores de tipo `V` (equivalente a `HashMap<K, V>` en Java).

```go
// SIEMPRE inicializar con make o literal antes de escribir
sesiones := make(map[string]Sesion)
sesiones["abc123"] = Sesion{ID: "abc123", UserID: 1}

// Lectura segura con el idioma comma-ok
s, ok := sesiones["abc123"]
if !ok {
    // La clave no existe
}

// Borrado (seguro incluso si la clave no existe)
delete(sesiones, "abc123")
```

!!! warning "Dos reglas críticas sobre `map` en Go"
    1. Escribir en un mapa `nil` (`var m map[string]int; m["a"] = 1`) provoca un **`panic`**. Inicialízalo siempre con `make(map[K]V)` o con un literal `map[K]V{}`.
    2. El orden de iteración de `for k, v := range m` es **intencionadamente aleatorio**. Si necesitas una salida determinista (por ejemplo, una tabla HTML de estadísticas por género), extrae las claves a un *slice* y ordénalas con `slices.Sort(claves)`.

En `internal/web/server.go`, las plantillas compiladas se almacenan en un mapa `plantilla map[string]*template.Template`:

```go
plantilla: map[string]*template.Template{
    "catalogo": template.Must(template.ParseFS(templatesFS, "templates/base.html", "templates/catalogo.html")),
    "login":    template.Must(template.ParseFS(templatesFS, "templates/base.html", "templates/login.html")),
    "mensaje":  template.Must(template.ParseFS(templatesFS, "templates/base.html", "templates/mensaje.html")),
},
```

---

## Funciones, *closures* y `time.Time`

### Funciones como ciudadanos de primera clase y *closures*

En Go las funciones son valores que pueden guardarse en variables, pasarse como argumentos (por ejemplo, comparadores o *middleware*) y capturar variables de su entorno (*closures*):

```go
// Función de orden superior: recibe un predicado (closure)
func filtrar(items []domain.ContenidoAudiovisual, cumple func(domain.ContenidoAudiovisual) bool) []domain.ContenidoAudiovisual {
    out := make([]domain.ContenidoAudiovisual, 0)
    for _, item := range items {
        if cumple(item) {
            out = append(out, item)
        }
    }
    return out
}

// Uso con closure que captura `minAnio`
minAnio := 2015
recientes := filtrar(items, func(c domain.ContenidoAudiovisual) bool {
    return c.DuracionTotalMinutos() >= 120 && minAnio > 0
})
```

### Fechas y horas con `time.Time`

Go representa instantes con `time.Time` (siempre trabaja en **UTC** en servidor para evitar errores de zona horaria) y duraciones tipadas con `time.Duration`.

```go
ahora := time.Now().UTC()                   // campo CreadoEn en domain.Usuario
expira := ahora.Add(2 * time.Hour)          // campo ExpiraEn en storage.Sesion
if time.Now().UTC().After(s.ExpiraEn) {
    // La sesión ha caducado
}
```

Para formatear fechas, Go **no utiliza `yyyy-MM-dd`**, sino la fecha de referencia mnemotécnica **`Mon Jan 2 15:04:05 MST 2006`** (`2006-01-02 15:04:05`):

```go
fmt.Println(ahora.Format("2006-01-02 15:04")) // p. ej. 2026-12-19 18:16
fmt.Println(ahora.Format(time.RFC3339))       // estándar ISO 8601 para APIs JSON
```

---

## Formularios web `GET` / `POST` y patrón PRG (`303`)

### Parámetros de consulta (`GET`) frente a cuerpo de formulario (`POST`)

| Método | Uso recomendado | Dónde viajan los datos | Lectura en `net/http` |
| :--- | :--- | :--- | :--- |
| **`GET`** | Búsquedas y filtros idempotentes (compartibles por URL) | *Query string* (`/?genero=scifi&q=dark`) | `r.URL.Query().Get("genero")` |
| **`POST`** | Altas, login, logout y cambios de estado | Cuerpo `application/x-www-form-urlencoded` | `r.ParseForm()` + `r.FormValue("email")` |

En `internal/web/server.go`, `handleCatalogo` lee los filtros `GET`:

```go
var filtroGenero *domain.Genero
if g, ok := domain.ParseGenero(r.URL.Query().Get("genero")); ok {
    filtroGenero = &g
}
items := s.almacen.Listar(filtroGenero, r.URL.Query().Get("q"))
```

### El patrón PRG (*Post / Redirect / Get*)

Si tras procesar un `POST /login` o `POST /peliculas` devolvieses directamente `200 OK` con HTML, pulsar **F5** en el navegador reenviaría el formulario y duplicaría el alta. Para evitarlo, `netflix-go` responde con **`303 See Other`** hacia `/`:

```go
http.Redirect(w, r, "/", http.StatusSeeOther)
```

```mermaid
sequenceDiagram
    participant N as Navegador
    participant S as Server (net/http)
    N->>S: POST /login (email, password)
    S->>S: Autenticar + CrearSesion + SetCookie
    S-->>N: 303 See Other (Location: /)
    N->>S: GET / (Cookie: DWES_SID=...)
    S-->>N: 200 OK (HTML catálogo + mensaje Flash)
```

---

## Manejo explícito de errores (`if err != nil`)

A diferencia de Java (`try/catch`), en Go los errores son **valores normales** devueltos por las funciones. En rutas HTTP **está prohibido ignorar errores con el identificador en blanco `_`**: cada error puede ocultar una entrada inválida, un corte de red o una inconsistencia de datos.

```go
// INCORRECTO en un handler HTTP: silencia errores de conversión
anio, _ := strconv.Atoi(r.FormValue("anio"))
duracion, _ := strconv.Atoi(r.FormValue("duracion"))
```

Si el usuario envía `anio=abc`, ignorar el error convierte silenciosamente `anio` en `0`. La forma correcta comprueba cada error y devuelve un código HTTP adecuado (`400 Bad Request` o `422 Unprocessable Entity`):

```go
// CORRECTO: validación explícita sin descartar `err`
anio, err := strconv.Atoi(strings.TrimSpace(r.FormValue("anio")))
if err != nil {
    s.render(w, http.StatusUnprocessableEntity, "mensaje", vistaDatos{
        Titulo:  "Error de validación",
        Usuario: usuario,
        Mensaje: "El año debe ser un número entero válido.",
    })
    return
}
duracion, err := strconv.Atoi(strings.TrimSpace(r.FormValue("duracion")))
if err != nil || duracion <= 0 {
    s.render(w, http.StatusUnprocessableEntity, "mensaje", vistaDatos{
        Titulo:  "Error de validación",
        Usuario: usuario,
        Mensaje: "La duración debe ser un entero positivo en minutos.",
    })
    return
}
```

Además, en `internal/web/server.go`, observa cómo se gestionan `r.ParseForm()` y `s.almacen.AgregarPelicula(...)`:

```go
if err := r.ParseForm(); err != nil {
    s.render(w, http.StatusBadRequest, "mensaje", vistaDatos{
        Titulo:  "Petición inválida",
        Mensaje: "Formulario mal formado.",
    })
    return
}
```

!!! warning "Un fallo silencioso en HTTP es un defecto de seguridad y usabilidad"
    Comprobar siempre `if err != nil` garantiza respuestas HTTP precisas (`400`/`422`/`500`), registros útiles en `log/slog` y datos coherentes en el dominio.

---

## Serialización JSON (`encoding/json`) y protección de secretos

Las etiquetas de estructura (*struct tags*) indican a `encoding/json` cómo serializar cada campo. En `internal/domain/catalogo.go`, el campo `PasswordHash` lleva **`json:"-"`** para garantizar que **nunca** pueda filtrarse en una respuesta JSON ni en un fichero exportado:

```go
type Usuario struct {
	ID           uint64    `json:"id"`
	Nombre       string    `json:"nombre"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // ¡Excluido siempre de JSON!
	Rol          Rol       `json:"rol"`
	Favoritos    []uint64  `json:"favoritos"`
	CreadoEn     time.Time `json:"creado_en"`
}
```

Y en `internal/storage/memoria.go`, `ExportarCatalogoJSON` serializa el catálogo con sangría legible protegiendo la lectura concurrente con `RLock()`:

```go
func (a *AlmacenMemoria) ExportarCatalogoJSON(ruta string) error {
	a.mu.RLock()
	datos, err := json.MarshalIndent(a.items, "", "  ")
	a.mu.RUnlock()
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, datos, 0o644)
}
```

| Etiqueta | Significado |
| :--- | :--- |
| `` `json:"titulo"` `` | Renombra el campo `Nombre` a `"titulo"` en JSON |
| `` `json:"sinopsis,omitempty"` `` | Omite el campo si tiene su valor cero |
| `` `json:"-"` `` | **Ignora el campo por completo** (obligatorio para contraseñas, *hashes* y secretos) |

---

## Plantillas `html/template`, `//go:embed` y auto-escape XSS

En Go la directiva `//go:embed templates/*.html` incrusta los archivos HTML directamente **dentro del ejecutable compilado**, por lo que no necesitas desplegar carpetas externas de vistas ni preocuparte por rutas relativas rotas:

```go
//go:embed templates/*.html
var templatesFS embed.FS
```

### Plantillas reales de `netflix-go`

=== "base.html"

    ```html
    {{define "base"}}<!doctype html>
    <html lang="es">
    <head>
      <meta charset="utf-8">
      <title>{{.Titulo}}</title>
    </head>
    <body>
      <header>
        <a href="/"><strong>Netflix Go</strong></a> ·
        {{if .Usuario}}
          <span>{{.Usuario.Nombre}} ({{.Usuario.Rol}})</span>
          <form style="display:inline" method="POST" action="/logout">
            <button type="submit">Salir</button>
          </form>
        {{else}}
          <a href="/login">Iniciar sesión</a>
        {{end}}
      </header>
      <main>
        <h1>{{.Titulo}}</h1>
        {{block "content" .}}{{end}}
      </main>
    </body>
    </html>{{end}}
    ```

=== "catalogo.html"

    ```html
    {{define "content"}}
      {{if .Flash}}
        <p style="color:green"><strong>{{.Flash}}</strong></p>
      {{end}}
      <ul>
        {{range .Resumenes}}
          <li>{{.}}</li>
        {{end}}
      </ul>
    {{end}}
    ```

=== "login.html"

    ```html
    {{define "content"}}
      {{if .Error}}
        <p style="color:#c00">{{.Error}}</p>
      {{end}}
      <form method="POST" action="/login">
        <label>Email <input name="email" type="email" required></label><br>
        <label>Contraseña <input name="password" type="password" required></label><br>
        <button type="submit">Entrar</button>
      </form>
    {{end}}
    ```

=== "mensaje.html"

    ```html
    {{define "content"}}
      <p>{{.Mensaje}}</p>
    {{end}}
    ```

### Protección automática frente a XSS

A diferencia de `text/template` (que **no** escapa HTML), el paquete **`html/template`** analiza el **contexto sintáctico** donde se inserta cada valor (texto HTML, atributo, URL o script) y aplica el escape correcto automáticamente.

Si alguien intenta dar de alta una película titulada `<script>alert(1)</script>`, la salida generada será:

```html
<li>[Película] &lt;script&gt;alert(1)&lt;/script&gt; (2025) · drama · 90 min · Dir. Demo</li>
```

Este comportamiento está verificado de forma automatizada en `TestPlantillasHtmlTemplateAutoEscapeXSS` (`internal/web/server_test.go`).

!!! warning "No confundas `text/template` con `html/template`"
    Para respuestas HTML utiliza **siempre** `html/template`. Además, evita convertir cadenas provenientes de usuarios a `template.HTML(...)`, porque desactiva el escape y reabre la puerta a ataques XSS.

---

## Documentación del código con GoDoc (`go doc`)

En Go no hay etiquetas `@param` ni `@return` tipo Javadoc: basta con escribir un **comentario normal inmediatamente encima** de cada paquete, tipo, constante o función, **empezando por su propio nombre**.

```go
// ContenidoAudiovisual define el contrato polimórfico implícito (sin palabra clave `implements`).
type ContenidoAudiovisual interface {
    ID() uint64
    Titulo() string
    Genero() Genero
    TipoEtiqueta() string
    DuracionTotalMinutos() int
    Resumen() string
}
```

Consulta la documentación de cualquier paquete de `netflix-go` o de la biblioteca estándar directamente desde la terminal:

```bash
go doc -all ./internal/domain
go doc ./internal/auth.HashPassword
go doc net/http.ServeMux
```

---

## Resumen de la unidad

- Dominas **`for`/`range`**, ***slices*** (`make`, `append`), ***maps*** (`comma-ok`, inicialización previa), **funciones/*closures*** y **`time.Time`** en UTC.
- Sabes procesar formularios **`GET`/`POST`** aplicando **PRG (`303 See Other`)** y manejando cada error con `if err != nil` (sin silenciar errores con `_` en rutas HTTP).
- Serializas JSON de forma segura (`json:"-"` en `PasswordHash`), incrustas vistas con `//go:embed` + **`html/template`** (auto-escape XSS) y documentas con **GoDoc** (`go doc`).

[:lucide-arrow-right: Siguiente paso: realizar el Boletín UD3](../../ejercicios/ud03.md) · [Continuar con UD4](../ud04/index.md)
