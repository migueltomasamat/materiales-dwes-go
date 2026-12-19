---
hide:
  - navigation
---

# RA2. Escribe sentencias ejecutables por un servidor web reconociendo y aplicando procedimientos de integración del código en lenguajes de marcas.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA2` |
| **Peso en el módulo** | **10 %** |
| **Unidad didáctica asociada** | [UD2. Fundamentos de Go y net/http](../../temario/ud02/index.md) |
| **Boletín de prácticas** | [Boletín UD2](../../ejercicios/ud02.md) |
| **Número de criterios** | 8 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE2a** | Se han reconocido los mecanismos de generación de páginas web a partir de lenguajes de marcas con código embebido. | 5 % | 0,50 % |
| **CE2b** | Se han identificado las principales tecnologías asociadas. | 5 % | 0,50 % |
| **CE2c** | Se han utilizado etiquetas para la inclusión de código en el lenguaje de marcas. | 10 % | 1,00 % |
| **CE2d** | Se ha reconocido la sintaxis del lenguaje de programación que se ha de utilizar. | 30 % | 3,00 % |
| **CE2e** | Se han escrito sentencias simples y se han comprobado sus efectos en el documento resultante. | 20 % | 2,00 % |
| **CE2f** | Se han utilizado directivas para modificar el comportamiento predeterminado. | 5 % | 0,50 % |
| **CE2g** | Se han utilizado los distintos tipos de variables y operadores disponibles en el lenguaje. | 20 % | 2,00 % |
| **CE2h** | Se han identificado los ámbitos de utilización de las variables. | 5 % | 0,50 % |
| **Total** | **8 criterios de evaluación** | **100 %** | **10,00 %** |

---

## Rúbrica de evaluación (UD2 · Go 1.27 básico y servidor `net/http` en `netflix-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD2](../../temario/ud02/index.md), el [Boletín UD2](../../ejercicios/ud02.md) y el servidor HTTP base de **`netflix-go`** (`cmd/netflix/main.go` e `internal/web/server.go`).

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE2a** *(5 %)*<br>Generación de páginas con lógica servidor | No comprende cómo el servidor Go procesa una petición HTTP y devuelve HTML al navegador. | Reconoce el proceso de forma vaga, pero confunde el código Go ejecutado en el servidor con el HTML recibido por el cliente. | Explica y demuestra cómo un *handler* de `net/http` ejecuta código Go y renderiza una respuesta HTML al cliente sin exponer lógica interna. | Aplica composición modular de vistas reutilizables (`templates/base.html` con `define`/`block`) para no duplicar cabecera ni estructura en **`netflix-go`**. | Diseña una composición limpia de rutas en `http.ServeMux` y plantillas HTML semánticas, garantizando separación nítida entre cálculo de datos y marcado final. |
| **CE2b** *(5 %)*<br>Tecnologías asociadas | No identifica las tecnologías implicadas en el desarrollo web con Go 1.27 en entorno servidor. | Reconoce Go y HTML, pero desconoce el papel de `net/http`, `http.ServeMux`, `go.mod` o el motor de plantillas. | Identifica correctamente las tecnologías asociadas al entorno **Go 1.27** (`net/http`, `http.ServeMux`, `html/template`, UTF-8, HTTP, HTML5, CSS) y su función en **`netflix-go`**. | Relaciona con precisión cómo interactúan `http.Server`, el enrutador **`http.ServeMux`** (`"GET /{$}"`, `"POST /login"`), el navegador y las herramientas `go build`/`go vet`/`dlv`. | Justifica la elección y configuración de cada componente de soporte (`ReadHeaderTimeout`, `IdleTimeout`, códigos de estado HTTP, perfiles `go.mod` y trazas `log/slog`) con rigor profesional. |
| **CE2c** *(10 %)*<br>Acciones y etiquetas en plantillas HTML | Escribe delimitadores mal cerrados o etiquetas inválidas que impiden compilar/parsear la plantilla o generan HTML roto. | Mezcla datos sin estructurar o concatena HTML manualmente en cadenas Go en lugar de usar plantillas. | Utiliza correctamente las acciones de plantilla `{{.Titulo}}`, `{{if ...}}...{{else}}...{{end}}` y `{{define ...}}` para insertar datos dinámicos en el lenguaje de marcas. | Aprovecha bloques reutilizables (`{{block "content" .}}{{end}}`) y comprueba que cada campo renderizado queda correctamente delimitado en las vistas de **`netflix-go`**. | Mantiene una integración impecable entre HTML5 y acciones de `html/template`, apoyándose en el escape automático contextual y en formato validado con `gofmt` sin código HTML incrustado en *handlers*. |
| **CE2d** *(30 %)*<br>Sintaxis de Go 1.27 | El código presenta errores sintácticos constantes o importaciones/variables sin usar que impiden compilar con `go build`. | Consigue compilar ejemplos mínimos, pero falla con `:=`, llaves obligatorias, retorno múltiple `(valor, error)` o sentencias `if`/`switch`. | Escribe código **Go 1.27** válido con `:=`, `if`/`else`, `switch` (sin `break` redundante), funciones simples y **retorno múltiple `(valor, error)`** sin errores de compilación. | Domina la sintaxis idiomática de Go 1.27 (`if` con sentencia corta de inicialización, `switch` sin expresión, formateo **`gofmt`**, análisis **`go vet`** y manejo de punteros `*T` / `&x`). | Produce código Go 1.27 claro, idiomático y conciso, eligiendo siempre la construcción sintáctica más legible y manteniendo compilación limpia sin advertencias en **`netflix-go`**. |
| **CE2e** *(20 %)*<br>Sentencias simples y verificación en respuesta | No escribe *handlers* funcionales o no comprueba el resultado HTTP y HTML generado por el servidor. | Ejecuta salidas básicas (`fmt.Fprintf`), pero no verifica cabeceras `Content-Type`, código de estado ni la estructura HTML final. | Escribe rutas y sentencias funcionales en `http.ServeMux` (`"GET /{$}"`, `"POST /login"`), comprobando en el navegador y con `curl` que el documento HTML cumple lo pedido. | Verifica sistemáticamente código de estado, cabeceras (`Content-Type: text/html; charset=utf-8`), código fuente HTML y valores intermedios con **`log/slog`** o **Delve (`dlv`)**. | Contrasta el efecto de cada sentencia frente a casos límite (parámetros ausentes, rutas no coincidentes, valores cero), garantizando HTML5 válido y respuestas HTTP deterministas. |
| **CE2f** *(5 %)*<br>Directivas, módulos y variables de entorno | Desconoce qué son `go.mod`, las variables de entorno o las directivas de compilación/embebido y hardcodea direcciones y puertos. | Edita `go.mod` o lee variables de entorno de forma errónea sin comprobar valores vacíos ni comprender el comportamiento por defecto. | Configura el perfil del módulo en **`go.mod`** (`go 1.27`), lee variables de entorno con `os.Getenv("BIND_ADDR")` aplicando valor por defecto y usa directivas básicas como `//go:embed`. | Distingue la configuración por entorno (`BIND_ADDR`, `http.Server` con `ReadHeaderTimeout` e `IdleTimeout`) y comprende directivas del compilador y del *toolchain* (`go.mod`, `//go:build`, `//go:embed`). | Gestiona de forma coherente el comportamiento del servidor y los perfiles `go.mod` en desarrollo y contenedor, validando parámetros de arranque y evitando configuraciones dependientes de la máquina local. |
| **CE2g** *(20 %)*<br>Tipos, punteros y operadores | Confunde tipos básicos de Go, mezcla tipos incompatibles sin conversión o usa mal `&x` y `*T`. | Maneja `int`, `string` y `bool`, pero falla con punteros (`*T`, `&x`), valores cero, `nil` o retornos múltiples `(valor, error)`. | Utiliza correctamente tipos estáticos (`int`, `uint64`, `float64`, `string`, `bool`), constantes (`const`), `:=`, operadores aritméticos/lógicos/comparativos (`==`, `!=`), **punteros (`*T`, `&x`)** y retornos `(valor, error)`. | Aplica conversiones explícitas de tipo con rigor (sin coerción implícita), comprende la diferencia entre valor y puntero en parámetros y protege desreferencias frente a `nil`. | Domina el sistema de tipos estático de Go 1.27 (valores cero, tipos nombrados, punteros seguros, precedencia exacta y retorno múltiple idiomático) en todo el flujo de **`netflix-go`**. |
| **CE2h** *(5 %)*<br>Ámbitos de utilización de las variables | No comprende el alcance de variables de paquete, función o bloque, provocando errores de *shadowing* o estado compartido inseguro. | Declara variables globales mutables de forma indiscriminada o confunde identificadores exportados (mayúscula) con no exportados (minúscula). | Diferencia correctamente ámbito de **paquete**, ámbito **local de función/bloque**, visibilidad por inicial mayúscula/minúscula y sombreado (*shadowing*) con `:=`. | Evita variables globales mutables pasando dependencias explícitamente (p. ej. `web.NuevoServidor(almacen)` desde `cmd/netflix/main.go`) y respetando los ámbitos dentro de `if`/`for`/`switch`. | Diseña funciones y *handlers* encapsulados con ámbitos mínimos, explícitos y predecibles, eliminando efectos secundarios ocultos entre paquetes y rutas de **`netflix-go`**. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
