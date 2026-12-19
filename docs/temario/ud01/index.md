---
hide:
  - navigation
---

# UD1. Arquitecturas web y ecosistema Go

- **Resultado de aprendizaje asociado:** [RA1. Selecciona las arquitecturas y tecnologías de programación web en entorno servidor](../../guia/resultados-aprendizaje/ra1.md) *(2 % del módulo)*
- **Temas clave:** `arquitecturas` · `ssr-vs-spa` · `mvc` · `go-1.27` · `go-mod` · `goland` · `vscode` · `docker-multistage`
- **Práctica relacionada:** [Boletín de ejercicios UD1](../../ejercicios/ud01.md)

!!! tip "De los fundamentos universales al ecosistema Go"
    Los primeros bloques de esta unidad (**Cliente/Servidor**, **SSR vs. SPA**, **3 capas**, **MVC**, **Decisiones de diseño** y **Servidores web**) son independientes del lenguaje y aplican por igual a Go, Java, PHP, Node.js, Python o Rust. En la segunda mitad concretamos el entorno profesional del curso con **Go 1.27**, **`go mod`**, **GoLand / VS Code** y contenedores **Docker *multi-stage***.

---

## Cliente / Servidor

En una aplicación web, uno o varios clientes (normalmente navegadores web) envían peticiones (*request*) al servidor mediante el protocolo HTTP/HTTPS (puertos `80`/`443`), y el servidor devuelve respuestas (*response*). En despliegues reales, un balanceador de carga reparte el tráfico de *M* clientes entre *N* instancias del servidor para ganar disponibilidad y rendimiento.

<iframe class="anatomy-embed" src="../../assets/ud01/cliente-servidor.html" title="Animación interactiva del modelo Cliente / Servidor" loading="lazy"></iframe>

### Página web dinámica

Una página compuesta únicamente por HTML y CSS es una **página estática**: todos los visitantes reciben el mismo documento. Para construir una **página dinámica** cuyo contenido depende del usuario, de una consulta o del instante actual, existen dos estrategias principales:

- Generar el HTML en el servidor con un **lenguaje de *backend*** (accediendo a memoria, ficheros, bases de datos o APIs externas).
- Descargar una interfaz base y consumir **servicios REST/JSON** desde JavaScript en el navegador.

<iframe class="anatomy-embed" src="../../assets/ud01/pagina-dinamica.html" title="Animación interactiva: Página estática vs. Página dinámica" loading="lazy"></iframe>

| Perfil | Lugar de ejecución | Tecnologías habituales |
| :--- | :--- | :--- |
| ***Front-end* / cliente** | Navegador web | HTML + CSS + JavaScript / TypeScript |
| ***Back-end* / servidor** | Servidor web / binario / SGBD | **Go**, Java, PHP, C# (.NET), Node.js (TS), Python, Rust |

!!! info "Perfil *Full-stack*"
    Un desarrollador *Full-stack* domina tanto la interfaz en el cliente (*front-end*) como la lógica de negocio, la persistencia y las APIs en el servidor (*back-end*).

### *Single Page Application* (SPA) frente a SSR

Una **SPA** (*Single Page Application*) desplaza gran parte de la lógica de interfaz al navegador y se comunica con el *backend* intercambiando datos JSON. Por el contrario, el **SSR** (*Server-Side Rendering*) construye el HTML completo en el servidor en cada navegación, como hace `netflix-go` con `html/template`.

<iframe class="anatomy-embed" src="../../assets/ud01/spa-vs-tradicional.html" title="Comparativa interactiva: Arquitectura tradicional vs. Single Page Application (SPA)" loading="lazy"></iframe>

| Criterio | SSR (*Server-Side Rendering*) | SPA (*Single Page Application*) |
| :--- | :--- | :--- |
| **Primera carga** | Muy rápida: el servidor entrega HTML listo para renderizar. | Más pesada: el navegador descarga primero el *bundle* JS y luego solicita datos. |
| **SEO e indexación** | Excelente de serie (el HTML contiene todo el texto). | Requiere prerrenderizado o estrategias SSR híbridas. |
| **Navegación posterior** | Solicita una página nueva (o fragmentos parciales). | Muy fluida: intercambia solo JSON ligero y actualiza el DOM. |
| **Integración con marcas** | Plantillas en servidor (`html/template` en Go, Thymeleaf en Java). | Componentes React/Vue/Svelte consumiendo una API. |
| **Casos habituales** | Catálogos, portales editoriales, webs corporativas. | Paneles interactivos, editores, aplicaciones tipo escritorio. |

!!! note "Enfoques híbridos"
    En la segunda mitad del curso (`UD7`–`UD9`) combinaremos lo mejor de ambos mundos con **Inertia.js**: el servidor Go gestiona rutas, sesiones y datos, y el cliente ofrece navegación fluida sin recargas completas.

---

## Arquitectura de 3 capas

Al diseñar sistemas web conviene diferenciar entre **capas físicas** (*tier*) y **capas lógicas** (*layer*).

### *Tier* (capas físicas)

Una capa física (*tier*) representa un nodo o máquina separada en la red (por ejemplo, un servidor proxy inverso, uno o varios servidores de aplicación y un servidor de base de datos). Separar las capas permite proteger los datos en redes privadas y escalar solo el nodo que recibe más carga.

<iframe class="anatomy-embed" src="../../assets/ud01/tier3.html" title="Animación interactiva: Arquitectura de tres capas físicas (3-Tier) y clúster" loading="lazy"></iframe>

### *Layer* (capas lógicas)

Una capa lógica (*layer*) organiza el código por responsabilidad dentro del proyecto: **Presentación** (rutas HTTP y plantillas), **Negocio** (reglas de dominio e invariantes) y **Datos** (almacenamiento en memoria, SQLite, PostgreSQL, etc.).

<iframe class="anatomy-embed" src="../../assets/ud01/layer3.html" title="Diagrama interactivo: Arquitectura de tres capas lógicas (3-Layer)" loading="lazy"></iframe>

### Correspondencia entre *tier* y *layer*

Un mismo programa Go puede incluir las tres capas lógicas en un único binario (*1-tier*) durante el desarrollo local y, al llegar a producción, desplegar la base de datos en un nodo distinto y un proxy inverso delante (*3-tier*) sin cambiar las reglas de negocio.

<iframe class="anatomy-embed" src="../../assets/ud01/tierlayer.html" title="Modelo 3D interactivo: 3 capas físicas (Tier) en 3 capas lógicas (Layer)" loading="lazy"></iframe>

---

## El patrón MVC (Modelo-Vista-Controlador)

En la capa de presentación y aplicación web, **MVC** divide el flujo en tres roles claros:

- **Modelo (`internal/domain` y `internal/storage`):** representa las entidades, las reglas de negocio y el acceso a los datos.
- **Vista (`internal/web/templates/*.html`):** recibe datos ya preparados y los renderiza en HTML (sin lógica de negocio ni acceso directo al almacén).
- **Controlador / *Handler* (`internal/web/server.go`):** atiende la petición HTTP, valida parámetros, llama al modelo y elige qué vista o redirección devolver.

<iframe class="anatomy-embed" src="../../assets/ud01/mvc.html" title="Animación interactiva: Funcionamiento del patrón Modelo-Vista-Controlador (MVC)" loading="lazy"></iframe>

---

## Decisiones de diseño y comparativa de lenguajes

Antes de escoger tecnología para un servicio web conviene evaluar: tamaño y concurrencia esperada, experiencia previa del equipo (en 2.º DAW partimos de Java en 1.º DAW), ecosistema de librerías, coste operativo de despliegue (memoria, CPU, contenedores) y licencia.

| Tecnología | Modelo de ejecución | Tipado | Concurrencia nativa | Despliegue habitual |
| :--- | :--- | :--- | :--- | :--- |
| **Go 1.27** | Compilado a **binario nativo estático** con *runtime* mínimo y *garbage collector* de baja latencia | Estático, compilado | **Goroutines** y canales (miles con pocos MiB) | Un solo binario o imagen Docker *multi-stage* de pocos MiB |
| **Java / Jakarta EE** | Bytecode sobre **JVM** (*Just-In-Time*) | Estático, compilado | Hilos del SO y *virtual threads* | Servidor de aplicaciones o JAR ejecutable (Tomcat / Spring Boot) |
| **PHP 8.6** | Interpretado (vía `mod_php` o `PHP-FPM`) | Dinámico con tipos opcionales | Proceso/petición independiente | Apache/Nginx + `PHP-FPM` |
| **Node.js (TS/JS)** | Intérprete V8 (event loop) | Dinámico (estático en compilación con TS) | Bucle de eventos asíncrono | Proceso Node + proxy inverso |
| **Python** | Interpretado (WSGI/ASGI) | Dinámico con anotaciones | `asyncio` o múltiples *workers* | Gunicorn/Uvicorn + Nginx |
| **Rust** | Compilado a binario nativo sin *garbage collector* | Estático, *ownership* | `async`/`await` (Tokio) | Binario estático minimalista |

### De Java EE / Jakarta EE al servidor integrado de Go

En **1.º DAW** viste la arquitectura clásica de Java basada en contenedores de servlets/aplicaciones (como Tomcat, GlassFish o WildFly): tu código se empaqueta en un `.war`/`.jar` que necesita un servidor de aplicaciones y la JVM para ejecutarse.

<iframe class="anatomy-embed" src="../../assets/ud01/javaee.html" title="Esquema interactivo: Arquitectura multicapa Java EE / Jakarta EE" loading="lazy"></iframe>

En **Go**, la perspectiva cambia radicalmente: **el propio paquete estándar `net/http` incluye un servidor HTTP/1.1 y HTTP/2 de producción**. Tu programa no se «despliega dentro» de Apache o Tomcat; **tu binario compilado *es* el servidor de aplicaciones**. En producción suele colocarse únicamente un **proxy inverso** (Nginx, Caddy o Traefik) delante para terminar TLS/HTTPS, comprimir respuestas y balancear carga entre varias réplicas.

| Aspecto | Servidor web clásico + intérprete/JVM | Binario Go (`net/http`) + proxy inverso |
| :--- | :--- | :--- |
| **Rol de Apache / Nginx / Caddy** | Sirve estáticos y delega ejecución a `PHP-FPM` o Tomcat | Proxy inverso (TLS, *rate limiting*, balanceo, caché) |
| **Artefacto desplegado** | Código fuente + intérprete o `.war` + JVM | **Un único ejecutable nativo** (`netflix`) |
| **Arranque en contenedor** | Segundos (especialmente JVM) | Milisegundos |
| **Plantillas integradas** | JSP/Thymeleaf, Twig/Blade | `html/template` + `//go:embed` en el propio binario |

---

## Ecosistema Go 1.27

Go fue diseñado en Google para resolver problemas reales de servicios de red a gran escala: compilación rápida, sintaxis mínima y legible, concurrencia integrada, herramientas unificadas en el comando `go` y compatibilidad hacia atrás muy estricta.

<iframe class="anatomy-embed" src="../../assets/ud01/go-ecosistema.html" title="Mapa interactivo: Ecosistema de Go 1.27 y herramientas del toolchain" loading="lazy"></iframe>

### Herramientas incluidas en el *toolchain* oficial

A diferencia de otros ecosistemas donde debes instalar por separado formateador, *linter*, gestor de paquetes y corredor de pruebas, **Go trae todo de serie**:

| Comando | Función | Uso en el módulo |
| :--- | :--- | :--- |
| `go version` | Muestra la versión instalada y la plataforma (`darwin/arm64`, `linux/amd64`…) | Verificar **Go 1.27** |
| `go mod init` / `go mod tidy` | Inicializa `go.mod` y sincroniza dependencias y *checksums* (`go.sum`) | Gestión de módulos (equivalente a Maven/Gradle) |
| `go run ./cmd/netflix` | Compila en un directorio temporal y ejecuta la aplicación | Desarrollo ágil local |
| `go build -o netflix ./cmd/netflix` | Genera el ejecutable nativo | Despliegue y producción |
| `gofmt -l .` / `gofmt -w .` | Aplica el formato único oficial de Go sin debates de estilo | Calidad de entrega |
| `go vet ./...` | Análisis estático que detecta errores frecuentes en compilación | Revisión previa a cada *commit* |
| `go test -race -v ./...` | Ejecuta las pruebas unitarias e HTTP con el detector de condiciones de carrera | Verificación de todos los boletines |
| `go doc <paquete>` | Muestra la documentación GoDoc directamente en la terminal | Consulta rápida y UD3 |

### Anatomía de `go.mod` en `netflix-go`

El archivo `go.mod` equivale a `pom.xml` (Maven) o `package.json` (Node.js), pero mucho más compacto. Este es el archivo real de `proyectos-go/netflix-go/go.mod`:

```go
module netflix-go

go 1.27

require (
	golang.org/x/crypto v0.36.0
	modernc.org/sqlite v1.37.0
)
```

- **`module netflix-go`:** define la ruta base de importación interna (por ejemplo, `"netflix-go/internal/domain"`).
- **`go 1.27`:** fija la versión del lenguaje y la biblioteca estándar requerida.
- **`require`:** declara las dependencias directas con sus versiones exactas. Las indirectas se gestionan automáticamente junto a los *hashes* criptográficos en `go.sum`.

!!! note "Cuándo añadir un *framework* web"
    En Go, el ecosistema valora mucho la biblioteca estándar (`net/http`, `html/template`, `encoding/json`, `database/sql`, `log/slog`). En `UD2`–`UD5` programamos `netflix-go` sin ningún *framework* web para dominar el protocolo HTTP de primera mano; en `UD6`–`UD9` daremos el salto a un *framework* completo (**Laravel for Go**) para acelerar aplicaciones con ORM, migraciones, colas e Inertia.js.

---

## Puesta en marcha del entorno de desarrollo

### Instalación de Go 1.27

Instala el paquete oficial desde [go.dev/dl](https://go.dev/dl/) (o mediante gestor de paquetes del sistema) y comprueba la instalación en la terminal:

```bash
go version
# Ejemplo esperado: go version go1.27.5 linux/amd64  (o darwin/arm64)
go env GOPATH GOMODCACHE
```

Si quieres trabajar también con el depurador **Delve** y el servidor de lenguaje **`gopls`** desde consola (en VS Code se instalan automáticamente desde la extensión oficial):

```bash
go install golang.org/x/tools/gopls@latest
go install github.com/go-delve/delve/cmd/dlv@latest
```

### Comparativa de IDEs: GoLand (IDE de aula) vs. VS Code

!!! info "IDE principal del módulo: JetBrains GoLand"
    En este módulo utilizaremos **GoLand** como entorno principal en el aula (con licencia educativa gratuita de JetBrains) para que conozcas un IDE profesional alternativo a VS Code, con refactorización profunda de interfaces implícitas, depurador Delve integrado y herramientas SQL/HTTP de serie. Si trabajas en un equipo con poca RAM o prefieres un editor ligero en casa, puedes usar igualmente **VS Code + `golang.go`**.

=== "GoLand (JetBrains · IDE de aula)"

    - **Perfil ideal:** entorno elegido para clase; si ya vienes de **IntelliJ IDEA** en 1.º DAW, los atajos, refactorizaciones, visor de tests y depurador visual son prácticamente idénticos.
    - **Ventajas clave:** análisis estático avanzado integrado, soporte nativo de **Delve** sin configuración manual, navegación profunda de interfaces implícitas (*Find Implementations*), gestor de bases de datos y cliente HTTP integrados.
    - **Licencia:** gratuita para estudiantes y profesorado mediante **JetBrains Educational License** (correo del centro) y también disponible para uso no comercial.
    - **Puesta en marcha:** abre directamente la carpeta `proyectos-go/netflix-go` (donde está `go.mod`). GoLand detecta el SDK de Go 1.27 automáticamente y activa `gofmt` al guardar en *Settings → Tools → Actions on Save*.

=== "VS Code + gopls + Delve (alternativa ligera)"

    - **Perfil ideal:** entorno ligero, multiplataforma y 100 % código abierto que ya conoces del desarrollo *front-end* (HTML/CSS/JS).
    - **Extensión imprescindible:** instala **Go** (`golang.go`, mantenida por el equipo oficial de Go).
    - **Componentes que gestiona:** ejecuta `Go: Install/Update Tools` en la paleta de comandos para instalar **`gopls`** (autocompletado, diagnósticos, *go to definition* de interfaces) y **`dlv`** (depuración paso a paso con *breakpoints*).
    - **Atajo útil:** activa `editor.formatOnSave` para que `gofmt` y `goimports` limpien automáticamente formato e importaciones al guardar.

| Criterio | GoLand | VS Code (`gopls` + Delve) |
| :--- | :--- | :--- |
| **Transición desde IntelliJ (1.º DAW)** | Inmediata (misma interfaz y atajos) | Requiere aprender comandos/extensiones |
| **Consumo de memoria RAM** | Medio-alto | Bajo |
| **Refactorización e interfaces implícitas** | Excelente de serie | Muy buena vía `gopls` |
| **Depuración con Delve (`dlv`)** | Integrada sin configuración | Vía `launch.json` y extensión `golang.go` |
| **Herramientas SQL y HTTP incluidas** | Sí (Database Tool + HTTP Client) | Mediante extensiones adicionales |
| **Coste** | Gratis con licencia educativa / no comercial | Gratis y código abierto |

---

## Contenedores Docker *multi-stage* para Go

En lugar de instalar un intérprete en el contenedor de producción, Go aprovecha las compilaciones ***multi-stage*** de Docker:

1. **Etapa `builder` (`golang:1.27-bookworm`):** contiene el compilador, descarga módulos (`go.mod` / `go.sum`) aprovechando la caché de capas y compila un **binario estático** con `CGO_ENABLED=0` (posible en `netflix-go` incluso con SQLite gracias al *driver* puro Go `modernc.org/sqlite`).
2. **Etapa final (mínima):** copia únicamente el ejecutable compilado a una imagen sin compilador, sin shell de desarrollo ni código fuente (por ejemplo `gcr.io/distroless/static-debian12` o `alpine:3.21`), reduciendo drásticamente el tamaño y la superficie de ataque.

```dockerfile
# Etapa 1: compilación con Go 1.27
FROM golang:1.27-bookworm AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /netflix ./cmd/netflix

# Etapa 2: imagen final minimalista con un único binario estático
FROM gcr.io/distroless/static-debian12
COPY --from=builder /netflix /netflix

ENV BIND_ADDR=0.0.0.0:8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/netflix"]
```

!!! tip "¿Por qué `COPY go.mod go.sum ./` va antes de `COPY . .`?"
    Docker almacena en caché cada instrucción `RUN`. Si solo cambias un fichero `.go` sin tocar las dependencias, la capa `go mod download` se reutiliza y la recompilación tarda apenas unos segundos.

Para lanzar la aplicación en local durante las prácticas (o con `docker compose`):

```yaml
services:
  netflix-go:
    build: .
    ports:
      - "8080:8080"
    environment:
      BIND_ADDR: "0.0.0.0:8080"
```

---

## Primer arranque y verificación de `netflix-go`

Sitúate en `proyectos-go/netflix-go` y ejecuta la verificación completa del entorno:

```bash
gofmt -l .
go vet ./...
go test -race -v ./...
```

Salida real esperada en un entorno Go 1.27 correctamente configurado:

```text
=== RUN   TestFiltraCatalogoYPolimorfismo
--- PASS: TestFiltraCatalogoYPolimorfismo (0.17s)
=== RUN   TestValidaInvariantesPelicula
--- PASS: TestValidaInvariantesPelicula (0.14s)
=== RUN   TestAutenticacionArgon2idYSesionConRoles
2026/12/19 18:16:03 INFO peticion_http method=POST path=/login
2026/12/19 18:16:04 INFO peticion_http method=POST path=/peliculas
2026/12/19 18:16:04 INFO peticion_http method=POST path=/peliculas
--- PASS: TestAutenticacionArgon2idYSesionConRoles (0.50s)
=== RUN   TestCrearPeliculaRechazaEnterosYGeneroInvalidos
--- PASS: TestCrearPeliculaRechazaEnterosYGeneroInvalidos (0.14s)
=== RUN   TestPlantillasHtmlTemplateAutoEscapeXSS
2026/12/19 18:16:04 INFO peticion_http method=GET path=/
--- PASS: TestPlantillasHtmlTemplateAutoEscapeXSS (0.14s)
=== RUN   TestRepositorioSqliteSentenciasPreparadasYBlob
--- PASS: TestRepositorioSqliteSentenciasPreparadasYBlob (0.01s)
PASS
ok      netflix-go/internal/web
```

Para arrancar el servidor web local y abrirlo en `http://127.0.0.1:8080`:

```bash
go run ./cmd/netflix
```

---

## Resumen de la unidad

- Has diferenciado ejecución **cliente vs. servidor**, **SSR vs. SPA**, **capas físicas (*tier*) vs. lógicas (*layer*)** y el patrón **MVC**.
- Has comparado las principales tecnologías de *backend*, comprendiendo cómo un binario Go con `net/http` sustituye al servidor de aplicaciones tradicional y se apoya en un proxy inverso en producción.
- Has configurado **Go 1.27**, elegido IDE (**GoLand** o **VS Code con `gopls` + Delve**) y comprendido el empaquetado mediante **Docker *multi-stage***.

[:lucide-arrow-right: Siguiente paso: realizar el Boletín UD1](../../ejercicios/ud01.md) · [Continuar con UD2](../ud02/index.md)
