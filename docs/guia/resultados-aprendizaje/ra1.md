---
hide:
  - navigation
---

# RA1. Selecciona las arquitecturas y tecnologías de programación web en entorno servidor, analizando sus capacidades y características propias.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA1` |
| **Peso en el módulo** | **2 %** |
| **Unidad didáctica asociada** | [UD1. Arquitecturas web y ecosistema Go](../../temario/ud01/index.md) |
| **Boletín de prácticas** | [Boletín UD1](../../ejercicios/ud01.md) |
| **Número de criterios** | 7 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE1a** | Se han caracterizado y diferenciado los modelos de ejecución de código en el servidor y en el cliente web. | 15 % | 0,30 % |
| **CE1b** | Se han reconocido las ventajas que proporciona la generación dinámica de páginas. | 15 % | 0,30 % |
| **CE1c** | Se han identificado los mecanismos de ejecución de código en los servidores web. | 15 % | 0,30 % |
| **CE1d** | Se han reconocido las funcionalidades que aportan los servidores de aplicaciones y su integración con los servidores web. | 15 % | 0,30 % |
| **CE1e** | Se han identificado y caracterizado los principales lenguajes y tecnologías relacionados con la programación web en entorno servidor. | 20 % | 0,40 % |
| **CE1f** | Se han verificado los mecanismos de integración de los lenguajes de marcas con los lenguajes de programación en entorno servidor. | 10 % | 0,20 % |
| **CE1g** | Se han reconocido y evaluado las herramientas y frameworks de programación en entorno servidor. | 10 % | 0,20 % |
| **Total** | **7 criterios de evaluación** | **100 %** | **2,00 %** |

---

## Rúbrica de evaluación (UD1 · Arquitecturas web, Docker y entorno Go 1.27)

!!! info "Escala de consecución"
    Cada criterio de evaluación se valora en 5 niveles progresivos aplicados a los contenidos, prácticas del [Boletín UD1](../../ejercicios/ud01.md) y la configuración del entorno **Docker (`golang:1.27-bookworm`) + Go 1.27 + `go mod`**.

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE1a** *(15 %)*<br>Modelos cliente vs. servidor | No distingue qué código se ejecuta en el navegador y cuál en el servidor, o confunde HTML/JS con el binario Go. | Reconoce de forma superficial que el servidor procesa peticiones HTTP, pero comete errores al situar validaciones, sesiones o renderizado. | Diferencia correctamente el modelo Cliente/Servidor, el flujo petición-respuesta HTTP y qué tecnologías se ejecutan en cada extremo (HTML/CSS/JS vs. servidor compilado en **Go 1.27**). | Analiza y compara con precisión modelos **SSR, SPA/Inertia y arquitectura en 3 capas/MVC**, justificando responsabilidades de seguridad y rendimiento en cliente y servidor. | Diseña y argumenta decisiones arquitectónicas completas (SSR con `html/template` vs. SPA/Inertia, capa de presentación/negocio/datos) anticipando implicaciones de SEO, seguridad, latencia y escalabilidad. |
| **CE1b** *(15 %)*<br>Generación dinámica de páginas | No comprende la diferencia entre contenido estático y contenido generado dinámicamente por el servidor. | Explica de forma genérica que las páginas dinámicas cambian su contenido, sin relacionarlo con datos de usuario o bases de datos. | Identifica y explica las ventajas principales de la generación dinámica (personalización, datos en tiempo real desde BD, mantenimiento centralizado) mediante ejemplos claros. | Contrasta con criterio cuándo conviene generar HTML dinámico en servidor frente a servir recursos estáticos, relacionándolo con plantillas `html/template`, peticiones HTTP y acceso a datos. | Evalúa de forma crítica costes y beneficios de la generación dinámica (caché, carga del servidor, experiencia de usuario y seguridad), proponiendo estrategias híbridas bien justificadas. |
| **CE1c** *(15 %)*<br>Mecanismos de ejecución en servidores web | Desconoce cómo un servidor web recibe una petición HTTP y la atiende mediante un proceso servidor. | Identifica el nombre de algún proxy o servidor web (Nginx/Caddy), pero no explica cómo se comunica con un binario Go ni el papel de **`net/http`**. | Explica correctamente la ejecución de un **servidor HTTP embebido en Go (`net/http`)** que atiende cada petición con una ***goroutine*** ligera y verifica la respuesta HTTP en local. | Configura adecuadamente un proxy inverso frente al binario Go (rutas, cabeceras, TLS) y diagnostica errores HTTP (`404`, `500`) mediante registros estructurados (`log/slog`) y *timeouts*. | Domina y compara la arquitectura de concurrencia de ***goroutines*** y planificador de Go frente a modelos basados en procesos o hilos, ajustando `http.Server` y el proxy inverso en Docker con criterios de seguridad. |
| **CE1d** *(15 %)*<br>Servidores de aplicaciones e integración | Confunde proxy inverso, servidor de aplicaciones Go y SGBD, o no sabe qué función cumple cada uno. | Reconoce que existen servidores de aplicaciones, pero no explica cómo se integran con un proxy inverso o con los servicios de datos. | Describe las funciones de una aplicación servidor (gestión de concurrencia con *goroutines*, lógica de negocio, *pools* de conexión) y su integración tras un proxy inverso. | Configura e integra varios servicios cooperando en red mediante `docker-compose.yml` (contenedor **`golang:1.27-bookworm`**, PostgreSQL, Redis), comprendiendo puertos internos y redes Docker. | Orquesta pilas multicontenedor limpias, reproducibles y desacopladas (proxy inverso, binario Go compilado, bases de datos y volúmenes), justificando el aislamiento y la comunicación entre servicios. |
| **CE1e** *(20 %)*<br>Lenguajes y tecnologías de servidor | No identifica lenguajes de servidor relevantes ni sus características básicas. | Nombra algunos lenguajes (Go, Java, Python, Node.js, C#/.NET) sin diferenciar su ecosistema, tipado ni modelo de concurrencia. | Caracteriza correctamente los principales lenguajes y *stacks* de servidor (**Go 1.27**, Node.js, Python, Java, C#/.NET), señalando fortalezas y ámbitos de aplicación. | Compara con rigor técnico rendimiento, tipado estático, compilación a binario único, consumo de memoria y concurrencia, situando adecuadamente **Go 1.27** y su biblioteca estándar. | Realiza análisis comparativos fundamentados para seleccionar el *stack* idóneo según requisitos del proyecto (mantenibilidad, concurrencia, despliegue y ecosistema), incluyendo madurez de frameworks como **Laravel for Go `v0.4.0` (beta)**. |
| **CE1f** *(10 %)*<br>Integración marcas + código servidor | No consigue que el servidor Go devuelva HTML renderizado o entrega plantillas sin procesar. | Logra ejecutar un ejemplo mínimo tras ayuda, pero presenta errores de rutas, encabezados `Content-Type` o sintaxis de plantillas. | Verifica correctamente la integración de HTML y **Go 1.27** (`net/http` + `html/template`) en Docker o local, comprobando que el cliente recibe únicamente el documento HTML resultante. | Comprueba mediante herramientas de inspección (DevTools / `curl` / Bruno) cabeceras HTTP, código de estado y HTML generado, diferenciando claramente el código compilado del renderizado final. | Valida y depura la integración completa con **Delve (`dlv`)** paso a paso y variables de entorno (`BIND_ADDR`), garantizando salida HTML válida, codificación UTF-8 y configuración limpia sin filtrar información interna. |
| **CE1g** *(10 %)*<br>Herramientas y frameworks de servidor | No instala ni configura el entorno de trabajo (IDE, Docker, Go 1.27) o no logra compilar el proyecto base. | Arranca parcialmente el entorno con incidencias frecuentes en `GOPATH`/módulos, Docker o extensiones del IDE sin saber resolverlas. | Configura y utiliza adecuadamente **Docker (`golang:1.27-bookworm`)**, **GoLand** o **VS Code (`gopls` + Delve `dlv`)**, y el flujo estándar **`go mod`**, **`go build`**, **`gofmt`** y **`go vet`**. | Aprovecha de forma autónoma el flujo profesional completo: gestión reproducible de dependencias (`go.mod` / `go.sum`), depuración con `dlv`, análisis con `go vet` y comparativa razonada frente a **Laravel for Go `v0.4.0` (beta)**. | Evalúa críticamente herramientas del ecosistema (**GoLand vs. VS Code**, `gopls`, Delve, `go mod`, Docker, biblioteca estándar `net/http` vs. **Laravel for Go `v0.4.0`**), automatiza un entorno 100 % reproducible y documenta su puesta en marcha sin fricciones. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
