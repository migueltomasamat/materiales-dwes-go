---
hide:
  - navigation
---

# RA8. Genera páginas web dinámicas analizando y utilizando tecnologías y frameworks del servidor web que añadan código al lenguaje de marcas.

| Propiedad | Valor |
| :--- | :--- |
| **Código** | `RA8` |
| **Peso en el módulo** | **8 %** |
| **Unidad didáctica asociada** | [UD7. Desarrollo full-stack con Laravel Go](../../temario/ud07/index.md) |
| **Boletín de prácticas** | [Boletín UD7](../../ejercicios/ud07.md) |
| **Número de criterios** | 7 |

## Criterios de evaluación

| Código | Criterio de evaluación | Peso en el RA | Peso global en el módulo |
| :---: | :--- | :---: | :---: |
| **CE8a** | Se han identificado las diferencias entre la ejecución de código en el servidor y en el cliente web. | 10 % | 0,80 % |
| **CE8b** | Se han reconocido las ventajas de unir ambas tecnologías en el proceso de desarrollo de programas. | 15 % | 1,20 % |
| **CE8c** | Se han identificado las tecnologías y frameworks relacionadas con la generación por parte del servidor de páginas web con guiones embebidos. | 15 % | 1,20 % |
| **CE8d** | Se han utilizado estas tecnologías y frameworks para generar páginas web que incluyan interacción con el usuario. | 15 % | 1,20 % |
| **CE8e** | Se han utilizado estas tecnologías y frameworks, para generar páginas web que incluyan verificación de formularios. | 15 % | 1,20 % |
| **CE8f** | Se han utilizado estas tecnologías y frameworks para generar páginas web que incluyan modificación dinámica de su contenido y su estructura. | 15 % | 1,20 % |
| **CE8g** | Se han aplicado estas tecnologías y frameworks en la programación de aplicaciones web. | 15 % | 1,20 % |
| **Total** | **7 criterios de evaluación** | **100 %** | **8,00 %** |

---

## Rúbrica de evaluación (UD7 · Laravel for Go `v0.4.0`, Inertia v3 + React, validación, políticas, colas y *scheduler* en `inmobiliaria-laravel-go`)

!!! info "Escala de consecución"
    Rúbrica alineada con los contenidos de [UD7](../../temario/ud07/index.md), el [Boletín UD7](../../ejercicios/ud07.md) y la aplicación full-stack **`inmobiliaria-laravel-go`** sobre **Laravel for Go `v0.4.0` (beta)**.

<div class="rubric-wrap" markdown>

| Criterio (Peso) | Nivel 1 · Insuficiente (0–2) | Nivel 2 · En proceso (3–4) | Nivel 3 · Suficiente (5–6) | Nivel 4 · Notable (7–8) | Nivel 5 · Excelente (9–10) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **CE8a** *(10 %)*<br>Diferencias entre ejecución servidor y cliente | Confunde qué responsabilidades corresponden a **Laravel for Go** (servidor) y cuáles al navegador (React / Inertia v3). | Identifica de forma general servidor y cliente, pero delega validaciones críticas o comprobaciones de permisos solo a la UI en React. | Diferencia con claridad el servidor (**Go 1.27 + Laravel for Go**: rutas, middleware, modelos, validación, autorización, colas) del cliente (**Inertia v3 + React** / HTML renderizado). | Explica el ciclo completo de una petición en **`inmobiliaria-laravel-go`** (`main.go` → `bootstrap/app.go` → middleware `auth.Session[models.User]` + `inertia.Middleware` → *handler* → respuesta) y contrasta vistas HTML servidor frente a **Inertia v3 + React**. | Argumenta con rigor cuándo emplear vistas HTML de servidor frente a componentes reactivos Inertia v3 + React, garantizando que toda regla de negocio y seguridad se impone siempre en el servidor. |
| **CE8b** *(15 %)*<br>Ventajas de combinar servidor y cliente | No relaciona cómo cooperan el backend en Go y el frontend en React/HTML para ofrecer interactividad fluida y segura. | Presenta páginas estáticas sin integrar props compartidas de Inertia, activos Vite ni retroalimentación dinámica. | Reconoce y aplica la integración de **Laravel for Go** (`inertia.Render`, props compartidas `share` en `bootstrap/app.go`, `resources/views/app.html` con `{{vite ...}}`) con **Inertia v3 + React**. | Combina el tipado estricto del backend Go con componentes **React + Tailwind CSS** y recarga rápida (`air` + `vite-plus`), mostrando mensajes *flash* (`status`) y páginas de error (`Error.tsx`) de forma fluida. | Diseña flujos híbridos bien balanceados que ofrecen experiencia SPA sin construir una API separada cuando no procede, manteniendo una única fuente de verdad en el servidor Go. |
| **CE8c** *(15 %)*<br>Estructura y tecnologías de Laravel for Go `v0.4.0` | Desconoce la estructura de **`inmobiliaria-laravel-go`** o no consigue registrar rutas, modelos ni migraciones. | Configura rutas o modelos sueltos de forma inconsistente, omitiendo `bootstrap/app.go` o las etiquetas de relación `model:`. | Utiliza correctamente **`bootstrap/app.go`**, **`routes/web.go`**, **`routes/api.go`**, migraciones (`migrations.All`), `seeders.All` y modelos con etiquetas **`model:"belongs_to"`**, **`model:"has_many"`** y **`model:"has_one"`**. | Aprovecha el conjunto de opciones de `laravel.Options` (`Routes`, `Middleware`, `Views`, `Drivers`, `Commands`, `Schedule`, `Listeners`, `Jobs`, `Workflows`, `Services`) y `auth.Authenticatable` en `models.User`. | Domina la arquitectura modular de **Laravel for Go `v0.4.0`**, integrando de forma coherente rutas, modelos relacionales, precarga `.With(...)`, servicios inyectados (`services.New`) y vistas HTML/Inertia sin antipatrones. |
| **CE8d** *(15 %)*<br>Interacción con el usuario y autorización | No implementa navegación, listados ni vistas interactivas funcionales, o permite acciones sin comprobar usuario ni permisos. | Construye vistas básicas que listan datos, pero sin filtrado por query, sin sesión de usuario ni control de acceso por rol. | Implementa vistas y endpoints interactivos con **`models.CurrentUser(r)`**, filtrado tipado con **`r.Query[FiltroInmuebles]()`** y páginas React/HTML accesibles y coherentes. | Aplica autorización declarativa mediante políticas tipadas **`auth.Ability[User]`** (`CreateInmueble`, `UpdateInmueble`, `DeleteInmueble`) ejecutadas con **`auth.Authorize`**, adaptando la experiencia al rol (`admin` vs. `agente`). | Ofrece una interfaz cuidada, reactiva y segura (componentes Inertia v3 + React reutilizables, vistas de servidor limpias, estados de sesión/flash compartidos y control consistente de permisos en cliente y servidor). |
| **CE8e** *(15 %)*<br>Verificación tipada de formularios | Los formularios y peticiones de entrada no se validan en el servidor o aceptan datos inválidos provocando errores `500`. | Añade comprobaciones manuales aisladas en el *handler* sin aprovechar reglas declarativas ni validar existencia/unicidad en BD. | Valida entradas tipadas con **`r.Validate[CrearInmueble]()`** y **`validation.For(f, rule.Field(&f.Campo, ...))`** (`rule.Required`, `rule.Min`, `rule.Max`, `rule.In`), devolviendo errores `422` claros. | Aplica reglas relacionales y transformaciones (`transform:"uppercase"`, **`model.Exists[models.Ciudad]("id")`**, **`model.Unique[models.Inmueble]("referencia_catastral")`**) junto a políticas **`auth.Authorize`** y `domain.ParseReferenciaCatastral`. | Garantiza entrada blindada en servidor y retroalimentación precisa en cliente: structs DTO tipados, validación declarativa completa, verificación de invariantes de dominio y cero exposición a asignación masiva. |
| **CE8f** *(15 %)*<br>Modificación dinámica, correo, colas y tareas programadas | No realiza mutaciones persistentes ni integra procesos en segundo plano o tareas periódicas. | Implementa creación/lectura parciales, pero ejecuta llamadas externas lentas en el hilo HTTP o no refleja cambios en la UI. | Implementa operaciones CRUD persistentes en **`inmobiliaria-laravel-go`**, actualiza vistas dinámicamente tras cada acción y configura el envío de correo con **`mail`** (`MAIL_MAILER`). | Despacha trabajos asíncronos registrados en **`jobs.All`** mediante **`queue.Dispatch`** (p. ej. `jobs.SincronizarCatastro`) procesados por `queue:work`, y verifica correos en entorno local (`log` / Mailpit). | Coordina mutaciones dinámicas consistentes entre base de datos, interfaz Inertia v3 + React, notificaciones **`mail`**, colas **`jobs.All`** y **tareas programadas en `commands/schedule.go`** (`s.Command("inspire").Hourly()`). |
| **CE8g** *(15 %)*<br>Aplicación integral del framework | No logra integrar las distintas piezas de Laravel for Go en una aplicación compilable y reproducible. | La aplicación arranca parcialmente, pero carece de *factories*/seeders reproducibles o falla al ejecutar migraciones o pruebas. | Integra en **`inmobiliaria-laravel-go`** rutas web/API, modelos con relaciones, migraciones, `seeders` y **`factory.New`** (`factories.User`, `Provincia`, `Ciudad`, `Inmueble`) permitiendo reconstruir el estado desde cero. | Incorpora estados de *factory* (`factories.Admin`, `Unverified`), middleware de sesión e Inertia, políticas `auth.Ability[User]`, colas y *scheduler* con un entorno reproducible (`npm run dev` con `air` + `vite-plus`). | Entrega una aplicación **Laravel for Go `v0.4.0`** completa, compilada con `go build`, verificada con `laraveltest`, limpia y 100 % reproducible desde Git siguiendo todas las convenciones oficiales del framework. |

</div>

---

[:lucide-arrow-left: Volver a resultados de aprendizaje](index.md) · [Guía didáctica](../index.md#resultados-de-aprendizaje)
