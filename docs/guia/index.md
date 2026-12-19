---
hide:
  - navigation
---

# Guía didáctica

## Presentación

El Módulo Profesional de **Desarrollo de Aplicaciones Web en Entorno Servidor** proporciona al alumnado del Ciclo Formativo de Grado Superior en **Desarrollo de Aplicaciones Web (DAW)** la capacidad de crear *backends* para diversas aplicaciones multiplataforma. Este módulo se centra en el trabajo con tecnologías del lado del servidor con una introducción a la estructura de los lenguajes más utilizados en el desarrollo de páginas web. Las competencias que se pretende conseguir serán fundamentales para incorporarse a empresas que desarrollen sitios web que ofrezcan capacidades de servidor y utilicen APIs para el acceso a la información de un sistema de bases de datos.

Los contenidos de este módulo profesional serán fundamentales en el módulo de **Proyecto** que se desarrollará en el tercer trimestre del segundo curso del ciclo formativo, además de formar parte importante del desarrollo de la **Formación en Centros de Trabajo (FCT)**.

Los contenidos abarcan todo el proceso de desarrollo del *backend* de un sitio web en **Go 1.27** y **Laravel for Go `v0.4.0` (beta)**: comenzando por el ecosistema Go y un servidor HTTP en biblioteca estándar (`netflix-go`, UD2–UD5), el modelado del dominio con *structs*, composición e interfaces implícitas, la persistencia inicial con `database/sql`, la concurrencia con *goroutines* y `context.Context`, el desarrollo full-stack y APIs REST sobre Laravel for Go (`inmobiliaria-laravel-go`, UD6–UD9), y el diseño de sistemas distribuidos y Business Intelligence.

## Características del módulo profesional

| Característica | Detalle |
| :--- | :--- |
| **Duración curricular** | 160 horas en el currículo de la Comunitat Valenciana |
| **Distribución semanal** | 8 sesiones de 55 minutos (modalidad presencial) |
| **Unidad de competencia asociada** | *UC0492_3 — Desarrollar elementos software en el entorno servidor* |

Quien complete con aprovechamiento el módulo profesional podrá acreditar dicha unidad de competencia como parte de su formación profesional.

## Metodología

La metodología de este módulo profesional facilita el **desarrollo por proyectos** para abarcar los contenidos y desarrollar en el alumnado las capacidades establecidas en la legislación vigente. Se utilizarán ejemplos de casos reales que faciliten la comprensión y dominio de las estructuras proporcionadas por los lenguajes de programación del lado del servidor.

Se pretende emplear la mayor parte de la carga horaria en el desarrollo de un **proyecto intermodular** que integre contenidos trabajados en *Desarrollo Web en Entorno Cliente*, *Desarrollo de Interfaces Web* y *Despliegue de Aplicaciones Web*, facilitando la presentación en el tercer trimestre de una aplicación web completamente funcional en el módulo de proyecto.

Adicionalmente, se emplearán pruebas objetivas y ejercicios autoconclusivos que permitan controlar el seguimiento del alumnado y proponer medidas correctivas cuando sea necesario para cursar el módulo con aprovechamiento.

## Contenidos del módulo profesional

| Unidad | Título | RA asociado | Peso del RA | Boletín |
| :---: | :--- | :---: | :---: | :---: |
| **UD1** | [Arquitecturas web y ecosistema Go](../temario/ud01/index.md) | [RA1](resultados-aprendizaje/ra1.md) | 2 % | [Boletín UD1](../ejercicios/ud01.md) |
| **UD2** | [Fundamentos de Go, punteros y servidor `net/http`](../temario/ud02/index.md) | [RA2](resultados-aprendizaje/ra2.md) | 10 % | [Boletín UD2](../ejercicios/ud02.md) |
| **UD3** | [Slices, maps, formularios, JSON y `html/template`](../temario/ud03/index.md) | [RA3](resultados-aprendizaje/ra3.md) | 20 % | [Boletín UD3](../ejercicios/ud03.md) |
| **UD4** | [Structs, composición, interfaces implícitas y MVC](../temario/ud04/index.md) | [RA5](resultados-aprendizaje/ra5.md) | 10 % | [Boletín UD4](../ejercicios/ud04.md) |
| **UD5** | [Estado, sesiones, Argon2id, concurrencia y pruebas](../temario/ud05/index.md) | [RA4](resultados-aprendizaje/ra4.md) | 15 % | [Boletín UD5](../ejercicios/ud05.md) |
| **UD6** | [Acceso a datos: `database/sql` y Laravel for Go](../temario/ud06/index.md) | [RA6](resultados-aprendizaje/ra6.md) | 10 % | [Boletín UD6](../ejercicios/ud06.md) |
| **UD7** | [Desarrollo full-stack con Laravel for Go](../temario/ud07/index.md) | [RA8](resultados-aprendizaje/ra8.md) | 8 % | [Boletín UD7](../ejercicios/ud07.md) |
| **UD8** | [Servicios web y APIs REST en Laravel for Go](../temario/ud08/index.md) | [RA7](resultados-aprendizaje/ra7.md) | 15 % | [Boletín UD8](../ejercicios/ud08.md) |
| **UD9** | [Arquitectura empresarial, System Design y BI](../temario/ud09/index.md) | [RA9](resultados-aprendizaje/ra9.md) | 10 % | [Boletín UD9](../ejercicios/ud09.md) |

## Contenidos mínimos

Para superar el módulo profesional, el alumnado deberá demostrar el dominio práctico de los siguientes contenidos mínimos (correspondientes al **Nivel 3 · Suficiente** de las [rúbricas de evaluación](resultados-aprendizaje/index.md)):

| Unidad / RA | Contenidos mínimos exigibles |
| :---: | :--- |
| **UD1 · [RA1](resultados-aprendizaje/ra1.md)** *(2 %)* | Diferenciar ejecución en cliente y servidor, páginas estáticas frente a dinámicas (SSR vs. SPA) y arquitectura de 3 capas / MVC. Configurar el entorno de trabajo (**Go 1.27**, `go mod`, **GoLand**) y ejecutar una aplicación y sus pruebas desde consola (`go run`, `go test`). |
| **UD2 · [RA2](resultados-aprendizaje/ra2.md)** *(10 %)* | Aplicar la sintaxis básica de Go (variables `:=`, tipos estáticos, *zero values*, punteros básicos `*T`/`&x`, operadores y ámbitos) y construir rutas HTTP sencillas con **`net/http` (`http.ServeMux`)** generando respuestas HTML dinámicas. |
| **UD3 · [RA3](resultados-aprendizaje/ra3.md)** *(20 %)* | Utilizar estructuras de control (`if`/`switch`, `for`/`range`), ***slices* (`[]T`) y mapas (`map[K]V`)**, funciones, formularios web `GET`/`POST` (`r.URL.Query()`, `r.FormValue`) con redirección PRG, **manejo explícito de errores (`if err != nil`, sin descartar con `_` en rutas HTTP)**, serialización básica `encoding/json` (ocultando secretos con `json:"-"`) y plantillas `html/template` con auto-escape XSS. |
| **UD4 · [RA5](resultados-aprendizaje/ra5.md)** *(10 %)* | Separar la presentación (`internal/web` + plantillas) de la lógica de negocio (`internal/domain`) y el acceso a datos (`internal/storage`) usando **`struct` con métodos**, visibilidad por mayúscula/`internal/`, composición mediante ***struct embedding***, **interfaces implícitas** y errores centinela (`errors.Is`). |
| **UD5 · [RA4](resultados-aprendizaje/ra4.md)** *(15 %)* | Mantener el estado y la seguridad básica de una aplicación web: **cookies `HttpOnly`/`SameSite`**, sesiones en servidor protegidas frente a concurrencia con **`sync.RWMutex`**, autenticación con *hash* seguro (**Argon2id**, nunca contraseñas en texto plano), control de acceso por roles (`403 Forbidden`), depuración básica y verificación con **`go vet ./...`** y **`go test -race ./...`**. |
| **UD6 · [RA6](resultados-aprendizaje/ra6.md)** *(10 %)* | Realizar un **CRUD completo y seguro** sobre base de datos relacional: sentencias preparadas (`?`) frente a inyección SQL y transacciones básicas en **`database/sql` + SQLite**; y en **Laravel for Go**, creación de migraciones *forward-only* (`migrations.All`), modelos (`model.Model`) y consultas filtradas con precarga **`.With(...)`** evitando consultas N+1. |
| **UD7 · [RA8](resultados-aprendizaje/ra8.md)** *(8 %)* | Construir una funcionalidad web completa en **Laravel for Go** combinando rutas (`routes/web.go`), validación tipada de formularios (`r.Validate[T]()`), relaciones entre modelos, autenticación y políticas de autorización (`auth.Authorize`) e interfaz conectada con **Inertia v3 + React** (o vista servidor equivalente). |
| **UD8 · [RA7](resultados-aprendizaje/ra7.md)** *(15 %)* | Diseñar, implementar y verificar una **API REST JSON** con códigos HTTP adecuados (`200`, `201`, `204`, `401`, `403`, `404`, `422`), autenticación *stateless* con token Bearer (`auth.Via`), consumo básico de un servicio web externo (`httpclient` o `fetch`) y pruebas automatizadas funcionales con **`laraveltest`**. |
| **UD9 · [RA9](resultados-aprendizaje/ra9.md)** *(10 %)* | Aislar al menos una regla de negocio en dominio puro, generar una consulta agregada/analítica o combinar información procedente de un repositorio externo, y justificar medidas básicas de seguridad (OWASP Top 10: SQLi, XSS y control de acceso roto) y escalabilidad (índices SQL, caché, colas y *rate limiting*). |

!!! info "Condiciones transversales mínimas"
    - El código entregado debe **compilar** y respetar el formato oficial (`gofmt`).
    - **Seguridad básica obligatoria:** prohibido concatenar SQL con entrada del usuario, almacenar contraseñas en texto plano, exponer secretos en JSON o subir credenciales reales al repositorio Git.
    - A partir de **UD3**, los errores en rutas HTTP y operaciones de E/S se comprueban explícitamente (`if err != nil`).
    - A partir de **UD5**, los proyectos y entregas deben pasar **`go vet ./...`** y **`go test -race ./...`** sin condiciones de carrera.

!!! note "Ampliación (niveles Notable y Excelente)"
    Contenidos como Docker *multi-stage* con `distroless`, columnas `BLOB`, *workflows* duraderos multi-paso (`workflow.Run`), diseño profundo de los 20 patrones de *System Design*, funciones de ventana SQL avanzadas (`RANK() OVER`), *mocks* complejos de colas/HTTP externos y documentación OpenAPI 3.1 completa forman parte de los niveles **Notable (7–8)** y **Excelente (9–10)** de las rúbricas.

## Bibliografía recomendada

Pulsa en la portada o el título de cada libro para consultar su ficha completa (también disponible desde [Recursos → Bibliografía](../recursos/bibliografia/index.md)).

| Portada | Título | Autor/es | Editorial | Año | Lenguajes | ISBN |
| :---: | :--- | :--- | :--- | :---: | :--- | :--- |
| [![Portada Síntesis 2019](../assets/bibliografia/sintesis-2019-thumb.png){ .book-cover-thumb }](../recursos/bibliografia/sintesis-2019.md) | [**Desarrollo web en entorno servidor**](../recursos/bibliografia/sintesis-2019.md) | Xabier Ganzábal García | Síntesis | 2019 | `PHP` | `978-8491713494` |
| [![Portada Paraninfo 2016](../assets/bibliografia/paraninfo-2016-thumb.png){ .book-cover-thumb }](../recursos/bibliografia/paraninfo-2016.md) | [**Desarrollo Web en entorno servidor**](../recursos/bibliografia/paraninfo-2016.md) | José Luis Berenguel Gómez | Paraninfo | 2016 | `Java` | `978-8428397179` |
| [![Portada Garceta 2014](../assets/bibliografia/garceta-2014-thumb.jpg){ .book-cover-thumb }](../recursos/bibliografia/garceta-2014.md) | [**Desarrollo Web en entorno servidor**](../recursos/bibliografia/garceta-2014.md) | Juan Luis Vicente Carro | Garceta | 2014 | `Java` | `978-8415452928` |
| [![Portada Ra-Ma 2012](../assets/bibliografia/ra-ma-2012-thumb.png){ .book-cover-thumb }](../recursos/bibliografia/ra-ma-2012.md) | [**Desarrollo Web en entorno servidor**](../recursos/bibliografia/ra-ma-2012.md) | Juan Manuel Vara Mesa, Marcos López Sanz y otros | Ra-Ma | 2012 | `PHP`, `JSP`, `ASP` | `978-8499641560` |

## Evaluación

### Resultados de aprendizaje

A continuación se recogen los resultados de aprendizaje (nivel competencial que debe alcanzar el alumnado en DWES) y su peso en la calificación del módulo. Pulsa en cualquier **RA** para abrir su página dedicada o consulta el [resumen completo de resultados de aprendizaje](resultados-aprendizaje/index.md).

| RA | Resultado de aprendizaje | Unidad | Peso en el módulo |
| :---: | :--- | :---: | :---: |
| [**RA1**](resultados-aprendizaje/ra1.md) | [Selecciona las arquitecturas y tecnologías de programación web en entorno servidor, analizando sus capacidades y características propias.](resultados-aprendizaje/ra1.md) | [UD1](../temario/ud01/index.md) | **2 %** |
| [**RA2**](resultados-aprendizaje/ra2.md) | [Escribe sentencias ejecutables por un servidor web reconociendo y aplicando procedimientos de integración del código en lenguajes de marcas.](resultados-aprendizaje/ra2.md) | [UD2](../temario/ud02/index.md) | **10 %** |
| [**RA3**](resultados-aprendizaje/ra3.md) | [Escribe bloques de sentencias embebidos en lenguajes de marcas, seleccionando y utilizando las estructuras de programación.](resultados-aprendizaje/ra3.md) | [UD3](../temario/ud03/index.md) | **20 %** |
| [**RA4**](resultados-aprendizaje/ra4.md) | [Desarrolla aplicaciones web embebidas en lenguajes de marcas analizando e incorporando funcionalidades según especificaciones.](resultados-aprendizaje/ra4.md) | [UD5](../temario/ud05/index.md) | **15 %** |
| [**RA5**](resultados-aprendizaje/ra5.md) | [Desarrolla aplicaciones web identificando y aplicando mecanismos para separar el código de presentación de la lógica de negocio.](resultados-aprendizaje/ra5.md) | [UD4](../temario/ud04/index.md) | **10 %** |
| [**RA6**](resultados-aprendizaje/ra6.md) | [Desarrolla aplicaciones web de acceso a almacenes de datos, aplicando medidas para mantener la seguridad y la integridad de la información.](resultados-aprendizaje/ra6.md) | [UD6](../temario/ud06/index.md) | **10 %** |
| [**RA7**](resultados-aprendizaje/ra7.md) | [Desarrolla servicios web reutilizables y accesibles mediante protocolos web, verificando su funcionamiento.](resultados-aprendizaje/ra7.md) | [UD8](../temario/ud08/index.md) | **15 %** |
| [**RA8**](resultados-aprendizaje/ra8.md) | [Genera páginas web dinámicas analizando y utilizando tecnologías y frameworks del servidor web que añadan código al lenguaje de marcas.](resultados-aprendizaje/ra8.md) | [UD7](../temario/ud07/index.md) | **8 %** |
| [**RA9**](resultados-aprendizaje/ra9.md) | [Desarrolla aplicaciones web híbridas seleccionando y utilizando tecnologías, frameworks servidor y repositorios heterogéneos de información.](resultados-aprendizaje/ra9.md) | [UD9](../temario/ud09/index.md) | **10 %** |
| **Total** | **9 resultados de aprendizaje** | **9 UDs** | **100 %** |

### Criterios de evaluación

Utiliza el filtro por **RA** o el buscador para consultar los criterios de evaluación junto con su peso dentro del resultado de aprendizaje y su peso global en el módulo completo.

<div class="ce-filter-widget" data-ce-filter-widget>
  <div class="ce-filter-controls">
    <div class="ce-filter-pills" role="group" aria-label="Filtrar criterios por Resultado de Aprendizaje">
      <button type="button" class="ce-pill is-active" data-ra="ALL" aria-pressed="true">Todos (66)</button>
      <button type="button" class="ce-pill" data-ra="RA1" aria-pressed="false">RA1 (2 %)</button>
      <button type="button" class="ce-pill" data-ra="RA2" aria-pressed="false">RA2 (10 %)</button>
      <button type="button" class="ce-pill" data-ra="RA3" aria-pressed="false">RA3 (20 %)</button>
      <button type="button" class="ce-pill" data-ra="RA4" aria-pressed="false">RA4 (15 %)</button>
      <button type="button" class="ce-pill" data-ra="RA5" aria-pressed="false">RA5 (10 %)</button>
      <button type="button" class="ce-pill" data-ra="RA6" aria-pressed="false">RA6 (10 %)</button>
      <button type="button" class="ce-pill" data-ra="RA7" aria-pressed="false">RA7 (15 %)</button>
      <button type="button" class="ce-pill" data-ra="RA8" aria-pressed="false">RA8 (8 %)</button>
      <button type="button" class="ce-pill" data-ra="RA9" aria-pressed="false">RA9 (10 %)</button>
    </div>
    <div class="ce-filter-row">
      <input type="search" class="ce-search-input" placeholder="Buscar por código (ej. CE4b) o palabra clave..." aria-label="Buscar criterio de evaluación" />
      <div class="ce-summary" aria-live="polite">
        <span class="ce-badge">Criterios: <strong data-ce-count>66</strong></span>
        <span class="ce-badge">Peso en RA: <strong data-ce-ra-sum>—</strong></span>
        <span class="ce-badge">Peso global: <strong data-ce-global-sum>100,00 %</strong></span>
      </div>
    </div>
  </div>
  <div class="ce-ra-banner" hidden></div>
  <div class="ce-table-wrap">
    <table class="ce-table">
      <thead>
        <tr>
          <th>RA</th>
          <th>Código</th>
          <th>Criterio de evaluación</th>
          <th class="num">Peso en RA</th>
          <th class="num">Peso global</th>
        </tr>
      </thead>
      <tbody>
        <tr data-ra="RA1" data-peso-ra="15.00" data-peso-global="0.30">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra1/">RA1</a></td>
          <td class="ce-code">CE1a</td>
          <td>Se han caracterizado y diferenciado los modelos de ejecución de código en el servidor y en el cliente web.</td>
          <td class="num">15 %</td>
          <td class="num">0,30 %</td>
        </tr>
        <tr data-ra="RA1" data-peso-ra="15.00" data-peso-global="0.30">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra1/">RA1</a></td>
          <td class="ce-code">CE1b</td>
          <td>Se han reconocido las ventajas que proporciona la generación dinámica de páginas.</td>
          <td class="num">15 %</td>
          <td class="num">0,30 %</td>
        </tr>
        <tr data-ra="RA1" data-peso-ra="15.00" data-peso-global="0.30">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra1/">RA1</a></td>
          <td class="ce-code">CE1c</td>
          <td>Se han identificado los mecanismos de ejecución de código en los servidores web.</td>
          <td class="num">15 %</td>
          <td class="num">0,30 %</td>
        </tr>
        <tr data-ra="RA1" data-peso-ra="15.00" data-peso-global="0.30">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra1/">RA1</a></td>
          <td class="ce-code">CE1d</td>
          <td>Se han reconocido las funcionalidades que aportan los servidores de aplicaciones y su integración con los servidores web.</td>
          <td class="num">15 %</td>
          <td class="num">0,30 %</td>
        </tr>
        <tr data-ra="RA1" data-peso-ra="20.00" data-peso-global="0.40">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra1/">RA1</a></td>
          <td class="ce-code">CE1e</td>
          <td>Se han identificado y caracterizado los principales lenguajes y tecnologías relacionados con la programación web en entorno servidor.</td>
          <td class="num">20 %</td>
          <td class="num">0,40 %</td>
        </tr>
        <tr data-ra="RA1" data-peso-ra="10.00" data-peso-global="0.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra1/">RA1</a></td>
          <td class="ce-code">CE1f</td>
          <td>Se han verificado los mecanismos de integración de los lenguajes de marcas con los lenguajes de programación en entorno servidor.</td>
          <td class="num">10 %</td>
          <td class="num">0,20 %</td>
        </tr>
        <tr data-ra="RA1" data-peso-ra="10.00" data-peso-global="0.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra1/">RA1</a></td>
          <td class="ce-code">CE1g</td>
          <td>Se han reconocido y evaluado las herramientas y frameworks de programación en entorno servidor.</td>
          <td class="num">10 %</td>
          <td class="num">0,20 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2a</td>
          <td>Se han reconocido los mecanismos de generación de páginas web a partir de lenguajes de marcas con código embebido.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2b</td>
          <td>Se han identificado las principales tecnologías asociadas.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2c</td>
          <td>Se han utilizado etiquetas para la inclusión de código en el lenguaje de marcas.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="30.00" data-peso-global="3.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2d</td>
          <td>Se ha reconocido la sintaxis del lenguaje de programación que se ha de utilizar.</td>
          <td class="num">30 %</td>
          <td class="num">3,00 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="20.00" data-peso-global="2.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2e</td>
          <td>Se han escrito sentencias simples y se han comprobado sus efectos en el documento resultante.</td>
          <td class="num">20 %</td>
          <td class="num">2,00 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2f</td>
          <td>Se han utilizado directivas para modificar el comportamiento predeterminado.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="20.00" data-peso-global="2.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2g</td>
          <td>Se han utilizado los distintos tipos de variables y operadores disponibles en el lenguaje.</td>
          <td class="num">20 %</td>
          <td class="num">2,00 %</td>
        </tr>
        <tr data-ra="RA2" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra2/">RA2</a></td>
          <td class="ce-code">CE2h</td>
          <td>Se han identificado los ámbitos de utilización de las variables.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA3" data-peso-ra="5.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra3/">RA3</a></td>
          <td class="ce-code">CE3a</td>
          <td>Se han utilizado mecanismos de decisión en la creación de bloques de sentencias.</td>
          <td class="num">5 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA3" data-peso-ra="15.00" data-peso-global="3.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra3/">RA3</a></td>
          <td class="ce-code">CE3b</td>
          <td>Se han utilizado bucles y se ha verificado su funcionamiento.</td>
          <td class="num">15 %</td>
          <td class="num">3,00 %</td>
        </tr>
        <tr data-ra="RA3" data-peso-ra="20.00" data-peso-global="4.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra3/">RA3</a></td>
          <td class="ce-code">CE3c</td>
          <td>Se han utilizado matrices (arrays) para almacenar y recuperar conjuntos de datos.</td>
          <td class="num">20 %</td>
          <td class="num">4,00 %</td>
        </tr>
        <tr data-ra="RA3" data-peso-ra="20.00" data-peso-global="4.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra3/">RA3</a></td>
          <td class="ce-code">CE3d</td>
          <td>Se han creado y utilizado funciones.</td>
          <td class="num">20 %</td>
          <td class="num">4,00 %</td>
        </tr>
        <tr data-ra="RA3" data-peso-ra="15.00" data-peso-global="3.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra3/">RA3</a></td>
          <td class="ce-code">CE3e</td>
          <td>Se han utilizado formularios web para interactuar con el usuario del navegador web.</td>
          <td class="num">15 %</td>
          <td class="num">3,00 %</td>
        </tr>
        <tr data-ra="RA3" data-peso-ra="20.00" data-peso-global="4.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra3/">RA3</a></td>
          <td class="ce-code">CE3f</td>
          <td>Se han empleado métodos para recuperar la información introducida en el formulario.</td>
          <td class="num">20 %</td>
          <td class="num">4,00 %</td>
        </tr>
        <tr data-ra="RA3" data-peso-ra="5.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra3/">RA3</a></td>
          <td class="ce-code">CE3g</td>
          <td>Se han añadido comentarios al código.</td>
          <td class="num">5 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA4" data-peso-ra="10.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra4/">RA4</a></td>
          <td class="ce-code">CE4a</td>
          <td>Se han identificado los mecanismos disponibles para el mantenimiento de la información que concierne a un cliente web concreto y se han señalado sus ventajas.</td>
          <td class="num">10 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA4" data-peso-ra="20.00" data-peso-global="3.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra4/">RA4</a></td>
          <td class="ce-code">CE4b</td>
          <td>Se han utilizado mecanismos para mantener el estado de las aplicaciones web.</td>
          <td class="num">20 %</td>
          <td class="num">3,00 %</td>
        </tr>
        <tr data-ra="RA4" data-peso-ra="15.00" data-peso-global="2.25">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra4/">RA4</a></td>
          <td class="ce-code">CE4c</td>
          <td>Se han utilizado mecanismos para almacenar información en el cliente web y para recuperar su contenido.</td>
          <td class="num">15 %</td>
          <td class="num">2,25 %</td>
        </tr>
        <tr data-ra="RA4" data-peso-ra="15.00" data-peso-global="2.25">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra4/">RA4</a></td>
          <td class="ce-code">CE4d</td>
          <td>Se han identificado y caracterizado los mecanismos disponibles para la autentificación de usuarios.</td>
          <td class="num">15 %</td>
          <td class="num">2,25 %</td>
        </tr>
        <tr data-ra="RA4" data-peso-ra="30.00" data-peso-global="4.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra4/">RA4</a></td>
          <td class="ce-code">CE4e</td>
          <td>Se han escrito aplicaciones que integren mecanismos de autentificación de usuarios.</td>
          <td class="num">30 %</td>
          <td class="num">4,50 %</td>
        </tr>
        <tr data-ra="RA4" data-peso-ra="10.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra4/">RA4</a></td>
          <td class="ce-code">CE4f</td>
          <td>Se han utilizado herramientas y entornos para facilitar la programación, prueba y depuración del código.</td>
          <td class="num">10 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5a</td>
          <td>Se han identificado las ventajas de separar la lógica de negocio de los aspectos de presentación de la aplicación.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5b</td>
          <td>Se han analizado y utilizado mecanismos y frameworks que permiten realizar esta separación y sus características principales.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="15.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5c</td>
          <td>Se han utilizado objetos y controles en el servidor para generar el aspecto visual de la aplicación web en el cliente.</td>
          <td class="num">15 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5d</td>
          <td>Se han utilizado formularios generados de forma dinámica para responder a los eventos de la aplicación web.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5e</td>
          <td>Se han identificado y aplicado los parámetros relativos a la configuración de la aplicación web.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="25.00" data-peso-global="2.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5f</td>
          <td>Se han escrito aplicaciones web con mantenimiento de estado y separación de la lógica de negocio.</td>
          <td class="num">25 %</td>
          <td class="num">2,50 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="15.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5g</td>
          <td>Se han aplicado los principios y patrones de diseño de la programación orientada a objetos.</td>
          <td class="num">15 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA5" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra5/">RA5</a></td>
          <td class="ce-code">CE5h</td>
          <td>Se ha probado y documentado el código.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA6" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra6/">RA6</a></td>
          <td class="ce-code">CE6a</td>
          <td>Se han analizado las tecnologías que permiten el acceso mediante programación a la información disponible en almacenes de datos.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA6" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra6/">RA6</a></td>
          <td class="ce-code">CE6b</td>
          <td>Se han creado aplicaciones que establezcan conexiones con bases de datos.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA6" data-peso-ra="20.00" data-peso-global="2.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra6/">RA6</a></td>
          <td class="ce-code">CE6c</td>
          <td>Se ha recuperado información almacenada en bases de datos.</td>
          <td class="num">20 %</td>
          <td class="num">2,00 %</td>
        </tr>
        <tr data-ra="RA6" data-peso-ra="20.00" data-peso-global="2.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra6/">RA6</a></td>
          <td class="ce-code">CE6d</td>
          <td>Se ha publicado en aplicaciones web la información recuperada.</td>
          <td class="num">20 %</td>
          <td class="num">2,00 %</td>
        </tr>
        <tr data-ra="RA6" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra6/">RA6</a></td>
          <td class="ce-code">CE6e</td>
          <td>Se han utilizado conjuntos de datos para almacenar la información.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA6" data-peso-ra="25.00" data-peso-global="2.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra6/">RA6</a></td>
          <td class="ce-code">CE6f</td>
          <td>Se han creado aplicaciones web que permitan la actualización y la eliminación de información disponible en una base de datos.</td>
          <td class="num">25 %</td>
          <td class="num">2,50 %</td>
        </tr>
        <tr data-ra="RA6" data-peso-ra="10.00" data-peso-global="1.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra6/">RA6</a></td>
          <td class="ce-code">CE6g</td>
          <td>Se han probado y documentado las aplicaciones web.</td>
          <td class="num">10 %</td>
          <td class="num">1,00 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="5.00" data-peso-global="0.75">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7a</td>
          <td>Se han reconocido las características propias y el ámbito de aplicación de los servicios web.</td>
          <td class="num">5 %</td>
          <td class="num">0,75 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="5.00" data-peso-global="0.75">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7b</td>
          <td>Se han reconocido las ventajas de utilizar servicios web para proporcionar acceso a funcionalidades incorporadas a la lógica de negocio de una aplicación.</td>
          <td class="num">5 %</td>
          <td class="num">0,75 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="10.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7c</td>
          <td>Se han identificado las tecnologías y los protocolos implicados en el consumo de servicios web.</td>
          <td class="num">10 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="25.00" data-peso-global="3.75">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7d</td>
          <td>Se han utilizado los estándares y arquitecturas más difundidos e implicados en el desarrollo de servicios web.</td>
          <td class="num">25 %</td>
          <td class="num">3,75 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="15.00" data-peso-global="2.25">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7e</td>
          <td>Se ha programado un servicio web.</td>
          <td class="num">15 %</td>
          <td class="num">2,25 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="20.00" data-peso-global="3.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7f</td>
          <td>Se ha verificado el funcionamiento del servicio web.</td>
          <td class="num">20 %</td>
          <td class="num">3,00 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="15.00" data-peso-global="2.25">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7g</td>
          <td>Se ha consumido el servicio web.</td>
          <td class="num">15 %</td>
          <td class="num">2,25 %</td>
        </tr>
        <tr data-ra="RA7" data-peso-ra="5.00" data-peso-global="0.75">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra7/">RA7</a></td>
          <td class="ce-code">CE7h</td>
          <td>Se ha documentado un servicio web.</td>
          <td class="num">5 %</td>
          <td class="num">0,75 %</td>
        </tr>
        <tr data-ra="RA8" data-peso-ra="10.00" data-peso-global="0.80">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra8/">RA8</a></td>
          <td class="ce-code">CE8a</td>
          <td>Se han identificado las diferencias entre la ejecución de código en el servidor y en el cliente web.</td>
          <td class="num">10 %</td>
          <td class="num">0,80 %</td>
        </tr>
        <tr data-ra="RA8" data-peso-ra="15.00" data-peso-global="1.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra8/">RA8</a></td>
          <td class="ce-code">CE8b</td>
          <td>Se han reconocido las ventajas de unir ambas tecnologías en el proceso de desarrollo de programas.</td>
          <td class="num">15 %</td>
          <td class="num">1,20 %</td>
        </tr>
        <tr data-ra="RA8" data-peso-ra="15.00" data-peso-global="1.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra8/">RA8</a></td>
          <td class="ce-code">CE8c</td>
          <td>Se han identificado las tecnologías y frameworks relacionadas con la generación por parte del servidor de páginas web con guiones embebidos.</td>
          <td class="num">15 %</td>
          <td class="num">1,20 %</td>
        </tr>
        <tr data-ra="RA8" data-peso-ra="15.00" data-peso-global="1.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra8/">RA8</a></td>
          <td class="ce-code">CE8d</td>
          <td>Se han utilizado estas tecnologías y frameworks para generar páginas web que incluyan interacción con el usuario.</td>
          <td class="num">15 %</td>
          <td class="num">1,20 %</td>
        </tr>
        <tr data-ra="RA8" data-peso-ra="15.00" data-peso-global="1.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra8/">RA8</a></td>
          <td class="ce-code">CE8e</td>
          <td>Se han utilizado estas tecnologías y frameworks, para generar páginas web que incluyan verificación de formularios.</td>
          <td class="num">15 %</td>
          <td class="num">1,20 %</td>
        </tr>
        <tr data-ra="RA8" data-peso-ra="15.00" data-peso-global="1.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra8/">RA8</a></td>
          <td class="ce-code">CE8f</td>
          <td>Se han utilizado estas tecnologías y frameworks para generar páginas web que incluyan modificación dinámica de su contenido y su estructura.</td>
          <td class="num">15 %</td>
          <td class="num">1,20 %</td>
        </tr>
        <tr data-ra="RA8" data-peso-ra="15.00" data-peso-global="1.20">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra8/">RA8</a></td>
          <td class="ce-code">CE8g</td>
          <td>Se han aplicado estas tecnologías y frameworks en la programación de aplicaciones web.</td>
          <td class="num">15 %</td>
          <td class="num">1,20 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9a</td>
          <td>Se han reconocido las ventajas que proporciona la reutilización de código y el aprovechamiento de información ya existente.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9b</td>
          <td>Se han identificado tecnologías y frameworks aplicables en la creación de aplicaciones web híbridas.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="20.00" data-peso-global="2.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9c</td>
          <td>Se ha creado una aplicación web que recupere y procese repositorios de información ya existentes.</td>
          <td class="num">20 %</td>
          <td class="num">2,00 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="15.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9d</td>
          <td>Se han creado repositorios específicos a partir de información existente en almacenes de información.</td>
          <td class="num">15 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="15.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9e</td>
          <td>Se han utilizado librerías de código y frameworks para incorporar funcionalidades específicas a una aplicación web.</td>
          <td class="num">15 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="20.00" data-peso-global="2.00">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9f</td>
          <td>Se han programado servicios y aplicaciones web utilizando como base información y código generados por terceros.</td>
          <td class="num">20 %</td>
          <td class="num">2,00 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="15.00" data-peso-global="1.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9g</td>
          <td>Se han analizado y utilizado librerías de código relacionadas con Big Data e inteligencia de negocios, para incorporar análisis e inteligencia de datos proveniente de repositorios.</td>
          <td class="num">15 %</td>
          <td class="num">1,50 %</td>
        </tr>
        <tr data-ra="RA9" data-peso-ra="5.00" data-peso-global="0.50">
          <td><a class="ce-ra-tag" href="resultados-aprendizaje/ra9/">RA9</a></td>
          <td class="ce-code">CE9h</td>
          <td>Se han probado, depurado y documentado las aplicaciones generadas.</td>
          <td class="num">5 %</td>
          <td class="num">0,50 %</td>
        </tr>
        <tr class="ce-empty-row" hidden>
          <td colspan="5">No hay criterios de evaluación que coincidan con el filtro seleccionado.</td>
        </tr>
      </tbody>
      <tfoot>
        <tr>
          <td colspan="3">Total visible</td>
          <td class="num" data-ce-foot-ra>—</td>
          <td class="num" data-ce-foot-global>100,00 %</td>
        </tr>
      </tfoot>
    </table>
  </div>
</div>

### Instrumentos de evaluación

| Instrumento | Descripción | Ficha |
| :--- | :--- | :---: |
| [**Pruebas objetivas**](instrumentos/pruebas-objetivas.md) | Exámenes de evaluación | [Ver detalle](instrumentos/pruebas-objetivas.md) |
| [**Observación directa**](instrumentos/observacion-directa.md) | Observación por parte del profesor del desempeño del estudiante | [Ver detalle](instrumentos/observacion-directa.md) |
| [**Actividades entregables**](instrumentos/actividades-entregables.md) | Entrega de actividades que serán corregidas por el profesor | [Ver detalle](instrumentos/actividades-entregables.md) |
| [**Exposiciones**](instrumentos/exposiciones.md) | Presentación por parte del alumnado de actividades de investigación y desarrollo | [Ver detalle](instrumentos/exposiciones.md) |

## Profesor y contacto

El módulo es impartido por [**Miguel Ángel Tomás Amat**](profesor.md).

| Canal | Información |
| :--- | :--- |
| **Correo electrónico** | [ma.tomasamat@edu.gva.es](mailto:ma.tomasamat@edu.gva.es) |
| **Repositorio de GitHub** | [github.com/migueltomasamat](https://github.com/migueltomasamat) |
| **Ficha y horarios de tutoría** | [Consultar horarios de tutoría y datos de contacto](profesor.md) |
